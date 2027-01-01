package graal

import (
	"fmt"
	"strconv"

	"able/interpreter-go/pkg/ast"
)

// Module values use the same typed carriers as locals. Negative binding slots
// name static fields; they never participate in local allocation or capture.
type globalField struct {
	name, id, jvm string
	slot          int
	typ           valType
	ready         bool
	decl          *ast.AssignmentExpression
	owner         *globalScope
	dynamic       *dynamicGlobal
	referenced    bool
}

type globalScope struct {
	namedImpls    map[string]*namedImplementation
	designations  []*designationScope // of its `using` statements
	functionNames map[string]bool
	bridgeNames   map[string]string
	methodNames   map[string][]*methodTarget
	qualified     bool // Holds the methods that a `Type.name` value names.
	byName        map[string]*globalField
	// hiddenByWildcards are the names that wildcard imports do not bind here,
	// ambiguous those that several bring, with the packages (spec 13.4).
	hiddenByWildcards map[string]bool
	ambiguous         map[string][]string
	byID              map[string]*globalField
	reassigned        map[*globalField]bool
	assignedNames     map[string]map[*ast.AssignmentExpression]bool // see declaredOnce
	groups            map[*ast.AssignmentExpression][]*globalField
	inferring         map[*ast.AssignmentExpression]bool
	init              *ast.FunctionDefinition
	home              *pkgScope
	dynamic           bool
	evalBindings      []string
	selected          map[string]bool // see selects
}

var activeGlobals *globalScope
var globalFields []*globalField
var globalInitializers []*fnSig

// Only the parser-owned runtime evaluation unit returns its module body.
// Imported modules keep ordinary eager void initialization.
var dynamicEvaluationFile string
var dynamicEvaluationBindings []string

const dynamicEvaluationEntry = "$eval"

const globalErrorClass = "able/prog/UninitializedBindingError"

func uninitializedMessage(name string) string {
	return "Undefined variable '" + name + "': its declaration has not run yet"
}

func (field *globalField) binding() binding { return binding{slot: field.slot, typ: field.typ} }

func globalPatternNames(target ast.AssignmentTarget) []*ast.Identifier {
	return ast.PatternNames(target)
}

