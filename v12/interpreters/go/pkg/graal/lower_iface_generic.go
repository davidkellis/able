package graal

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

func instantiateInterface(filename string, template *ifaceLayout, args []valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) (*ifaceLayout, error) {
	if template == nil {
		return nil, fmt.Errorf("missing interface")
	}
	if template.template != nil {
		template = template.template
	}
	if len(args) != len(template.typeParams) {
		return nil, fmt.Errorf("interface %s expects %d type arguments", template.name, len(template.typeParams))
	}
	args, err := interfaceArgumentDictionaries(template, args, structs, ifaces)
	if err != nil {
		return nil, err
	}
	className := ifaceClassName(template, args)
	if spec := template.specs[className]; spec != nil {
		ifaces[className] = spec
		return semanticInterfaceLayout(spec, args, structs, ifaces)
	}
	spec := &ifaceLayout{
		declaration: template.declaration,
		composite:   template.composite,
		home:        template.home,
		name:        template.name,
		className:   className,
		template:    template,
		args:        erasedInterfaceArguments(args),
		idPrefix:    template.idPrefix,
		selfPattern: template.selfPattern,
		selfName:    template.selfName,
	}
	if template.specs == nil {
		template.specs = map[string]*ifaceLayout{}
	}
	template.specs[className] = spec
	ifaces[className] = spec
	allIfaces[className] = spec
	subst := make(map[string]valType, len(template.typeParams))
	for i, name := range template.typeParams {
		subst[name] = args[i]
	}
	structs, ifaces, leave := enterInterfaceTypes(template, structs, ifaces)
	defer leave()
	seen := map[string]bool{}
	for _, sig := range template.sigs {
		method, err := ifaceMethodFrom(filename, sig, structs, ifaces, spec, subst)
		if err != nil {
			return nil, err
		}
		if seen[method.name] {
			return nil, fmt.Errorf("%s:%d: duplicate method %s", filename, lineOf(sig), method.name)
		}
		seen[method.name] = true
		keepMethod(spec, method)
	}
	if err := applyInterfaceBases(filename, spec, template.baseExprs, subst, structs, ifaces); err != nil {
		return nil, err
	}
	eraseInterfaceLayoutEvidence(spec)
	return semanticInterfaceLayout(spec, args, structs, ifaces)
}

func satisfyWhere(where []*ast.WhereClauseConstraint, params []string, args []valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) error {
	constraints := map[string][]string{}
	if err := addWhereConstraints(where, params, constraints, structs, ifaces, nil); err != nil {
		return err
	}
	index := map[string]int{}
	for i, name := range params {
		index[name] = i
	}
	for name, classes := range constraints {
		arg := args[index[name]]
		for _, class := range classes {
			if !typeImplementsClass(arg, class, structs) {
				return fmt.Errorf("%s does not implement %s", name, class)
			}
		}
	}
	return nil
}

func applyInterfaceBases(filename string, spec *ifaceLayout, exprs []ast.TypeExpression, subst map[string]valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) error {
	seen := map[string]bool{}
	for _, expr := range exprs {
		if containsInterfaceSelf(expr, spec) {
			spec.selfBases = append(spec.selfBases, expr)
			continue
		}
		base, err := interfaceByType(expr, structs, ifaces, subst)
		if err != nil {
			return err
		}
		if seen[base.className] || base.className == spec.className {
			return fmt.Errorf("%s:%d: interface %s repeats base %s", filename, lineOf(expr), spec.name, base.name)
		}
		seen[base.className] = true
		if base.className == errorClass {
			recordIfaceBase(spec.className, errorClass)
			continue
		}
		spec.bases = append(spec.bases, base)
		recordIfaceBase(spec.className, base.className)
		if err := inheritMethods(filename, spec, base, expr, structs, ifaces); err != nil {
			return err
		}
	}
	return nil
}

func ifaceClassName(template *ifaceLayout, args []valType) string {
	var b strings.Builder
	b.WriteString("able/prog/I_")
	if template.idPrefix != "" {
		b.WriteString(template.idPrefix)
		b.WriteByte('_')
	}
	b.WriteString(template.name)
	for _, arg := range args {
		b.WriteByte('_')
		b.WriteString(typeKey(arg))
	}
	return b.String()
}

func ifaceSpecKey(name string, args []valType) string {
	var b strings.Builder
	b.WriteString(name)
	for _, arg := range args {
		b.WriteByte('_')
		b.WriteString(typeKey(arg))
	}
	return b.String()
}

