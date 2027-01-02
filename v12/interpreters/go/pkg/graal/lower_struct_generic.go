package graal

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

type structFieldAST struct {
	name string
	typ  ast.TypeExpression
}

type structTemplate struct {
	declaration string
	home        *pkgScope
	name        string
	prefix      string
	positional  bool
	singleton   bool
	typeParams  []string
	paramNodes  []*ast.GenericParameter
	where       []*ast.WhereClauseConstraint
	fields      []structFieldAST
	specs       map[string]*structLayout
	resolving   map[string]bool
	kernelKind  kindTag
	// erased is set for a polymorphically recursive struct (`struct Nested T
	// { inner: ?Nested (Array T) }`): every instance shares one layout whose
	// type parameters hold open values, since the instances are unbounded.
	erased bool
}

var structTemplates map[string]*structTemplate
var pendingStructs []*structLayout
var funcValueClasses map[string]string

func resetCompileState() {
	openTextPrepared = nil
	expansionVerdicts, smallBodies = nil, nil
	resetCaptureState()
	kernelRequired = false
	breakResults = map[string]*valType{}
	scopedProgram, scopedCallsNeeded = nil, false
	libraryHashes = nil
	packageSources = nil
	dynamicGenericRequests = nil
	dynamicSemanticTypes = nil
	nominalViews = nil
	semanticProjectionClasses = map[string]bool{}
	genericPlaceholders = map[ast.Expression]*ast.LambdaExpression{}
	methodValues = map[*methodTarget]*genericLambdaPlan{}
	namedGenericValues = map[string]*genericLambdaPlan{}
	indexCompoundReads, compoundOperandAt = map[*ast.BlockExpression]bool{}, map[*ast.BlockExpression]int{}
	compoundOperands = map[*ast.AssignmentExpression]*ast.AssignmentExpression{}
	javaExternDefinitions = map[*ast.FunctionDefinition]*javaExtern{}
	discardedResultMethods = map[string]*fnSig{}
	opaqueInterfaceProofs = map[string]*ifaceLayout{}
	compositeDictionaries = map[string]*ifaceLayout{}
	compositeResolving = map[string]bool{}
	generatorFamilies = map[string]*generatorFamily{}
	iteratorCloseBridges = map[string]*fnSig{}
	primitiveDivModTemplate = nil
	allIfaces = map[string]*ifaceLayout{}
	primitiveImplLayouts = map[string]*structLayout{}
	unionImplLayouts = nil
	unionTargets = map[*ast.UnionTypeExpression]bool{}
	interfaceViews = map[string]interfaceView{}
	foreignInterfaceBridges = map[string]foreignInterfaceBridge{}
	slotCalls = map[string]*slotCall{}
	methodTargets = nil
	methodTargetNames = methodNameIndex{}
	callableKeys = nil
	writtenSourceFiles = map[string]string{}
	definitionValues = map[string]string{}
	definitionKinds = map[string]kindTag{}
	definitionTypes = map[string]valType{}
	definitionFactories = map[string]definitionFactory{}
	kernelHashScope = nil
	mapLiteralInterface = nil
	mapLiteralHelpers = map[string][2]*fnSig{}
	kernelHashAdapters = map[string]string{}
	kernelHashHandleFields = map[string]map[string]bool{}
	kernelUTF8EncodeNeeded = false
	kernelUTF8DecodeNeeded = false
	kernelStructLayouts = map[string]*structLayout{}
	interfaceImplTemplates = nil
	interfaceImplErrors = map[string]error{}
	resetImplementationSaturation()
	ambientClasses = map[string]bool{}
	classLimits = map[string]string{}
	allFunctionSpecs = map[string]*fnSig{}
	specViews = map[string]*fnSig{}
	activeGlobals = nil
	programEntry = nil
	globalFields = nil
	globalInitializers = nil
	funcIfaces = map[string]valType{}
	funcShapes = map[string]funcShape{}
	lexicalUFCSNames = map[ast.Node]string{}
	awaitMemberCalls = map[*ast.FunctionCall]*ast.AwaitExpression{}
	ruleFunctionNames = map[ast.Node]string{}
	localFunctionNames = map[*ast.LambdaExpression]string{}
	localFunctionGroups = map[ast.Statement][]*ast.AssignmentExpression{}
	genericLambdas = map[genericLambdaKey]*genericLambdaPlan{}
	genericLambdaClasses = map[string]*genericLambdaPlan{}
	genericLambdaFamilies = map[string]*genericLambdaFamily{}
	nativeAwaitClasses = map[string]string{}
	genericLambdaFamilyOrder = nil
	unionMethodTemplates = nil
	structMethodTemplates = nil
	if incomingDynamicTypeImports != nil {
		// A second attempt must declare the types again.
		clear(incomingDynamicTypeImports.scopes)
		clear(incomingDynamicTypeImports.used)
	}
	allUnions = map[string]*unionLayout{}
	allStructs = map[string]*structLayout{}
	sourceSites, siteNodes, partSites = nil, nil, nil
	packageReach, placeholderFree = nil, nil
	sourceSiteIDs = map[string]int{}
	sourceOrigins = map[ast.Node]string{}
	libraryOrigins, libraryOriginFiles = nil, nil
	inlineSourceOrigins = map[ast.Node][]ast.Node{}
	designationRegionOf = map[ast.Node]*designationScope{}
	resetImportRegions()
	resolvedTypes = map[string]valType{}
	compileUnions = map[string]*unionLayout{}
	unionTemplates = map[string]*unionTemplate{}
	structTemplates = map[string]*structTemplate{}
	pendingStructs = nil
	structResolution, erasureRestart = nil, nil
	funcValueClasses = map[string]string{}
	ifaceBases = map[string][]string{}
	blanketImpls = nil
	errorBlankets, errorBlanketsPending = nil, false
	blanketPending = nil
	pendingSelfConstraints = nil
	typeAliases = map[string]ast.TypeExpression{}
	aliasTemplates = map[string]*aliasTemplate{}
	aliasResolving = map[string]bool{}
	aliasHomes = map[string]*pkgScope{}
	iterEndEmitClass = iterEndClass
	graphemeEmitClass = graphemeClass
}

