package graal

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

var compileUnions map[string]*unionLayout
var unionTemplates map[string]*unionTemplate

type unionTemplate struct {
	source     string
	home       *pkgScope
	name       string
	prefix     string
	params     []string
	paramNodes []*ast.GenericParameter
	where      []*ast.WhereClauseConstraint
	variants   []ast.TypeExpression
	resolving  map[string]bool
}

type unionLayout struct {
	source      string
	name        string
	className   string
	variants    []valType
	groups      []valType
	template    string
	declaration *unionTemplate
	subst       map[string]valType
	pending     []ast.TypeExpression
	resolving   bool
}

func flattenUnionVariants(variants []ast.TypeExpression) []ast.TypeExpression {
	var out []ast.TypeExpression
	var walk func(ast.TypeExpression)
	walk = func(variant ast.TypeExpression) {
		if nested, ok := variant.(*ast.UnionTypeExpression); ok {
			for _, member := range nested.Members {
				walk(member)
			}
			return
		}
		if variant != nil {
			out = append(out, variant)
		}
	}
	for _, variant := range variants {
		walk(variant)
	}
	return out
}

func resolveAppliedUnion(expr *ast.GenericTypeExpression, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType) (valType, bool, error) {
	if expr == nil {
		return valType{}, false, nil
	}
	name, ok := typeNameOf(expr.Base)
	if !ok || unionTemplates == nil {
		return valType{}, false, nil
	}
	tmpl := unionTemplates[name]
	if tmpl == nil {
		return valType{}, false, nil
	}
	if len(expr.Arguments) != len(tmpl.params) {
		return valType{}, true, fmt.Errorf("union %s expects %d type arguments", tmpl.name, len(tmpl.params))
	}
	args := make([]valType, len(tmpl.params))
	for i, arg := range expr.Arguments {
		typ, err := resolveTypeEnv(arg, structs, ifaces, subst)
		if err != nil {
			return valType{}, true, err
		}
		args[i] = typ
	}
	typ, err := instantiateUnion(tmpl, args, structs, ifaces)
	if err != nil {
		return valType{}, true, err
	}
	return typ, true, nil
}

func instantiateUnion(tmpl *unionTemplate, args []valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) (valType, error) {
	if tmpl == nil {
		return valType{}, fmt.Errorf("missing union")
	}
	if err := checkUnionBounds(tmpl, args, structs, ifaces); err != nil {
		return valType{}, err
	}
	if tmpl.home != nil {
		previous := currentTypes()
		defer previous.activate()
		tmpl.home.types.activate()
		structs, ifaces = tmpl.home.structs, tmpl.home.ifaces
	}
	if len(args) != len(tmpl.params) {
		return valType{}, fmt.Errorf("union %s expects %d type arguments", tmpl.name, len(tmpl.params))
	}
	bound := make(map[string]valType, len(tmpl.params))
	keys := make([]string, len(args))
	for i, typ := range args {
		bound[tmpl.params[i]] = typ
		keys[i] = variantKey(typ)
	}
	key := "gen:" + tmpl.prefix + ":" + tmpl.name + ":" + strings.Join(keys, "_")
	if union, ok := compileUnions[key]; ok {
		return specializedUnionType(union, args, structs, ifaces)
	}
	if len(tmpl.resolving) > 0 {
		return valType{}, fmt.Errorf("expanding recursive generic union %s is not lowered yet", tmpl.name)
	}
	if compileUnions == nil {
		compileUnions = map[string]*unionLayout{}
	}
	union := &unionLayout{
		source:      tmpl.source,
		name:        key,
		className:   "able/prog/U_" + tmpl.name + "_" + strings.Join(keys, "_"),
		template:    tmpl.name,
		declaration: tmpl,
		subst:       bound,
		pending:     tmpl.variants,
	}
	if tmpl.prefix != "" {
		union.className = "able/prog/U_" + tmpl.prefix + "_" + tmpl.name + "_" + strings.Join(keys, "_")
	}
	registerUnion(key, union)
	if tmpl.resolving == nil {
		tmpl.resolving = map[string]bool{}
	}
	tmpl.resolving[key] = true
	err := resolveUnionVariants(union, structs, ifaces)
	delete(tmpl.resolving, key)
	if err != nil {
		delete(compileUnions, key)
		delete(allUnions, union.className)
		return valType{}, err
	}
	semantic := union.variants
	union.subst = eraseNominalBindings(bound)
	union.variants = eraseUnionVariants(semantic)
	value := unionValueType(union, args, semantic)
	value.groups = union.groups
	return value, nil
}