func resolveAppliedInterface(generic *ast.GenericTypeExpression, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType) (valType, bool, error) {
	base, ok := generic.Base.(*ast.SimpleTypeExpression)
	if !ok || base == nil || base.Name == nil || base.Name.Name == "Array" {
		return valType{}, false, nil
	}
	iface := ifaces[base.Name.Name]
	if iface == nil {
		return valType{}, false, nil
	}
	if len(iface.typeParams) == 0 || iface.template != nil {
		return valType{}, true, fmt.Errorf("interface %s does not take type arguments", iface.name)
	}
	if len(generic.Arguments) != len(iface.typeParams) {
		return valType{}, true, fmt.Errorf("interface %s expects %d type arguments", iface.name, len(iface.typeParams))
	}
	args := make([]valType, len(generic.Arguments))
	for i, arg := range generic.Arguments {
		typ, err := resolveTypeEnv(arg, structs, ifaces, subst)
		if err != nil {
			return valType{}, true, err
		}
		args[i] = typ
	}
	spec, err := instantiateInterface("", iface, args, structs, ifaces)
	if err != nil {
		return valType{}, true, err
	}
	return valType{kind: kindInterface, class: spec.className, arguments: append([]valType(nil), spec.args...)}, true, nil
}

func methodsNamed(obj valType, name string, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, contexts ...*ifaceLayout) ([]boundMethod, error) {
	if obj.kind != kindInterface {
		found := implementedMethods(obj, name, structs)
		if len(found) == 0 && obj.kind == kindUnion {
			if follows, err := followUnionMethod(obj, name, structs, ifaces); err != nil {
				return nil, err
			} else if follows {
				found = implementedMethods(obj, name, structs)
			}
		}
		if len(contexts) > 0 && contexts[0] != nil {
			var exact, inherited []boundMethod
			for _, candidate := range found {
				if candidate.iface.className == contexts[0].className {
					exact = append(exact, candidate)
				} else if interfaceProvides(contexts[0], candidate.iface.className) {
					inherited = append(inherited, candidate)
				}
			}
			if len(exact) > 0 {
				return mostSpecificImplementationMethods(exact)
			}
			if len(inherited) > 0 {
				return mostSpecificImplementationMethods(inherited)
			}
		}
		return mostSpecificImplementationMethods(withoutReplaced(separateBaseMethods(found), func(bound boundMethod) ifaceMethod { return bound.method }))
	}
	if obj.kind != kindInterface {
		return nil, nil
	}
	iface, err := interfaceValueLayout(obj, structs, ifaces)
	if err != nil {
		return nil, err
	}
	if iface != nil {
		var found []boundMethod
		for _, method := range iface.methods {
			if method.name == name {
				found = append(found, boundMethod{iface: iface, method: interfaceValueMethod(iface, method)})
			}
		}
		if len(found) > 0 {
			return found, nil
		}
	}
	if layout := implementationLayout(obj, structs); layout != nil {
		var found []boundMethod
		for _, bound := range layout.methodImpls {
			if bound.method.name == name && !bound.method.static && dictionaryAllows(obj, bound.iface) {
				found = append(found, bound)
			}
		}
		return found, nil
	}
	return nil, nil
}

func implementedMethods(obj valType, name string, structs map[string]*structLayout) []boundMethod {
	var found []boundMethod
	for _, layout := range implementationLayoutsFor(obj, structs) {
		for _, bound := range layout.methodImpls {
			if bound.method.name == name && !bound.method.static && dictionaryAllows(obj, bound.iface) {
				found = append(found, bound)
			}
		}
	}
	return found
}