func noteStructTemplate(filename string, def *ast.StructDefinition, prefix string, ifaces map[string]*ifaceLayout) error {
	if def == nil || def.ID == nil {
		return fmt.Errorf("%s:%d: struct is missing a name", filename, lineOf(def))
	}
	if def.Kind != ast.StructKindNamed && def.Kind != ast.StructKindPositional && def.Kind != ast.StructKindSingleton {
		return fmt.Errorf("%s:%d: unsupported struct kind", filename, lineOf(def))
	}
	if def.Kind == ast.StructKindSingleton && len(def.Fields) != 0 {
		return fmt.Errorf("%s:%d: singleton struct %s has fields", filename, lineOf(def), def.ID.Name)
	}
	names := make([]string, 0, len(def.GenericParams))
	for _, param := range def.GenericParams {
		if param == nil || param.Name == nil || param.IsInferred {
			return fmt.Errorf("%s:%d: this struct is not lowered yet", filename, lineOf(def))
		}
		names = append(names, param.Name.Name)
	}
	if err := validateNominalConstraintSyntax(names, def.GenericParams, def.WhereClause, ifaces); err != nil {
		return placeError(filename, def, err)
	}
	fields := make([]structFieldAST, 0, len(def.Fields))
	for i, field := range def.Fields {
		if field == nil {
			return fmt.Errorf("%s:%d: struct field is missing a name", filename, lineOf(def))
		}
		fieldName := ""
		if field.Name != nil {
			fieldName = field.Name.Name
		}
		if def.Kind == ast.StructKindPositional {
			if fieldName != "" {
				return fmt.Errorf("%s:%d: positional struct %s has a named field", filename, lineOf(field), def.ID.Name)
			}
			fieldName = fmt.Sprintf("f%d", i)
		} else if fieldName == "" {
			return fmt.Errorf("%s:%d: struct field is missing a name", filename, lineOf(def))
		}
		fields = append(fields, structFieldAST{name: fieldName, typ: field.FieldType})
	}
	if structTemplates == nil {
		structTemplates = map[string]*structTemplate{}
	}
	if _, exists := structTemplates[def.ID.Name]; exists {
		return fmt.Errorf("%s:%d: duplicate struct %s", filename, lineOf(def), def.ID.Name)
	}
	structTemplates[def.ID.Name] = &structTemplate{
		declaration: foreignNominalDeclaration(filename, def),
		kernelKind:  declaredKernelKind(def.ID.Name),
		name:        def.ID.Name,
		prefix:      dynamicNominalPrefix(prefix, filename, def),
		positional:  def.Kind == ast.StructKindPositional,
		singleton:   def.Kind == ast.StructKindSingleton,
		typeParams:  names,
		paramNodes:  def.GenericParams,
		where:       def.WhereClause,
		fields:      fields,
		specs:       map[string]*structLayout{},
	}
	return nil
}