func checkUnionBounds(tmpl *unionTemplate, args []valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) error {
	return declarationArgumentConstraints(tmpl.home, tmpl.params, tmpl.paramNodes, tmpl.where, args, structs, ifaces)
}

func unionType(union *unionLayout) valType {
	return valType{kind: kindUnion, class: union.className}
}

func resolveInlineUnion(expr *ast.UnionTypeExpression, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType) (valType, error) {
	members := flattenUnionVariants([]ast.TypeExpression{expr})
	if len(members) == 0 {
		return valType{}, fmt.Errorf("union type needs a variant")
	}
	variants := make([]valType, 0, len(members))
	var written []valType
	for _, member := range members {
		typ, err := resolveTypeEnv(member, structs, ifaces, subst)
		if err != nil {
			return valType{}, err
		}
		written = append(written, typ)
		variants, err = appendUnionVariants(variants, typ, structs, ifaces)
		if err != nil {
			return valType{}, err
		}
	}
	if compileUnions == nil {
		compileUnions = map[string]*unionLayout{}
	}
	if unionTargets[expr] {
		return withUnionGroups(internInlineUnion(variants), written), nil
	}
	return writtenUnionType(variants, written), nil
}

// unionTargets holds the unions that implementations are written for. They
// keep a union's representation, `Error | T` too, because the implementation
// also serves each member (§10.2.5).
var unionTargets = map[*ast.UnionTypeExpression]bool{}

func noteUnionTarget(target ast.TypeExpression) {
	if name, ok := typeNameOf(target); ok && typeAliases[name] != nil {
		target = typeAliases[name]
	}
	if union, ok := target.(*ast.UnionTypeExpression); ok {
		unionTargets[union] = true
	}
}

// writtenUnionType gives `Error | T` the type of its shorthand `!T` (§11.2.1).
// The success type is the member as written: `Error | Lev` is `!Lev`.
func writtenUnionType(variants, written []valType) valType {
	successes := withoutType(variants, errorType())
	if len(successes) == 0 || len(successes) == len(variants) {
		return withUnionGroups(internInlineUnion(variants), written)
	}
	named := withoutType(written, errorType())
	if len(named) == 1 && len(named) < len(written) {
		return outcomeType(kindResult, valueType(named[0]))
	}
	return outcomeType(kindResult, withUnionGroups(internInlineUnionOrMember(successes), named))
}

func withoutType(types []valType, removed valType) []valType {
	var kept []valType
	for _, typ := range types {
		if !typ.same(removed) {
			kept = append(kept, typ)
		}
	}
	return kept
}

func internInlineUnionOrMember(variants []valType) valType {
	if len(variants) == 1 {
		return variants[0]
	}
	return internInlineUnion(variants)
}