func matchingMethod(found []boundMethod, argTypes []valType, structs map[string]*structLayout) (boundMethod, error) {
	found = distinctBoundMethods(found)
	if len(found) == 1 {
		return found[0], nil
	}
	name := found[0].method.name
	matches := 0
	var match boundMethod
	for _, candidate := range found {
		if len(candidate.method.params) != len(argTypes) {
			continue
		}
		ok := true
		for i, arg := range argTypes {
			if !assignableType(arg, candidate.method.params[i], structs) || !argumentDictionariesMatch(arg, candidate.method.params[i], structs) {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		match = candidate
		matches++
	}
	if matches == 1 {
		return match, nil
	}
	if matches == 0 {
		return boundMethod{}, fmt.Errorf("method %s has no matching implementation", name)
	}
	return boundMethod{}, fmt.Errorf("method %s is ambiguous", name)
}

func assignableType(got, want valType, structs map[string]*structLayout) bool {
	if got.kind == kindNever {
		return true // A path without a value imposes no carrier requirement.
	}
	if got.same(want) {
		return true
	}
	if got.kind == kindFunc && want.kind == kindFunc {
		return equivalentFunctionCarrier(got, want, structs) || convertibleFunction(got, want, structs)
	}
	if sameCallableRepresentation(got, want) && equivalentCallableMember(got, want, structs) {
		return true
	}
	if want.kind == kindUnion && unionVariantTag(want, got, structs) >= 0 {
		return true
	}
	if (got.kind == kindOption || got.kind == kindResult) && got.elem != nil {
		failure := nilType()
		if got.kind == kindResult {
			failure = errorType()
		}
		return assignableType(*got.elem, want, structs) && assignableType(failure, want, structs) || unionViewOf(got, want, structs)
	}
	if got.kind == kindUnion && !got.same(want) {
		for _, layout := range allUnions {
			if layout.className == got.class {
				for _, variant := range layout.variants {
					if _, grouped := assignableGroup(got, variant, want, structs); !grouped && !assignableType(variant, want, structs) {
						return unionViewOf(got, want, structs)
					}
				}
				return true
			}
		}
	}
	if want.kind == kindResult && want.elem != nil {
		return isError(got, structs) || outcomeMemberAssignable(got, *want.elem, structs)
	}
	if want.kind == kindUnit {
		return true
	}
	if want.kind == kindOption && want.elem != nil && (got.kind == kindNil || outcomeMemberAssignable(got, *want.elem, structs)) {
		return true
	}
	if got.same(want) || primitiveWidening(got, want) {
		return true
	}
	if want.kind == kindUnion {
		return unionVariantTag(want, got, structs) >= 0
	}
	return want.kind == kindInterface && typeImplementsClass(got, want.class, structs)
}

// unionViewOf reports a union that converts to the interface in want through
// an implementation of its own (spec 10.2.5).
func unionViewOf(union, want valType, structs map[string]*structLayout) bool {
	if want.kind == kindResult && valueError(union, structs) {
		return true
	}
	if (want.kind == kindOption || want.kind == kindResult) && want.elem != nil {
		want = *want.elem
	}
	return want.kind == kindInterface && typeImplementsClass(union, want.class, structs)
}

// outcomeMemberAssignable checks the success member of `!T` or `?T`. Only an
// exactly void expectation discards a value (spec 4.1); a `void` member of
// `!void` or `?void` holds only void.
func outcomeMemberAssignable(got, member valType, structs map[string]*structLayout) bool {
	if member.kind == kindUnit {
		// A dynamic value is checked when it arrives (coerceOpenVoidCompletion).
		return got.kind == kindUnit || got.kind == kindNever || got.kind == kindFieldValue
	}
	return assignableType(got, member, structs)
}

func (g *gen) argTypes(found []boundMethod, args []ast.Expression) ([]valType, error) {
	if len(found) < 2 && (len(found) == 0 || found[0].method.specialization == "") {
		return nil, nil
	}
	out := make([]valType, len(args))
	for i, arg := range args {
		typ, err := g.inferType(arg)
		if err != nil {
			return nil, err
		}
		out[i] = typ
	}
	return out, nil
}

func constraintClass(constraint *ast.InterfaceConstraint, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType) (string, error) {
	if constraint == nil || constraint.InterfaceType == nil {
		return "", fmt.Errorf("constraint must be a lowered interface")
	}
	if name, ok := typeNameOf(constraint.InterfaceType); ok {
		iface := ifaces[name]
		if iface != nil && len(iface.typeParams) > 0 && iface.className == "" {
			return "", fmt.Errorf("interface %s needs type arguments", name)
		}
		if iface != nil && iface.className != "" {
			return iface.className, nil
		}
	}
	typ, err := resolveTypeEnv(constraint.InterfaceType, structs, ifaces, subst)
	if err != nil {
		return "", err
	}
	if typ.kind != kindInterface {
		return "", fmt.Errorf("constraint must be a lowered interface")
	}
	return typ.class, nil
}

// argumentParams are the parameters a call's arguments fill: all but the receiver.
func (m ifaceMethod) argumentParams() []*ast.FunctionParameter {
	if m.static {
		return m.sig.Params
	}
	return m.sig.Params[1:]
}

func keepMethod(layout *ifaceLayout, method ifaceMethod) {
	if method.generic {
		layout.genericMethods = append(layout.genericMethods, method)
		return
	}
	layout.methods = append(layout.methods, method)
}

func genericIfaceMethod(filename string, sig *ast.FunctionSignature, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, iface *ifaceLayout, subst map[string]valType) (ifaceMethod, error) {
	static := len(sig.Params) == 0 || !interfaceSelfType(paramTypeExpr(sig.Params[0]), iface)
	method := ifaceMethod{
		static:      static,
		staticOnly:  static,
		name:        sig.Name.Name,
		generic:     true,
		constraints: map[string][]string{},
		sig:         sig,
		owner:       iface,
	}
	if len(subst) > 0 {
		method.ifaceSubst = map[string]valType{}
		for key, typ := range subst {
			method.ifaceSubst[key] = typ
		}
	}
	definition := &ast.FunctionDefinition{ID: sig.Name, GenericParams: sig.GenericParams, WhereClause: ordinaryInterfaceWhere(sig.WhereClause, sig.GenericParams, iface)}
	template, err := genericTemplate(filename, definition, structs, ifaces, subst)
	if err != nil {
		return ifaceMethod{}, err
	}
	method.typeParams, method.constraints, method.dependentBounds = template.typeParams, template.constraints, template.dependentBounds
	return method, nil
}

func adoptGenericImpl(filename string, layout *structLayout, via *ifaceLayout, method ifaceMethod, fn *ast.FunctionDefinition, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, bindings ...map[string]valType) error {
	if fn == nil || fn.Body == nil || len(fn.GenericParams) != len(method.typeParams) || len(fn.Params) != len(method.sig.Params) {
		return fmt.Errorf("%s:%d: %s has the wrong parameters", filename, lineOf(fn), method.name)
	}
	if len(fn.InferredGenericParams) > 0 {
		return fmt.Errorf("%s:%d: this impl method is not lowered yet", filename, lineOf(fn))
	}
	var implementationBindings map[string]valType
	if len(bindings) > 0 {
		implementationBindings = bindings[0]
	}
	if err := genericImplWhereMatches(fn, method, implementationBindings, structs, ifaces); err != nil {
		return placeError(filename, fn, err)
	}
	ambient := method.ifaceSubst
	if len(bindings) > 0 {
		ambient = mergeSubst(ambient, bindings[0])
	}
	if err := constructorImplWhereMatches(fn, method, ambient, structs, ifaces); err != nil {
		return placeError(filename, fn, err)
	}
	self := bindSelfConstructor(method.owner, layoutSelfType(layout))
	var subst map[string]valType
	if len(bindings) > 0 {
		subst = mergeSubst(nil, bindings[0])
	}
	receiverBindings := interfaceSelfBindings(method.owner, self, subst)
	if fn.Body != method.sig.DefaultImpl {
		// An impl's parameter names belong to its own declaration, even when
		// one happens to spell an interface parameter's name.
		receiverBindings = mergeSubst(receiverBindings, subst)
	}
	if !method.static {
		_, got, err := paramType(fn.Params[0], structs, self, ifaces, receiverBindings)
		if err != nil || !got.same(self) {
			return fmt.Errorf("%s:%d: %s receiver must be Self", filename, lineOf(fn), method.name)
		}
	}
	for _, existing := range layout.genericImpls {
		if existing.method.name == method.name && existing.method.owner == method.owner && existing.via == via {
			return fmt.Errorf("%s:%d: %s already has a method %s", filename, lineOf(fn), layout.name, method.name)
		}
	}
	if _, arity := interfaceConstructor(method.owner); arity > 0 {
		method.context = via
	}
	layout.addGenericImpls(genericImpl{layout: layout, method: method, fn: fn, via: via, subst: subst})
	return nil
}

func genericMethodsNamed(obj valType, name string, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) ([]ifaceMethod, error) {
	if obj.kind != kindInterface {
		if err := ensureInterfaceImpls(obj, structs); err != nil {
			return nil, err
		}
		var candidates []boundMethod
		for _, layout := range implementationLayoutsFor(obj, structs) {
			for _, impl := range layout.genericImpls {
				if impl.method.name != name || impl.method.static || impl.method.owner == nil || !dictionaryAllows(obj, impl.via) {
					continue
				}
				via := impl.via
				if via == nil {
					via = impl.method.owner
				}
				candidates = append(candidates, boundMethod{iface: via, method: impl.method})
			}
		}
		if len(candidates) == 0 && obj.kind == kindUnion {
			// Made here, it is found the next time round.
			if follows, err := followUnionMethod(obj, name, structs, ifaces); err != nil {
				return nil, err
			} else if follows {
				return followedGenericMethods(obj, name, structs), nil
			}
		}
		candidates = withoutReplaced(candidates, func(bound boundMethod) ifaceMethod { return bound.method })
		selected, err := mostSpecificImplementationMethods(candidates)
		if err != nil {
			return nil, err
		}
		var out []ifaceMethod
		seen := map[*ifaceLayout]bool{}
		for _, candidate := range selected {
			context := interfaceMethodContext(candidate.method)
			if !seen[context] {
				seen[context] = true
				out = append(out, candidate.method)
			}
		}
		return out, nil
	}
	if obj.kind != kindInterface {
		return nil, nil
	}
	iface, err := interfaceValueLayout(obj, structs, ifaces)
	if err != nil {
		return nil, err
	}
	if iface != nil {
		var out []ifaceMethod
		for _, method := range iface.genericMethods {
			if method.name == name && !method.static {
				out = append(out, method)
			}
		}
		if len(out) > 0 {
			return out, nil
		}
	}
	if layout := implementationLayout(obj, structs); layout != nil {
		var out []ifaceMethod
		for _, impl := range layout.genericImpls {
			if impl.method.name == name && !impl.method.static && dictionaryAllows(obj, impl.via) {
				out = append(out, impl.method)
			}
		}
		return out, nil
	}
	return nil, nil
}

func (w *specState) noteGenericMethod(call *ast.FunctionCall, obj valType, name string, env map[string]valType) error {
	templates, err := genericMethodsNamed(obj, name, w.structs, w.ifaces)
	if err != nil {
		return err
	}
	if len(templates) == 0 {
		return nil
	}
	if len(call.Arguments) == 0 {
		return nil // Result context and a nullable tail belong to the typed pass.
	}
	argTypes := make([]valType, len(call.Arguments))
	for i, arg := range call.Arguments {
		if contextualCallArgument(arg) || untypedNumber(arg) {
			return nil
		}
		if _, lambda := arg.(*ast.LambdaExpression); lambda {
			return nil
		}
		typ, err := w.exprType(arg, env)
		if err != nil {
			return nil // The typed pass owns contextual/generic literal inference.
		}
		argTypes[i] = typ
	}
	_, _ = w.demandGenericMethod(templates, call.TypeArguments, argTypes, call, obj)
	return nil // A guessed argument type may not fit; the typed pass decides.
}

func (w *specState) demandGenericMethod(templates []ifaceMethod, explicit []ast.TypeExpression, argTypes []valType, at ast.Node, receiver valType) (ifaceMethod, error) {
	var subst map[string]valType
	if w.fn != nil {
		subst = w.fn.subst
	}
	tmpl, bound, err := bindGenericMethod(templates, receiver, explicit, argTypes, w.structs, w.ifaces, subst)
	if err != nil {
		return ifaceMethod{}, placeError(w.file, at, err)
	}
	return w.materializeMethod(tmpl, bound)
}

// receiverTemplate reads Self in a method's other parameters as the concrete
// receiver's type while the call's type arguments are inferred. The template
// itself stays independent of the receiver.
func receiverTemplate(tmpl ifaceMethod, receiver valType) ifaceMethod {
	if receiver.kind == kindVoid || receiver.kind == kindInterface || tmpl.owner == nil {
		return tmpl
	}
	tmpl.ifaceSubst = interfaceSelfBindings(tmpl.owner, receiver, tmpl.ifaceSubst)
	return tmpl
}

func bindGenericMethod(templates []ifaceMethod, receiver valType, explicit []ast.TypeExpression, argTypes []valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType) (ifaceMethod, map[string]valType, error) {
	templates = distinctMethodTemplates(templates)
	if len(templates) == 1 {
		bound, err := bindOneMethod(receiverTemplate(templates[0], receiver), explicit, argTypes, structs, ifaces, subst)
		return templates[0], bound, err
	}
	matches := 0
	var found ifaceMethod
	var bound map[string]valType
	for _, tmpl := range templates {
		got, err := bindOneMethod(receiverTemplate(tmpl, receiver), explicit, argTypes, structs, ifaces, subst)
		if err != nil {
			continue
		}
		found = tmpl
		bound = got
		matches++
	}
	if matches == 1 {
		return found, bound, nil
	}
	name := templates[0].name
	if matches == 0 {
		return ifaceMethod{}, nil, fmt.Errorf("method %s has no matching implementation", name)
	}
	return ifaceMethod{}, nil, fmt.Errorf("method %s is ambiguous", name)
}

func bindOneMethod(tmpl ifaceMethod, explicit []ast.TypeExpression, argTypes []valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType) (map[string]valType, error) {
	sigParams := tmpl.argumentParams()
	if len(argTypes) != len(sigParams) {
		return nil, fmt.Errorf("method %s expects %d arguments", tmpl.name, len(sigParams))
	}
	if len(explicit) > 0 && len(explicit) != len(tmpl.typeParams) {
		return nil, fmt.Errorf("method %s expects %d type arguments", tmpl.name, len(tmpl.typeParams))
	}
	merged := map[string]valType{}
	for key, typ := range subst {
		merged[key] = typ
	}
	for key, typ := range tmpl.ifaceSubst {
		merged[key] = typ
	}
	isParam := map[string]bool{}
	for _, name := range tmpl.typeParams {
		isParam[name] = true
	}
	bound := map[string]valType{}
	if len(explicit) > 0 {
		for i, arg := range explicit {
			typ, err := resolveTypeEnv(arg, structs, ifaces, merged)
			if err != nil {
				return nil, err
			}
			bound[tmpl.typeParams[i]] = typ
		}
	}
	err := func() error {
		// Explicit arguments use the caller's names. Signature patterns belong
		// to the interface declaration; restore the caller for proof selection.
		caller := activeGlobals
		structs, ifaces, leave := enterInterfaceTypes(tmpl.owner, structs, ifaces)
		defer leave()
		activeGlobals = caller
		for i, param := range sigParams {
			if err := bindTypeExpr(paramTypeExpr(param), argTypes[i], bound, isParam, structs, ifaces, merged); err != nil {
				return err
			}
		}
		return nil
	}()
	if err != nil {
		return nil, namedInference(err, tmpl.typeParams, tmpl.name)
	}
	for _, name := range tmpl.typeParams {
		if _, ok := bound[name]; !ok {
			return nil, &pendingTypeArgument{name: name, callee: tmpl.name}
		}
	}
	dependent, err := tmpl.resolvedBounds(bound, structs, ifaces)
	if err != nil {
		return nil, err
	}
	for _, name := range tmpl.typeParams {
		classes := append(append([]string(nil), tmpl.constraints[name]...), dependent[name]...)
		got, err := bindConstraintDictionaries(bound[name], classes, structs, ifaces)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		bound[name] = got
	}
	return bound, nil
}

func (w *specState) materializeMethod(tmpl ifaceMethod, bound map[string]valType) (result ifaceMethod, err error) {
	owner := tmpl.owner
	context := interfaceMethodContext(tmpl)
	slots := owner
	if concreteConstructorContext(tmpl) {
		slots = context
	}
	if context.methodSpecs == nil {
		context.methodSpecs = map[string]ifaceMethod{}
	}
	key := methodSpecKey(owner, tmpl, bound)
	if err := context.methodErrors[key]; err != nil {
		return ifaceMethod{}, err
	}
	if concrete, ok := context.methodSpecs[key]; ok {
		return concrete, nil
	}
	defer func() {
		if err != nil {
			if context.methodErrors == nil {
				context.methodErrors = map[string]error{}
			}
			context.methodErrors[key] = err
			delete(context.methodSpecs, key)
			delete(slots.slotSpecs, key)
		}
	}()
	subst := map[string]valType{}
	for key, typ := range tmpl.ifaceSubst {
		subst[key] = typ
	}
	for key, typ := range bound {
		subst[key] = typ
	}
	concrete, err := resolveIfaceMethod(w.file, tmpl.sig, w.structs, w.ifaces, owner, subst)
	if err != nil {
		return ifaceMethod{}, err
	}
	concrete.specialization = key
	concrete.methodSubst = copyEnv(bound)
	concrete.staticOnly = concrete.staticOnly || concreteConstructorContext(tmpl)
	context.methodSpecs[key] = concrete
	if !concrete.staticOnly {
		publishInterfaceSpecialization(tmpl, concrete)
	}
	if slots.slotSpecs[key] {
		return concrete, nil
	}
	if slots.slotSpecs == nil {
		slots.slotSpecs = map[string]bool{}
	}
	slots.slotSpecs[key] = true
	copied := map[string]valType{}
	for name, typ := range bound {
		copied[name] = typ
	}
	specializedSlots++
	slots.specialized = append(slots.specialized, specializedMethod{tmpl: tmpl, bound: copied, concrete: concrete, scope: currentTypes(), evidence: bodyEvidence})
	seen := map[string]bool{}
	for _, layout := range allImplementationLayouts(w.structs) {
		if layout == nil || seen[layout.className] {
			continue
		}
		impl, ok := implFor(layout, tmpl)
		if !ok {
			continue
		}
		seen[layout.className] = true
		sig, err := buildImplSpec(w.file, impl, concrete, bound, w.structs, w.ifaces)
		if unmetSelfBound(err) {
			layout.noteUnmetMethod(tmpl.name, err)
			continue
		}
		if err != nil {
			return ifaceMethod{}, err
		}
		// Resolving a dependent obligation can publish this same function while
		// constructing another receiver. Keep one callable entry for that target.
		if forwarderReady(layout, sig.jvm) {
			continue
		}
		if w.specs[sig.jvm] == nil {
			w.specs[sig.jvm] = sig
			w.fresh = append(w.fresh, sig)
		}
		via := impl.via
		if via == nil {
			via = owner
		}
		stored := concrete
		if concrete.staticOnly {
			stored, err = concreteInterfaceMethod(concrete, layoutSelfType(layout), w.structs, w.ifaces, mergeSubst(tmpl.ifaceSubst, bound))
			if err != nil {
				return ifaceMethod{}, err
			}
		}
		stored = implementationMethodSignature(stored, sig).under(impl.method)
		layout.methodImpls = append(layout.methodImpls, boundMethod{iface: via, method: stored, jvm: sig.jvm, sig: sig})
	}
	return concrete, nil
}

func publishSpecialized(iface *ifaceLayout, concrete ifaceMethod) {
	desc := interfaceMethodJVM(concrete) + methodDesc(concrete.params, concrete.ret)
	for _, existing := range iface.methods {
		if interfaceMethodJVM(existing)+methodDesc(existing.params, existing.ret) == desc {
			return
		}
	}
	iface.methods = append(iface.methods, concrete)
}

func inheritedGeneric(iface *ifaceLayout, tmpl ifaceMethod) (ifaceMethod, bool) {
	for _, method := range iface.genericMethods {
		if method.declaredName() == tmpl.declaredName() && method.owner == tmpl.owner && method.sig == tmpl.sig {
			return method, true
		}
	}
	return ifaceMethod{}, false
}

func methodSpecKey(owner *ifaceLayout, method ifaceMethod, bound map[string]valType) string {
	base := owner.name
	if len(owner.args) > 0 {
		base = ifaceSpecKey(owner.name, owner.args)
	}
	if concreteConstructorContext(method) {
		base += "_for_" + typeKey(implementationTarget(method.context)) + "_" + implementationIdentity(method.context)
	}
	return specJVM(base+"_"+method.declaredName(), method.typeParams, bound, nil)
}

func implFor(layout *structLayout, tmpl ifaceMethod) (genericImpl, bool) {
	for _, impl := range layout.genericImpls {
		if impl.method.declaredName() == tmpl.declaredName() && impl.method.owner == tmpl.owner {
			if concreteConstructorContext(tmpl) && impl.via != tmpl.context {
				continue
			}
			return impl, true
		}
	}
	return genericImpl{}, false
}

func buildImplSpec(filename string, impl genericImpl, concrete ifaceMethod, bound map[string]valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) (*fnSig, error) {
	source := impl.via
	if impl.source != nil {
		source = impl.source
	}
	// Generic code uses the implementations chosen at its call (§10.3.5), which
	// neither the interface's nor the implementation's package need import.
	callSite := currentTypes()
	if source != nil && source.implementation != nil && source.implementation.site != nil && source.implementation.site.home != nil {
		previous := currentTypes()
		defer previous.activate()
		home := source.implementation.site.home
		home.types.activate()
		structs, ifaces = home.structs, home.ifaces
	}
	subst := mergeSubst(mergeSubst(impl.layout.subst, impl.method.ifaceSubst), impl.subst)
	for i, name := range impl.method.typeParams {
		parameter := impl.fn.GenericParams[i]
		if parameter == nil || parameter.Name == nil {
			return nil, fmt.Errorf("generic parameter is missing a name")
		}
		subst[parameter.Name.Name] = bound[name]
	}
	concrete.ifaceSubst = impl.method.ifaceSubst
	actual, err := concreteInterfaceMethod(concrete, layoutSelfType(impl.layout), structs, ifaces, subst, callSite)
	if err != nil {
		return nil, err
	}
	definition := *impl.fn
	definition.GenericParams = nil
	definition.InferredGenericParams = nil
	definition.WhereClause = nil
	via := impl.via
	if via == nil {
		via = impl.method.owner
	}
	sig, err := implMethodSig(filename, structs, ifaces, impl.layout, via, &definition, actual.under(impl.method), subst, callSite)
	if err != nil {
		return nil, err
	}
	sig.jvm += "_" + specJVM(impl.method.name, impl.method.typeParams, bound, nil)
	sig.name = sig.jvm
	if sig.home == nil && source != nil && source.implementation != nil && source.implementation.site != nil {
		sig.home = source.implementation.site.home
	}
	sourceOrigins[&definition] = sourceFile(impl.fn, filename)
	return sig, nil
}

// build specializes impl for a method another caller already materialized,
// from that caller's scope.
func (spec specializedMethod) build(filename string, impl genericImpl, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) (*fnSig, error) {
	previous, evidence := currentTypes(), bodyEvidence
	spec.scope.activate()
	bodyEvidence = spec.evidence
	defer func() {
		previous.activate()
		bodyEvidence = evidence
	}()
	return buildImplSpec(filename, impl, spec.concrete, spec.bound, structs, ifaces)
}

// specializedSlots counts the specializations of all interfaces, so that a
// layout is looked at again only after a new one.
var specializedSlots int

func missingGenericImpls(filename string, specs map[string]*fnSig, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) ([]*fnSig, error) {
	var fresh []*fnSig
	for _, layout := range genericImplLayouts(structs) {
		done := genericImplProgress{specializedSlots, len(layout.genericImpls)}
		if layout.bridged == done && implementationMemo == "" {
			continue
		}
		for index := range layout.genericImpls {
			impl := &layout.genericImpls[index]
			owner := impl.method.owner
			if owner == nil {
				continue
			}
			var constructed []specializedMethod
			if concreteConstructorContext(impl.method) {
				constructed = impl.method.context.specialized
			}
			now, before := genericImplProgress{len(owner.specialized), len(constructed)}, impl.bridged
			if implementationMemo == "off" {
				before = genericImplProgress{}
			} else if now == before && implementationMemo != "verify" {
				continue
			}
			specializations := owner.specialized
			if len(constructed) != 0 {
				specializations = append(append([]specializedMethod(nil), specializations...), constructed...)
			}
			for position, spec := range specializations {
				if spec.tmpl.declaredName() != impl.method.declaredName() || spec.tmpl.owner != impl.method.owner {
					continue
				}
				bridged := position < before.owner
				if position >= now.owner {
					bridged = position-now.owner < before.extra
				}
				if bridged && implementationMemo != "verify" {
					continue
				}
				sig, err := spec.build(filename, *impl, structs, ifaces)
				if unmetSelfBound(err) {
					layout.noteUnmetMethod(impl.method.name, err)
					continue
				}
				if err != nil {
					return nil, err
				}
				if forwarderReady(layout, sig.jvm) {
					continue
				}
				if bridged {
					panic(fmt.Sprintf("ablegraal: bridged generic implementation %s needs a new forwarder %s", impl.method.name, sig.jvm))
				}
				if specs[sig.jvm] == nil {
					specs[sig.jvm] = sig
					fresh = append(fresh, sig)
				}
				via := impl.via
				if via == nil {
					via = owner
				}
				stored := spec.concrete
				if stored.staticOnly {
					stored, err = concreteInterfaceMethod(stored, layoutSelfType(layout), structs, ifaces, mergeSubst(impl.method.ifaceSubst, spec.bound), spec.scope)
					if err != nil {
						return nil, err
					}
				}
				stored = implementationMethodSignature(stored, sig).under(impl.method)
				layout.methodImpls = append(layout.methodImpls, boundMethod{iface: via, method: stored, jvm: sig.jvm, sig: sig})
			}
			layout.genericImpls[index].bridged = now
		}
		layout.bridged = done
	}
	return fresh, nil
}

func forwarderReady(layout *structLayout, jvm string) bool {
	for _, bound := range layout.methodImpls {
		if bound.jvm == jvm {
			return true
		}
	}
	return false
}