func prepareModuleGlobals(file string, module *ast.Module, units map[string]*pkgScope) error {
	scope := &globalScope{designations: noteDesignationRegions(module), byName: map[string]*globalField{}, byID: map[string]*globalField{},
		groups: map[*ast.AssignmentExpression][]*globalField{}, inferring: map[*ast.AssignmentExpression]bool{}}
	activeGlobals = scope
	scope.functionNames = map[string]bool{}
	for _, stmt := range module.Body {
		if fn, ok := stmt.(*ast.FunctionDefinition); ok && fn.ID != nil {
			scope.functionNames[fn.ID.Name] = true
		}
	}
	if file == "able.kernel" {
		scope.bridgeNames = map[string]string{}
		for _, name := range append(append([]string(nil), scalarKernelNames...), hashKernelNames...) {
			scope.bridgeNames[name] = name
		}
		for _, name := range awaitKernelNames {
			scope.bridgeNames[name] = name
		}
		for _, name := range syncKernelNames {
			scope.bridgeNames[name] = name
		}
		for name := range rawSyncNames {
			scope.bridgeNames[name] = name
		}
		for _, name := range osKernelNames {
			scope.bridgeNames[name] = name
		}
	}
	// Dependencies have already been collected in loader order. Importing a
	// value shares its identity and storage; it never copies the initializer.
	hidden, ambiguous := wildcardImports(module, units)
	scope.hiddenByWildcards, scope.ambiguous = hidden, ambiguous
	for _, imp := range module.Imports {
		target := publicPackageScope(units[joinPath(imp.PackagePath)])
		if target == nil || target.types.globals == nil {
			continue
		}
		add := func(name, local string) error {
			target := target
			if imp.ForRule {
				target = importedScope(imp, units, name)
			}
			if target.fnByName[name] != nil || target.generics[name] != nil {
				scope.functionNames[local] = true
			}
			if canonical := target.types.globals.bridgeNames[name]; canonical != "" {
				if scope.bridgeNames == nil {
					scope.bridgeNames = map[string]string{}
				}
				scope.bridgeNames[local] = canonical
			}
			importMethodBindings(scope, target.types.globals, name, local)
			field := target.types.globals.byName[name]
			if field == nil {
				return nil
			}
			if target.private[name] && !imp.ForRule {
				return fmt.Errorf("%s: %s is private in %s", file, name, target.full)
			}
			if prior := scope.byName[local]; prior != nil && prior != field {
				return fmt.Errorf("%s: imported value %s conflicts with an existing name", file, local)
			}
			scope.byName[local], scope.byID[field.id] = field, field
			return nil
		}
		if imp.IsWildcard {
			for name, canonical := range target.types.globals.bridgeNames {
				if hidden[name] {
					continue
				}
				if scope.bridgeNames == nil {
					scope.bridgeNames = map[string]string{}
				}
				scope.bridgeNames[name] = canonical
			}
			for name := range target.types.globals.methodNames {
				if !hidden[name] {
					importMethodBindings(scope, target.types.globals, name, name)
				}
			}
			for name := range target.types.globals.byName {
				if !target.private[name] && !hidden[name] {
					if err := add(name, name); err != nil {
						return err
					}
				}
			}
		}
		for _, selector := range imp.Selectors {
			if selector == nil || selector.Name == nil {
				continue
			}
			local := selector.Name.Name
			if selector.Alias != nil {
				local = selector.Alias.Name
			}
			if err := add(selector.Name.Name, local); err != nil {
				return err
			}
		}
	}
	if file != kernelPackage {
		bindKernelBridges(scope, module, units)
	}
	if err := seedDynamicGlobals(file, module, scope); err != nil {
		return err
	}
	var declarations, body []ast.Statement
	for _, stmt := range module.Body {
		switch stmt.(type) {
		case *ast.FunctionDefinition, *ast.StructDefinition, *ast.InterfaceDefinition, *ast.UnionDefinition,
			*ast.TypeAliasDefinition, *ast.ImplementationDefinition, *ast.MethodsDefinition, *ast.ExternFunctionBody, *ast.PreludeStatement:
			declarations = append(declarations, stmt)
			continue
		}
		body = append(body, stmt)
		decl, ok := stmt.(*ast.AssignmentExpression)
		if !ok {
			continue
		}
		seen := map[string]bool{}
		for _, name := range globalPatternNames(decl.Left) {
			if seen[name.Name] {
				return fmt.Errorf("%s:%d: name %s is bound twice in one pattern", file, lineOf(name), name.Name)
			}
			seen[name.Name] = true
			if prior := scope.byName[name.Name]; prior != nil {
				continue
			}
			if decl.Operator != ast.AssignmentDeclare && decl.Operator != ast.AssignmentAssign {
				continue
			}
			n := strconv.Itoa(len(globalFields))
			field := &globalField{name: name.Name, id: "$global$" + n, jvm: "$value$" + n,
				slot: -1 - len(globalFields), decl: decl, owner: scope}
			globalFields = append(globalFields, field)
			noteDynamicGlobal(field)
			scope.byName[name.Name], scope.byID[field.id] = field, field
			scope.groups[decl] = append(scope.groups[decl], field)
		}
		if decl.Operator == ast.AssignmentDeclare && len(seen) > 0 && len(scope.groups[decl]) == 0 {
			return fmt.Errorf("%s:%d: %s", file, lineOf(decl), redeclaredMessage(sortedKeys(seen)))
		}
	}
	evaluating := file == dynamicEvaluationFile
	if !evaluating && dynamicEvaluationFile != "" {
		for _, stmt := range body {
			evaluating = evaluating || sourceOrigins[stmt] == dynamicEvaluationFile
		}
	}
	if len(body) != 0 || evaluating {
		init := &ast.FunctionDefinition{ID: ast.NewIdentifier("$module_init_" + strconv.Itoa(len(globalFields))),
			Body: ast.NewBlockExpression(body), ReturnType: ast.NewSimpleTypeExpression(ast.NewIdentifier("void")), IsPrivate: true}
		if len(body) != 0 {
			ast.SetSpan(init, body[0].Span())
			sourceOrigins[init] = sourceFile(body[0], file)
		}
		if evaluating {
			init.ID, init.ReturnType, init.IsPrivate = ast.NewIdentifier(dynamicEvaluationEntry), nil, false
			scope.evalBindings = append([]string(nil), dynamicEvaluationBindings...)
		}
		scope.init = init
		declarations = append(declarations, init)
	}
	module.Body = declarations
	return nil
}