func collectUnionDeclarations(filename string, module *ast.Module, ifaces map[string]*ifaceLayout, prefix string) (map[string]*unionLayout, error) {
	byName := map[string]*unionLayout{}
	if module == nil {
		return byName, nil
	}
	for _, stmt := range module.Body {
		def, ok := stmt.(*ast.UnionDefinition)
		if !ok {
			continue
		}
		if def.ID == nil {
			return nil, fmt.Errorf("%s:%d: union is missing a name", filename, lineOf(def))
		}
		declarationPrefix := dynamicNominalPrefix(prefix, filename, def)
		if len(def.GenericParams) > 0 {
			if unionTemplates[def.ID.Name] != nil || compileUnions[def.ID.Name] != nil {
				return nil, fmt.Errorf("%s: duplicate union %s", filename, def.ID.Name)
			}
			params := make([]string, 0, len(def.GenericParams))
			for _, param := range def.GenericParams {
				if param == nil || param.Name == nil {
					return nil, fmt.Errorf("%s:%d: this union is not lowered yet", filename, lineOf(def))
				}
				params = append(params, param.Name.Name)
			}
			if err := validateNominalConstraintSyntax(params, def.GenericParams, def.WhereClause, ifaces); err != nil {
				return nil, fmt.Errorf("%s:%d: %w", filename, lineOf(def), err)
			}
			if unionTemplates == nil {
				unionTemplates = map[string]*unionTemplate{}
			}
			unionTemplates[def.ID.Name] = &unionTemplate{
				source:     foreignNominalDeclaration(filename, def),
				name:       def.ID.Name,
				prefix:     declarationPrefix,
				params:     params,
				paramNodes: def.GenericParams,
				where:      def.WhereClause,
				variants:   flattenUnionVariants(def.Variants),
			}
			continue
		}
		if len(def.WhereClause) > 0 {
			return nil, fmt.Errorf("%s:%d: where clause must name a type parameter", filename, lineOf(def))
		}
		if status := allUnions[futureStatusClass]; status != nil && canonicalFutureStatusName(filename, def.ID.Name) {
			byName[def.ID.Name] = status
			registerUnion(def.ID.Name, status)
			continue
		}
		if compileUnions[def.ID.Name] != nil || unionTemplates[def.ID.Name] != nil {
			return nil, fmt.Errorf("%s:%d: duplicate union %s", filename, lineOf(def), def.ID.Name)
		}
		layout := &unionLayout{source: foreignNominalDeclaration(filename, def), name: def.ID.Name, className: "able/prog/U_" + def.ID.Name}
		if declarationPrefix != "" {
			layout.className = "able/prog/U_" + declarationPrefix + "_" + def.ID.Name
		}
		layout.pending = flattenUnionVariants(def.Variants)
		if len(layout.pending) == 0 {
			return nil, fmt.Errorf("%s:%d: union %s needs a variant", filename, lineOf(def), def.ID.Name)
		}
		byName[layout.name] = layout
		registerUnion(layout.name, layout)
	}
	return byName, nil
}

func (g *gen) unionByClass(class string) *unionLayout {
	return allUnions[class]
}

func variantKey(typ valType) string {
	switch typ.kind {
	case kindWide:
		return typ.integerName()
	case kindFuture:
		return "Future_" + variantKey(futurePayloadABI(typ.futureResult()))
	case kindFloat:
		return "f32"
	case kindDouble:
		return "f64"
	case kindLong:
		return typ.integerName()
	case kindBool:
		return "bool"
	case kindString:
		return "String"
	case kindUnit:
		return "void"
	case kindNil:
		return "nil"
	default:
		name := typ.class
		if i := strings.LastIndex(name, "/"); i >= 0 {
			name = name[i+1:]
		}
		return strings.TrimPrefix(name, "S_")
	}
}

func unionVariantAllowed(typ valType) bool {
	switch typ.kind {
	case kindFieldValue, kindHostHandle, kindWide, kindUnit, kindStruct, kindLong, kindFloat, kindDouble, kindBool, kindString, kindNil, kindInterface, kindArray, kindResult, kindOption, kindPolyFunc, kindFunc, kindFuture, kindChannel, kindMutex, kindDyn, kindRange, kindIter:
		return true
	default:
		return false
	}
}

func (g *gen) variantTag(union, variant valType) int {
	return unionVariantTag(union, variant, g.structs)
}

func unionVariantTag(union, variant valType, structs map[string]*structLayout) int {
	if union.kind != kindUnion || !unionVariantAllowed(variant) {
		return -1
	}
	layout := allUnions[union.class]
	if layout == nil {
		return -1
	}
	for i, candidate := range layout.variants {
		if candidate.same(variant) {
			return i
		}
	}
	if structForm, ok := rangeStructType(variant); ok {
		return unionVariantTag(union, structForm, structs)
	}
	for i, candidate := range layout.variants {
		if candidate.kind == kindFunc && variant.kind == kindFunc && equivalentFunctionCarrier(variant, candidate, structs) {
			return i
		}
		if equivalentFutureCarrier(variant, candidate, structs) {
			return i
		}
	}
	for i, candidate := range layout.variants {
		if candidate.kind == kindInterface && typeImplementsClass(variant, candidate.class, structs) {
			return i
		}
	}
	// A shorthand inside an explicit union still admits its ordinary leaves.
	// Prefer exact variants above; packing is performed by wrapUnion's coercion.
	for i, candidate := range layout.variants {
		if (candidate.kind == kindOption || candidate.kind == kindResult) && assignableType(variant, candidate, structs) {
			return i
		}
	}
	// A primitive widening has the same conversion as a direct typed store.
	// Exact, interface and shorthand alternatives retain their priority.
	widened := -1
	for i, candidate := range layout.variants {
		if primitiveWidening(variant, candidate) && (widened < 0 || closerWidening(variant, candidate, layout.variants[widened])) {
			widened = i
		}
	}
	return widened
}