func resolveAppliedStruct(generic *ast.GenericTypeExpression, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType) (valType, bool, error) {
	base, ok := generic.Base.(*ast.SimpleTypeExpression)
	if !ok || base == nil || base.Name == nil {
		return valType{}, false, nil
	}
	tmpl := structTemplates[base.Name.Name]
	if tmpl == nil && base.Name.Name == "DivMod" {
		ensureDivModTemplate(structs)
		tmpl = structTemplates[base.Name.Name]
	}
	if tmpl == nil {
		return valType{}, false, nil
	}
	if len(generic.Arguments) != len(tmpl.typeParams) {
		return valType{}, true, fmt.Errorf("struct %s expects %d type arguments", tmpl.name, len(tmpl.typeParams))
	}
	args := make([]valType, len(generic.Arguments))
	for i, arg := range generic.Arguments {
		typ, err := resolveTypeEnv(arg, structs, ifaces, subst)
		if err != nil {
			return valType{}, true, err
		}
		args[i] = typ
	}
	if typ, ok := templateKernelType(tmpl, args); ok {
		return typ, true, nil
	}
	// Bounds are checked where the type is named with concrete arguments
	// (§4.5.1). Arguments that mention substituted type parameters (a generic
	// signature's `HashMap K V` with K bound) were checked where K was bound.
	layout, err := specializeStruct(tmpl, args, structs, ifaces, !typeArgumentsMention(generic.Arguments, subst))
	if err != nil {
		return valType{}, true, err
	}
	return valType{kind: kindStruct, class: layout.className, arguments: args}, true, nil
}

// typeArgumentsMention reports whether any argument names a type parameter
// bound in subst.
func typeArgumentsMention(arguments []ast.TypeExpression, subst map[string]valType) bool {
	if len(subst) == 0 {
		return false
	}
	found := false
	for _, argument := range arguments {
		if argument == nil {
			continue
		}
		ast.Walk(argument, func(node ast.Node) bool {
			if simple, ok := node.(*ast.SimpleTypeExpression); ok && simple.Name != nil {
				if _, bound := subst[simple.Name.Name]; bound {
					found = true
				}
			}
			return !found
		})
	}
	return found
}

func instantiateStruct(tmpl *structTemplate, args []valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) (*structLayout, error) {
	return specializeStruct(tmpl, args, structs, ifaces, true)
}

func specializeStruct(tmpl *structTemplate, args []valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, checkBounds bool) (*structLayout, error) {
	if checkBounds {
		if err := checkStructBounds(tmpl, args, structs, ifaces); err != nil {
			return nil, err
		}
	}
	structResolution = append(structResolution, tmpl)
	layout, err := specializeStructArgs(tmpl, args, structs, ifaces)
	structResolution = structResolution[:len(structResolution)-1]
	if err != nil && erasureRestart == tmpl && len(tmpl.resolving) == 0 {
		// The outermost specialization of the template that found polymorphic
		// recursion retries with the shared erased layouts.
		erasureRestart = nil
		return specializeStructArgs(tmpl, args, structs, ifaces)
	}
	return layout, err
}

// structResolution lists the templates being specialized, outermost first;
// erasureRestart is the template whose outermost specialization retries.
var structResolution []*structTemplate
var erasureRestart *structTemplate

// erasePolymorphicStructs marks tmpl and every template specialized inside
// its pending specialization (a mutual cycle through `B (Array T)`) erased.
func erasePolymorphicStructs(tmpl *structTemplate) {
	start := len(structResolution)
	for i, pending := range structResolution {
		if pending == tmpl {
			start = i
			break
		}
	}
	for _, pending := range structResolution[start:] {
		pending.erased = true
	}
	tmpl.erased = true
	erasureRestart = tmpl
}

// erasedStructArguments binds every type parameter of an erased template
// to an open value.
func erasedStructArguments(tmpl *structTemplate) []valType {
	args := make([]valType, len(tmpl.typeParams))
	for i := range args {
		args[i] = fieldValueType()
	}
	return args
}