func (field *globalField) infer() error {
	if field.ready {
		return nil
	}
	scope := field.owner
	if scope.inferring[field.decl] {
		return fmt.Errorf("%s:%d: cyclic module value inference for %s needs a type annotation", scope.home.full, lineOf(field.decl), field.name)
	}
	previous := currentTypes()
	defer previous.activate()
	scope.home.types.activate()
	if field.decl == nil && field.dynamic != nil {
		value, err := field.dynamic.Type.restore(scope.home)
		if err != nil {
			return fmt.Errorf("retained global %s: %w", field.name, err)
		}
		field.typ, field.ready = value, true
		return nil
	}
	scope.inferring[field.decl] = true
	defer delete(scope.inferring, field.decl)
	inference := *field.decl
	inference.Operator = ast.AssignmentDeclare
	fn := &fnSig{fn: &ast.FunctionDefinition{Body: ast.NewBlockExpression([]ast.Statement{&inference})}, home: scope.home}
	context := (&gen{file: scope.home.full}).inferenceContext(fn)
	context.inferringGlobal = field.decl
	if err := context.prescan(fn.fn); err != nil {
		return err
	}
	for _, item := range scope.groups[field.decl] {
		bound, ok := context.bindings[item.id]
		if !ok {
			return fmt.Errorf("%s: missing module binding %s", scope.home.full, item.name)
		}
		item.typ, item.ready = bound.typ, true
		if bound.typ.kind == kindNever {
			item.typ = dynamicValueType() // its value always raises
		}
	}
	return nil
}

// variableSourceName is a variable's name in the source, also a package variable's.
func variableSourceName(name string) string {
	if activeGlobals != nil {
		if field := activeGlobals.byID[name]; field != nil {
			name = field.name
		}
	}
	return lexicalSourceName(name)
}

func (g *gen) globalDeclaration(expr *ast.AssignmentExpression) bool {
	return activeGlobals != nil && len(activeGlobals.groups[expr]) != 0 && expr != g.inferringGlobal
}

func (g *gen) packageGlobal(expr *ast.MemberAccessExpression) (*globalField, bool, error) {
	id, ok := expr.Object.(*ast.Identifier)
	if !ok || g.aliases[id.Name] == nil {
		return nil, false, nil
	}
	pkg := g.aliases[id.Name]
	member, ok := expr.Member.(*ast.Identifier)
	if !ok {
		return nil, true, g.fail(expr, "package member must be a name")
	}
	if pkg.private[member.Name] {
		return nil, true, g.fail(expr, "%s is private in %s", member.Name, pkg.full)
	}
	if pkg.types.globals == nil || pkg.types.globals.byName[member.Name] == nil {
		return nil, false, nil
	}
	field := pkg.types.globals.byName[member.Name]
	if expr.Safe {
		return nil, true, g.fail(expr, "safe access requires an optional value")
	}
	if err := field.infer(); err != nil {
		return nil, true, err
	}
	return field, true, nil
}

func (g *gen) checkGlobalWrite(expr *ast.AssignmentExpression) error {
	if activeGlobals == nil {
		return nil
	}
	for _, id := range globalPatternNames(expr.Left) {
		if field := activeGlobals.byID[id.Name]; field != nil && field.owner != activeGlobals {
			return g.fail(expr, "imported binding %s is read-only", field.name)
		}
	}
	if member, ok := expr.Left.(*ast.MemberAccessExpression); ok {
		if field, found, err := g.packageGlobal(member); found || err != nil {
			if err != nil {
				return err
			}
			return g.fail(expr, "imported binding %s is read-only", field.name)
		}
	}
	return nil
}

func (g *gen) scanGlobalDeclaration(expr *ast.AssignmentExpression) error {
	fields := activeGlobals.groups[expr]
	for _, field := range fields {
		if err := field.infer(); err != nil {
			return err
		}
		g.bindings[field.id] = field.binding()
	}
	switch p := expr.Left.(type) {
	case *ast.ArrayPattern:
		return g.scanArrayAssign(expr, p)
	case *ast.StructPattern:
		return g.scanStructAssign(expr, p)
	case *ast.TypedPattern:
		if g.inDynamicRealm() || compositePattern(p.Pattern) {
			return g.scanTypedDecl(expr, p)
		}
	}
	bound := fields[0].typ
	g.noteExpectedChannel(expr.Right, bound)
	if err := g.noteExpectedLambda(expr.Right, bound); err != nil {
		return err
	}
	previous, hinted := g.hint, g.hinted
	g.hint, g.hinted = bound, true
	defer func() { g.hint, g.hinted = previous, hinted }()
	typ, err := g.inferType(expr.Right)
	if err != nil {
		return err
	}
	if !g.assignable(typ, bound) && !(g.inDynamicRealm() && typ.kind == kindFieldValue) {
		return g.fail(expr, "module value expects %s", bound.String())
	}
	return g.scanExpr(expr.Right)
}