func (g *gen) fitUnion(got, want valType) (valType, error) {
	if got.kind == kindNever {
		return got, nil
	}
	if want.kind != kindUnion || got.same(want) {
		return got, nil
	}
	tag := g.variantTag(want, got)
	if tag < 0 {
		return got, nil
	}
	if err := g.wrapUnion(want, tag, got); err != nil {
		return valType{}, err
	}
	return want, nil
}

func (g *gen) unifyTypes(types []valType, at ast.Node) (valType, error) {
	var reachable []valType
	for _, typ := range types {
		if typ.kind != kindNever {
			reachable = append(reachable, typ)
		}
	}
	if len(types) > 0 && len(reachable) == 0 {
		return valType{kind: kindNever}, nil
	}
	types = reachable
	if len(types) == 0 {
		return valType{}, g.fail(at, "if must produce a value")
	}
	same := true
	for _, typ := range types[1:] {
		if !typ.same(types[0]) {
			same = false
			break
		}
	}
	if same {
		joined := types[0]
		for _, value := range types[1:] {
			joined = commonTypeEvidence(joined, value)
		}
		return joined, nil
	}
	if whole, found := containingUnion(types); found {
		return whole, nil
	}
	if union := exactUnionFor(types); union != nil {
		return unionType(union), nil
	}
	return g.unionOf(types)
}

func (g *gen) ifValueType(expr *ast.IfExpression) (valType, error) {
	if expr == nil || expr.IfBody == nil {
		return valType{}, g.fail(expr, "if must produce a value")
	}
	blocks := []*ast.BlockExpression{expr.IfBody}
	for _, clause := range expr.ElseIfClauses {
		if clause != nil && clause.Body != nil {
			blocks = append(blocks, clause.Body)
		}
	}
	if expr.ElseBody != nil {
		blocks = append(blocks, expr.ElseBody)
	}
	types, err := g.ifValueArmTypes(expr, blocks)
	if err != nil {
		return valType{}, err
	}
	if expr.ElseBody == nil && g.firstTerminatingIfCondition(expr) < 0 {
		types = append(types, nilType())
	}
	return g.unifyTypes(types, expr)
}

func (g *gen) blockValueType(block *ast.BlockExpression) (valType, error) {
	if g.openIndexCompound(block) != nil {
		return fieldValueType(), nil
	}
	block = g.plannedIndexBlock(block)
	defer g.enterBlockVersions(block)()
	if block == nil || len(block.Body) == 0 {
		return unitType(), nil
	}
	last := block.Body[len(block.Body)-1]
	for _, stmt := range block.Body {
		if g.statementTerminates(stmt) {
			return valType{kind: kindNever}, nil
		}
	}
	if want, converted := g.designatedTail(last, g.hint); converted {
		return want, nil
	}
	return g.statementValueType(last)
}

func emitEntry(pool *constPool) (methodInfo, error) {
	a := newAssembler(pool)
	a.growLocals(1)
	a.noteLocal(0, vinfo{kind: vtObject, class: "[Ljava/lang/String;"})
	a.label("run")
	a.invoke(0xb8, consoleClass, "install", "()V", false)
	a.aload(0)
	a.invoke(0xb8, processStateClass, "installArguments", "([Ljava/lang/String;)V", false)
	a.newObject(entryTaskClass)
	a.dup()
	a.invoke(0xb7, entryTaskClass, "<init>", "()V", true)
	a.invoke(0xb8, futuresClass, "runMain", "(Ljava/lang/Runnable;)V", false)
	a.label("ran")
	a.invoke(0xb8, consoleClass, "flush", "()V", false)
	// A nonzero code from main's result ends the process with it (§15.3).
	a.invoke(0xb8, "able/prog/Diagnostics", "mainExitCode", "()I", false)
	a.dup()
	a.ifBranch(0x99, "clean")
	a.invoke(0xb8, "java/lang/System", "exit", "(I)V", false)
	a.retV()
	a.setStack([]vinfo{{kind: vtInt}})
	a.label("clean")
	a.popInt()
	a.retV()
	a.setStack([]vinfo{{kind: vtObject, class: "java/lang/Throwable"}})
	a.label("failed")
	a.dup()
	a.ldcClass(programClass)
	a.invoke(0xb8, "able/prog/Diagnostics", "uncaught", "(Ljava/lang/Throwable;Ljava/lang/Class;)V", false)
	a.invoke(0xb8, "able/prog/Diagnostics", "exitCode", "(Ljava/lang/Throwable;)I", false)
	a.invoke(0xb8, "java/lang/System", "exit", "(I)V", false)
	a.retV()
	a.handlers = append(a.handlers, exRange{start: "run", end: "ran", handler: "failed", catch: "java/lang/Throwable"})
	return a.finish(0x0009, "main", "([Ljava/lang/String;)V")
}