func specializeStructArgs(tmpl *structTemplate, args []valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) (*structLayout, error) {
	if tmpl.erased {
		args = erasedStructArguments(tmpl)
	}
	if tmpl.home != nil {
		previous := currentTypes()
		defer previous.activate()
		tmpl.home.types.activate()
		structs, ifaces = tmpl.home.structs, tmpl.home.ifaces
	}
	className := structClassName(tmpl, args)
	if spec := tmpl.specs[className]; spec != nil {
		return spec, nil
	}
	if len(tmpl.resolving) > 0 {
		if !tmpl.erased {
			erasePolymorphicStructs(tmpl)
			return nil, fmt.Errorf("struct %s names itself with growing type arguments", tmpl.name)
		}
		return nil, fmt.Errorf("struct %s contains itself with ever larger type arguments, which is not supported", tmpl.name)
	}
	bound := make(map[string]valType, len(tmpl.typeParams))
	for i, name := range tmpl.typeParams {
		bound[name] = args[i]
	}
	layout := &structLayout{
		declaration: tmpl.declaration,
		template:    tmpl,
		name:        tmpl.name,
		className:   className,
		positional:  tmpl.positional,
		singleton:   tmpl.singleton,
		idPrefix:    tmpl.prefix,
		subst:       eraseNominalBindings(bound),
	}
	// Reserve nominal identity before resolving its fields. Recursive references
	// have the same JVM carrier and must reuse this layout rather than recurse.
	tmpl.specs[className] = layout
	allStructs[className] = layout
	if structs != nil {
		structs[className] = layout
	}
	if tmpl.resolving == nil {
		tmpl.resolving = map[string]bool{}
	}
	tmpl.resolving[className] = true
	complete := false
	defer func() {
		delete(tmpl.resolving, className)
		if !complete {
			delete(allStructs, className)
			delete(tmpl.specs, className)
			if structs != nil {
				delete(structs, className)
			}
		}
	}()
	for _, field := range tmpl.fields {
		typ, err := resolveTypeEnv(field.typ, structs, ifaces, bound)
		if err != nil {
			return nil, err
		}
		typ = valueType(typ)
		if typ.kind == kindVoid {
			return nil, fmt.Errorf("field %s has an unsupported type", field.name)
		}
		layout.fields = append(layout.fields, structField{name: field.name, typ: eraseTypeEvidence(typ)})
		noteHashHandleField(layout, field.name, field.typ, bound)
	}
	tmpl.specs[className] = layout
	if structs != nil {
		structs[className] = layout
	}
	pendingStructs = append(pendingStructs, layout)
	if err := applyBlanketImpls(layout, tmpl, args, structs, ifaces); err != nil {
		delete(tmpl.specs, className)
		if structs != nil {
			delete(structs, className)
		}
		if n := len(pendingStructs); n > 0 && pendingStructs[n-1] == layout {
			pendingStructs = pendingStructs[:n-1]
		}
		return nil, err
	}
	complete = true
	return layout, nil
}

// checkStructBounds checks a struct's where-constraints for concrete
// arguments, with the implementations visible where the type is named
// (§4.5.1). A specialization named inside the struct's own declaring package
// (HashMap K V's methods re-naming `HashMap Key V` in the kernel) only
// substitutes arguments that an outer use already checked, so there any
// unnamed impl, private or not, satisfies the bound.
// structFieldCollection is positive while concrete struct field types resolve.
var structFieldCollection int

func checkStructBounds(tmpl *structTemplate, args []valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) error {
	if structFieldCollection > 0 {
		return nil
	}
	if tmpl.home != nil && activeGlobals != nil && activeGlobals.home == tmpl.home {
		structBoundCheck++
		defer func() { structBoundCheck-- }()
	}
	return declarationArgumentConstraints(tmpl.home, tmpl.typeParams, tmpl.paramNodes, tmpl.where, args, structs, ifaces)
}

// structBoundCheck is positive while bindBounds runs, or checkStructBounds inside the
// struct's declaring package.
var structBoundCheck int

func structClassName(tmpl *structTemplate, args []valType) string {
	var b strings.Builder
	b.WriteString("able/prog/S_")
	if tmpl.prefix != "" {
		b.WriteString(tmpl.prefix)
		b.WriteByte('_')
	}
	b.WriteString(tmpl.name)
	for _, arg := range args {
		b.WriteByte('_')
		b.WriteString(typeKey(arg))
	}
	return b.String()
}