func (g *gen) loadGlobal(field *globalField) {
	if field.dynamic != nil {
		g.loadDynamicGlobal(field)
		return
	}
	if index, ok := g.a.pool.moduleGlobalIndex(field, globalRead); ok {
		g.a.invokeDynamicIndex(index, "()"+field.typ.descriptor())
		return
	}
	if len(incomingScopedProgram) != 0 {
		g.a.invokeDynamicIndex(g.a.pool.scopedGlobalIndex(field, false), "()"+field.typ.descriptor())
		return
	}
	ready := g.fresh("global_ready")
	g.a.getstatic(programClass, field.jvm+"$defined", "Z")
	g.a.ifBranch(0x9a, ready)
	g.a.ldcString(uninitializedMessage(field.name))
	g.a.invoke(0xb8, programClass, "$uninitialized", "(Ljava/lang/String;)V", false)
	g.a.label(ready)
	g.a.getstatic(programClass, field.jvm, field.typ.descriptor())
}

func emitModuleInitialization(pool *constPool) ([]methodInfo, []fieldInfo, error) {
	var fields []fieldInfo
	for _, field := range globalFields {
		if field.dynamic != nil {
			continue
		}
		fields = append(fields, fieldInfo{access: 0x0008, name: field.jvm, desc: field.typ.descriptor()},
			fieldInfo{access: 0x0008, name: field.jvm + "$defined", desc: "Z"})
	}
	dynamicMethods, dynamicFields, err := emitDynamicGlobalInitialization(pool)
	if err != nil {
		return nil, nil, err
	}
	fields = append(fields, dynamicFields...)
	fields = append(fields, fieldInfo{access: 0x0008, name: "$initialized", desc: "Z"})
	a := newAssembler(pool)
	a.getstatic(programClass, "$initialized", "Z")
	a.ifBranch(0x9a, "initialized")
	// Explicit initialization avoids JVM class-initializer locks around Able
	// code, which may spawn tasks that call back into this class.
	if len(incomingScopedProgram) == 0 {
		for _, init := range globalInitializers {
			if !emitNativeModuleInitialization(a, init) {
				a.invoke(0xb8, programClass, init.jvm, "()V", false)
			}
			emitTestAudit(a, init)
		}
	}
	a.iconst(1)
	a.putstatic(programClass, "$initialized", "Z")
	a.label("initialized")
	a.retV()
	init, err := a.finish(0x0029, "$initialize", "()V") // public static synchronized
	if err != nil {
		return nil, nil, err
	}
	a = newAssembler(pool)
	a.noteLocal(0, stringType().vinfo())
	a.newObject(globalErrorClass)
	a.dup()
	a.invoke(0xb7, globalErrorClass, "<init>", "()V", true)
	a.dup()
	a.aload(0)
	a.putfield(globalErrorClass, "message", "Ljava/lang/String;")
	(&gen{a: a}).wrapRaised()
	fail, err := a.finish(0x0009, "$uninitialized", "(Ljava/lang/String;)V")
	owner := newAssembler(pool)
	owner.invoke(0xb8, "java/lang/invoke/MethodHandles", "lookup", "()Ljava/lang/invoke/MethodHandles$Lookup;", false)
	owner.invoke(0xb8, "able/prog/ScopedGlobals", "originalOwner", "(Ljava/lang/invoke/MethodHandles$Lookup;)Ljava/lang/invoke/MethodHandles$Lookup;", false)
	owner.areturn()
	capability, ownerErr := owner.finish(0x0009, "$scopedOwner", "()Ljava/lang/invoke/MethodHandles$Lookup;")
	if err == nil {
		err = ownerErr
	}
	return append(dynamicMethods, init, fail, capability), fields, err
}

// redeclaredMessage is for a `:=` all of whose names exist already.
func redeclaredMessage(names []string) string {
	if len(names) == 1 {
		name := sourceVariableName(names[0])
		return fmt.Sprintf("%s is already declared; `%s = ...` gives it another value", name, name)
	}
	return "':=' requires at least one new binding; `=` gives the existing names other values"
}