type unionMethodTemplate struct {
	unionName        string
	static           bool
	typeParams       []string
	constraints      map[string][]string
	ownerConstraints map[string][]string
	fn               *ast.FunctionDefinition
}

type unionMethodSpec struct {
	jvm    string
	desc   string
	ret    valType
	params []valType
}

var unionMethodTemplates []unionMethodTemplate
var unionMethodInfos []methodInfo
var unionMethodSeen map[string]unionMethodSpec

func noteUnionMethods(filename string, module *ast.Module, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) error {
	unionMethodTemplates = nil
	structMethodTemplates = nil
	if module == nil {
		return nil
	}
	if err := checkFieldMethodNames(filename, module, structs); err != nil {
		return err
	}
	if err := noteMethodTargets(filename, module, structs, ifaces); err != nil {
		return err
	}
	for _, stmt := range module.Body {
		block, ok := stmt.(*ast.MethodsDefinition)
		if !ok {
			continue
		}
		unionName, ok := typeNameOf(block.TargetType)
		if !ok {
			if generic, isGeneric := block.TargetType.(*ast.GenericTypeExpression); isGeneric {
				unionName, ok = typeNameOf(generic.Base)
			}
		}
		onUnion := ok && unionTemplates != nil && unionTemplates[unionName] != nil
		if ok && compileUnions != nil && compileUnions[unionName] != nil && compileUnions[unionName].template == "" {
			onUnion = true
		}
		onStruct := false
		ownerParams := []string{}
		if onUnion {
			if tmpl := unionTemplates[unionName]; tmpl != nil {
				ownerParams = tmpl.params
			}
		} else if structTemplates != nil && structTemplates[unionName] != nil {
			onStruct = true
			ownerParams = structTemplates[unionName].typeParams
		} else if ok && structs != nil {
			_, onStruct = structs[unionName]
		}
		if !onUnion && !onStruct {
			continue // General targets bind through aliases and kernel representations.
		}
		if !legacyOwnerParameters(block.TargetType, ownerParams) {
			continue // The shared target matcher binds renamed, fixed or reordered arguments.
		}
		probe := &ast.FunctionDefinition{ID: ast.ID("methods"), GenericParams: block.GenericParams, WhereClause: block.WhereClause}
		if shared, err := methodNeedsSharedBounds(probe, ownerParams, structs, ifaces); err != nil {
			return fmt.Errorf("%s:%d: %w", filename, lineOf(block), err)
		} else if shared {
			continue
		}
		blockParams, blockConstraints, err := methodBlockParams(block, structs, ifaces)
		if err != nil {
			return fmt.Errorf("%s:%d: %w", filename, lineOf(block), err)
		}
		ownerConstraints := map[string][]string{}
		known := append(append([]string{}, ownerParams...), "Self")
		known = append(known, blockParams...)
		if err := addWhereConstraints(block.WhereClause, known, ownerConstraints, structs, ifaces, nil); err != nil {
			return fmt.Errorf("%s:%d: %w", filename, lineOf(block), err)
		}
		for _, name := range blockParams {
			if classes := ownerConstraints[name]; len(classes) > 0 {
				blockConstraints[name] = append(blockConstraints[name], classes...)
				delete(ownerConstraints, name)
			}
		}
		for _, fn := range block.Definitions {
			inferFreeGenerics(fn, ownerParams, structs, ifaces)
			typeParams, err := acceptMethod(filename, block, fn)
			if err != nil {
				return err
			}
			if shared, err := methodNeedsSharedBounds(fn, ownerParams, structs, ifaces); err != nil {
				return fmt.Errorf("%s:%d: %w", filename, lineOf(fn), err)
			} else if shared {
				continue
			}
			constraints, err := collectMethodConstraints(fn, typeParams, structs, ifaces)
			if err != nil {
				return fmt.Errorf("%s:%d: %w", filename, lineOf(fn), err)
			}
			typeParams = mergeMethodParams(blockParams, typeParams)
			if constraints == nil {
				constraints = map[string][]string{}
			}
			for name, classes := range blockConstraints {
				constraints[name] = append(constraints[name], classes...)
			}
			if onUnion {
				unionMethodTemplates = append(unionMethodTemplates, unionMethodTemplate{unionName: unionName, static: methodIsStatic(fn, block.TargetType), typeParams: typeParams, constraints: constraints, ownerConstraints: ownerConstraints, fn: fn})
			} else {
				structMethodTemplates = append(structMethodTemplates, structMethodTemplate{structName: unionName, static: methodIsStatic(fn, block.TargetType), typeParams: typeParams, constraints: constraints, ownerConstraints: ownerConstraints, fn: fn})
			}
		}
	}
	return nil
}