func (g *gen) structLayoutOf(expr *ast.StructLiteral) (*structLayout, error) {
	if expr == nil || expr.StructType == nil {
		return nil, g.fail(expr, "struct literal is missing a type name")
	}
	if len(expr.TypeArguments) > 0 {
		applied := ast.NewGenericTypeExpression(ast.NewSimpleTypeExpression(expr.StructType), expr.TypeArguments)
		typ, err := resolveTypeEnv(applied, g.structs, g.ifaces, g.subst)
		if err != nil {
			return nil, g.fail(expr, "%v", err)
		}
		layout := g.layoutByClass(typ.class)
		if layout == nil {
			return nil, g.fail(expr, "unknown struct %s", expr.StructType.Name)
		}
		usePositionalFields(expr, layout.positional)
		g.noteStructLiteralType(expr, typ)
		return layout, nil
	}
	if template := structTemplates[expr.StructType.Name]; template != nil {
		usePositionalFields(expr, template.positional)
		return g.inferStructLiteral(expr, template)
	}
	layout := g.namedStruct(expr.StructType.Name)
	if layout == nil {
		return nil, g.fail(expr, "unknown struct %s", expr.StructType.Name)
	}
	usePositionalFields(expr, layout.positional)
	if typ, err := g.typeOf(ast.NewSimpleTypeExpression(expr.StructType)); err == nil && typ.kind == kindStruct && typ.class == layout.className {
		g.noteStructLiteralType(expr, typ)
	}
	return layout, nil
}

// usePositionalFields reads `Pair { a, b }`, parsed as shorthand fields, as
// the positional literal it is (spec 4.5.3).
func usePositionalFields(expr *ast.StructLiteral, positional bool) {
	if positional && len(expr.FunctionalUpdateSources) == 0 {
		expr.UsePositionalFields()
	}
}

func structNamed(name string, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType) *structLayout {
	if name == "" {
		return nil
	}
	if typ, ok := subst[name]; ok && typ.kind == kindStruct {
		return layoutByClassName(structs, typ.class)
	}
	if structs != nil {
		if layout := structs[name]; layout != nil {
			return layout
		}
	}
	typ, ok, err := resolveAlias(name, structs, ifaces, subst)
	if err != nil || !ok || typ.kind != kindStruct {
		return nil
	}
	return layoutByClassName(structs, typ.class)
}

func (g *gen) namedStruct(name string) *structLayout {
	if g == nil {
		return nil
	}
	return structNamed(name, g.structs, g.ifaces, g.subst)
}

func (g *gen) sameStruct(name string, layout *structLayout) bool {
	return name != "" && g.patternNominalMatches(name, layout)
}

func (g *gen) namedFuncType(id *ast.Identifier) (valType, error) {
	if len(functionGroup(g.fns[id.Name], g.generics[id.Name])) == 0 {
		if plan, found, err := g.unboundMethodValue(activeGlobals, id.Name); found || err != nil {
			if err != nil {
				return valType{}, err
			}
			return plan.typ, nil
		}
	}
	if plan, found, err := g.namedGenericFunction(id.Name); found || err != nil {
		if err != nil {
			return valType{}, err
		}
		return plan.typ, nil
	}
	sig, err := g.namedFunctionValue(id)
	if err != nil {
		return valType{}, err
	}
	if sig == nil {
		return valType{kind: kindNever}, nil
	}
	return funcType(sig.params, sig.ret), nil
}

func (g *gen) emitNamedFunc(id *ast.Identifier) (valType, error) {
	if len(functionGroup(g.fns[id.Name], g.generics[id.Name])) == 0 {
		if plan, found, err := g.unboundMethodValue(activeGlobals, id.Name); found || err != nil {
			if err != nil {
				return valType{}, err
			}
			return g.emitNamedGenericValue(plan)
		}
	}
	if plan, found, err := g.namedGenericFunction(id.Name); found || err != nil {
		if err != nil {
			return valType{}, err
		}
		return g.emitNamedGenericValue(plan)
	}
	sig, err := g.namedFunctionValue(id)
	if err != nil {
		return valType{}, err
	}
	if sig == nil {
		g.a.ldcString("Undefined variable '" + sourceVariableName(id.Name) + "'")
		g.emitStringRaise()
		return valType{kind: kindNever}, nil
	}
	return g.emitFunctionValue(sig)
}

func (g *gen) emitFunctionValue(sig *fnSig) (valType, error) {
	if sig.importedProducer != nil {
		return g.emitProducerFunctionValue(sig)
	}
	typ := funcType(sig.params, sig.ret)
	class, ok := funcValueClasses[sig.jvm]
	if !ok {
		class = "able/prog/FnVal_" + sig.jvm
		body, err := g.emitLambdaClass(class, typ, sig.jvm, sig.desc, nil, false)
		if err != nil {
			return valType{}, err
		}
		lambdaClasses = append(lambdaClasses, namedBytes{name: class, body: body})
		if funcValueClasses == nil {
			funcValueClasses = map[string]string{}
		}
		funcValueClasses[sig.jvm] = class
	}
	g.a.newObject(class)
	g.a.dup()
	g.a.invoke(0xb7, class, "<init>", "()V", true)
	return typ, nil
}