func methodBlockParams(block *ast.MethodsDefinition, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) ([]string, map[string][]string, error) {
	params := []string{}
	constraints := map[string][]string{}
	if block == nil {
		return params, constraints, nil
	}
	seen := map[string]bool{}
	for _, param := range block.GenericParams {
		if param == nil || param.Name == nil || param.Name.Name == "" {
			return nil, nil, fmt.Errorf("this methods block is not lowered yet")
		}
		if seen[param.Name.Name] {
			return nil, nil, fmt.Errorf("duplicate type parameter %s", param.Name.Name)
		}
		seen[param.Name.Name] = true
		params = append(params, param.Name.Name)
		for _, constraint := range param.Constraints {
			if constraint == nil {
				continue
			}
			class, err := constraintClass(constraint, structs, ifaces, nil)
			if err != nil {
				return nil, nil, err
			}
			constraints[param.Name.Name] = append(constraints[param.Name.Name], class)
		}
	}
	return params, constraints, nil
}

func mergeMethodParams(blockParams, methodParams []string) []string {
	out := append([]string{}, blockParams...)
	seen := map[string]bool{}
	for _, name := range blockParams {
		seen[name] = true
	}
	for _, name := range methodParams {
		if !seen[name] {
			out = append(out, name)
		}
	}
	return out
}

func unionMethodTemplateFor(unionName, name string) (unionMethodTemplate, bool) {
	return findUnionMethod(unionName, name, false)
}

func findUnionMethod(unionName, name string, static bool) (unionMethodTemplate, bool) {
	for _, method := range unionMethodTemplates {
		if method.unionName == unionName && method.static == static && method.fn != nil && method.fn.ID != nil && method.fn.ID.Name == name {
			return method, true
		}
	}
	return unionMethodTemplate{}, false
}

func (g *gen) ensureUnionMethod(layout *unionLayout, fn *ast.FunctionDefinition, typeParams []string, extra map[string]valType, ownerConstraints map[string][]string) (unionMethodSpec, error) {
	suffix := ""
	for _, name := range typeParams {
		suffix += "_" + variantKey(extra[name])
	}
	key := layout.className + "." + fn.ID.Name + suffix
	if spec, ok := unionMethodSeen[key]; ok {
		return spec, nil
	}
	self := unionType(layout)
	bound := map[string]valType{}
	for name, typ := range layout.subst {
		bound[name] = typ
	}
	for name, typ := range extra {
		bound[name] = typ
	}
	if err := ownerBoundError(layout.subst, self, ownerConstraints, g.structs); err != nil {
		return unionMethodSpec{}, g.fail(fn, "%v", err)
	}
	params := make([]valType, 0, len(fn.Params))
	for _, param := range fn.Params {
		_, typ, err := paramType(param, g.structs, self, g.ifaces, bound)
		if err != nil {
			return unionMethodSpec{}, err
		}
		params = append(params, typ)
	}
	ret := valType{kind: kindVoid}
	if fn.ReturnType != nil {
		var err error
		ret, err = resolveMethodReturn(fn.ReturnType, self, g.structs, g.ifaces, bound)
		if err != nil {
			return unionMethodSpec{}, err
		}
	}
	spec := unionMethodSpec{
		jvm:    "m_" + strings.TrimPrefix(layout.className, "able/prog/U_") + "_" + fn.ID.Name + suffix,
		desc:   methodDesc(params, ret),
		ret:    ret,
		params: params,
	}
	unionMethodSeen[key] = spec
	sig := &fnSig{
		name:   fn.ID.Name,
		jvm:    spec.jvm,
		params: params,
		ret:    ret,
		desc:   spec.desc,
		fn:     fn,
		self:   self,
		subst:  bound,
	}
	info, err := emitFunction(g.file, g.a.pool, sig, g.fns, g.spawns, g.structs, g.arrays, g.ifaces, g.generics, g.specs)
	if err != nil {
		delete(unionMethodSeen, key)
		return unionMethodSpec{}, err
	}
	unionMethodInfos = append(unionMethodInfos, info)
	return spec, nil
}

func (g *gen) emitUnionMethod(obj valType, name string, args []ast.Expression, typeArgs []ast.TypeExpression, at ast.Node) (valType, error) {
	layout := unionValueLayout(obj)
	if layout == nil || layout.template == "" {
		return valType{}, g.fail(at, "method %s is not lowered yet", name)
	}
	method, ok := unionMethodTemplateFor(layout.template, name)
	if !ok {
		return valType{}, g.fail(at, "method %s is not lowered yet", name)
	}
	fn := method.fn
	if len(args) != len(fn.Params)-1 {
		return valType{}, g.fail(at, "method %s expects %d arguments", name, len(fn.Params)-1)
	}
	extra, err := g.methodTypeArgs(method.typeParams, method.constraints, typeArgs, fn.Params, args, at)
	if err != nil {
		return valType{}, err
	}
	spec, err := g.ensureUnionMethod(layout, fn, method.typeParams, extra, method.ownerConstraints)
	if err != nil {
		return valType{}, err
	}
	for i, arg := range args {
		want := spec.params[i+1]
		typ, err := g.emitExpected(arg, want)
		if err != nil {
			return valType{}, err
		}
		typ, err = g.fitUnion(typ, want)
		if err != nil {
			return valType{}, err
		}
		if !g.assignable(typ, want) {
			return valType{}, g.fail(arg, "argument %d has the wrong type", i+1)
		}
	}
	g.a.invoke(0xb8, programClass, spec.jvm, spec.desc, false)
	return spec.ret, nil
}

func (g *gen) staticUnionMethodType(unionName, name string, args []ast.Expression, typeArgs []ast.TypeExpression, at ast.Node) (valType, bool, error) {
	if union := compileUnions[unionName]; union != nil && union.template == "" {
		return g.concreteStaticUnionType(union, name, args, typeArgs, at)
	}
	tmpl := unionTemplates[unionName]
	if tmpl == nil {
		return valType{}, false, nil
	}
	method, ok := findUnionMethod(tmpl.name, name, true)
	if !ok {
		if _, instance := findUnionMethod(tmpl.name, name, false); instance {
			return valType{}, true, g.fail(at, "%s.%s needs a value", unionName, name)
		}
		return valType{}, false, nil
	}
	layout, extra, err := g.prepareStaticUnion(tmpl, method, args, typeArgs, at)
	if err != nil {
		return valType{}, true, err
	}
	ret, err := g.staticUnionReturn(layout, method, extra, at)
	if err != nil {
		return valType{}, true, err
	}
	return ret, true, nil
}

func (g *gen) concreteStaticUnionType(union *unionLayout, name string, args []ast.Expression, typeArgs []ast.TypeExpression, at ast.Node) (valType, bool, error) {
	method, ok := findUnionMethod(union.name, name, true)
	if !ok {
		if _, instance := findUnionMethod(union.name, name, false); instance {
			return valType{}, true, g.fail(at, "%s.%s needs a value", union.name, name)
		}
		return valType{}, false, nil
	}
	fn := method.fn
	if len(args) != len(fn.Params) {
		return valType{}, true, g.fail(at, "method %s expects %d arguments", name, len(fn.Params))
	}
	extra, err := g.methodTypeArgs(method.typeParams, method.constraints, typeArgs, fn.Params, args, at)
	if err != nil {
		return valType{}, true, err
	}
	ret, err := g.staticUnionReturn(union, method, extra, at)
	if err != nil {
		return valType{}, true, err
	}
	return ret, true, nil
}

func (g *gen) staticUnionReturn(layout *unionLayout, method unionMethodTemplate, extra map[string]valType, at ast.Node) (valType, error) {
	self := unionType(layout)
	if err := ownerBoundError(layout.subst, self, method.ownerConstraints, g.structs); err != nil {
		return valType{}, g.fail(at, "%v", err)
	}
	return resolveMethodReturn(method.fn.ReturnType, self, g.structs, g.ifaces, mergeSubst(layout.subst, extra))
}

func (g *gen) emitStaticUnionCall(unionName, name string, args []ast.Expression, typeArgs []ast.TypeExpression, at ast.Node) (valType, bool, error) {
	if union := compileUnions[unionName]; union != nil && union.template == "" {
		method, ok := findUnionMethod(union.name, name, true)
		if !ok {
			if _, instance := findUnionMethod(union.name, name, false); instance {
				return valType{}, true, g.fail(at, "%s.%s needs a value", unionName, name)
			}
			return valType{}, false, nil
		}
		return g.emitPreparedUnionCall(union, method, nil, args, typeArgs, at)
	}
	tmpl := unionTemplates[unionName]
	if tmpl == nil {
		return valType{}, false, nil
	}
	method, ok := findUnionMethod(tmpl.name, name, true)
	if !ok {
		if _, instance := findUnionMethod(tmpl.name, name, false); instance {
			return valType{}, true, g.fail(at, "%s.%s needs a value", unionName, name)
		}
		return valType{}, false, nil
	}
	layout, extra, err := g.prepareStaticUnion(tmpl, method, args, typeArgs, at)
	if err != nil {
		return valType{}, true, err
	}
	return g.emitPreparedUnionCall(layout, method, extra, args, nil, at)
}

func (g *gen) emitPreparedUnionCall(layout *unionLayout, method unionMethodTemplate, extra map[string]valType, args []ast.Expression, typeArgs []ast.TypeExpression, at ast.Node) (valType, bool, error) {
	fn := method.fn
	if extra == nil {
		var err error
		extra, err = g.methodTypeArgs(method.typeParams, method.constraints, typeArgs, fn.Params, args, at)
		if err != nil {
			return valType{}, true, err
		}
	}
	if len(args) != len(fn.Params) {
		return valType{}, true, g.fail(at, "method %s expects %d arguments", fn.ID.Name, len(fn.Params))
	}
	spec, err := g.ensureUnionMethod(layout, fn, method.typeParams, extra, method.ownerConstraints)
	if err != nil {
		return valType{}, true, err
	}
	for i, arg := range args {
		typ, err := g.emitExpected(arg, spec.params[i])
		if err != nil {
			return valType{}, true, err
		}
		typ, err = g.fitUnion(typ, spec.params[i])
		if err != nil {
			return valType{}, true, err
		}
		if !g.assignable(typ, spec.params[i]) {
			return valType{}, true, g.fail(arg, "argument %d has the wrong type", i+1)
		}
	}
	g.a.invoke(0xb8, programClass, spec.jvm, spec.desc, false)
	return spec.ret, true, nil
}

func (g *gen) prepareStaticUnion(tmpl *unionTemplate, method unionMethodTemplate, args []ast.Expression, typeArgs []ast.TypeExpression, at ast.Node) (*unionLayout, map[string]valType, error) {
	fn := method.fn
	if fn == nil || fn.ID == nil || len(args) != len(fn.Params) {
		count := 0
		if fn != nil {
			count = len(fn.Params)
		}
		return nil, nil, g.fail(at, "method expects %d arguments", count)
	}
	owner := map[string]bool{}
	for _, name := range tmpl.params {
		owner[name] = true
	}
	methodParams := make([]string, 0, len(method.typeParams))
	for _, name := range method.typeParams {
		if !owner[name] {
			methodParams = append(methodParams, name)
		}
	}
	all := append(append([]string{}, tmpl.params...), methodParams...)
	extra, err := g.methodTypeArgs(all, method.constraints, typeArgs, fn.Params, args, at)
	if err != nil {
		return nil, nil, err
	}
	if extra == nil {
		extra = map[string]valType{}
	}
	unionArgs := make([]valType, len(tmpl.params))
	for i, name := range tmpl.params {
		unionArgs[i] = extra[name]
	}
	typ, err := instantiateUnion(tmpl, unionArgs, g.structs, g.ifaces)
	if err != nil {
		return nil, nil, g.fail(at, "%v", err)
	}
	layout := unionValueLayout(typ)
	if layout == nil {
		return nil, nil, g.fail(at, "union %s is not lowered yet", tmpl.name)
	}
	return layout, extra, nil
}
