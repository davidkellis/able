package typechecker

import (
	"fmt"
	"strings"
)

func (c *Checker) lookupMethod(object Type, name string, allowMethodSets bool, allowTypeQualified bool) (FunctionType, bool, string) {
	c.lastMethodSelection = MethodSelection{}
	if builtin, ok := builtinFixedIntegerArithmeticMethod(object, name); ok {
		return builtin, true, ""
	}
	bestFn, bestScore, found, detail := c.lookupMethodInMethodSets(object, name, allowMethodSets, allowTypeQualified)
	methodSetSelection := c.lastMethodSelection
	c.boundMethodReceiver = nil
	if !found {
		if method, ok := c.appliedBoundMethod(object, name, allowTypeQualified); ok {
			c.lastMethodSelection, c.boundMethodReceiver = MethodSelection{}, object
			return method, true, ""
		}
	}
	c.lastMethodSelection = MethodSelection{}
	implFn, implScore, implFound, implDetail := c.lookupMethodInImplementations(object, name, true)
	implementationSelection := c.lastMethodSelection
	if implFound && (!found || implScore > bestScore) {
		c.recordActiveMethodSelection(implementationSelection)
		return c.withoutRangeElementBounds(object, implFn), true, ""
	}
	if found {
		c.recordActiveMethodSelection(methodSetSelection)
		return c.withoutRangeElementBounds(object, bestFn), true, ""
	}
	if detail != "" {
		return FunctionType{}, false, detail
	}
	if method, ok := c.structuralEqualityMethod(object, name); ok && implDetail == "" {
		return method, true, ""
	}
	return FunctionType{}, false, implDetail
}

func (c *Checker) lookupMethodInMethodSets(object Type, name string, allowMethodSets bool, allowTypeQualified bool) (FunctionType, int, bool, string) {
	if len(c.methodSets) == 0 || !allowMethodSets {
		return FunctionType{}, -1, false, ""
	}
	type candidate struct {
		fn        FunctionType
		score     int
		selection MethodSelection
		pkg       string
	}
	var candidates []candidate
	for _, spec := range c.methodSets {
		subst, score, ok := matchMethodTarget(object, spec.Target, spec.TypeParams)
		if !ok {
			continue
		}
		substitution := cloneTypeMap(subst)
		if substitution == nil {
			substitution = make(map[string]Type)
		}
		if object != nil {
			substitution["Self"] = object
		}
		method, ok := spec.Methods[name]
		methodOverloads := spec.Overloads[name]
		derivedFromConstraints := false
		if len(methodOverloads) == 0 && ok {
			methodOverloads = []MethodOverloadSpec{{
				Function:      method,
				TypeQualified: spec.TypeQualified != nil && spec.TypeQualified[name],
			}}
		}
		if len(methodOverloads) == 0 {
			if inferred, inferredOK := c.methodFromMethodSetConstraints(spec.Obligations, substitution, name); inferredOK {
				method = inferred
				methodOverloads = []MethodOverloadSpec{{Function: method}}
				derivedFromConstraints = true
			}
		}
		if len(methodOverloads) == 0 {
			continue
		}
		prepared := make([]FunctionType, 0, len(methodOverloads))
		for _, overload := range methodOverloads {
			if overload.TypeQualified && !allowTypeQualified {
				continue
			}
			currentSubstitution := cloneTypeMap(substitution)
			if overload.TypeQualified && len(currentSubstitution) > 0 {
				for _, param := range spec.TypeParams {
					if param.Name == "" {
						continue
					}
					if val, exists := currentSubstitution[param.Name]; exists &&
						(val == nil || isUnknownType(val)) {
						delete(currentSubstitution, param.Name)
					}
				}
			}
			current := overload.Function
			if c.typeQualifiedSelfValue && !overload.TypeQualified {
				current = quantifyMethodOwner(current, spec, currentSubstitution)
			}
			if len(currentSubstitution) > 0 {
				current = substituteFunctionScope(current, currentSubstitution)
			}
			if len(spec.Obligations) > 0 && !derivedFromConstraints {
				obligations := populateObligationSubjects(spec.Obligations, object)
				obligations = substituteObligations(obligations, currentSubstitution)
				if len(obligations) > 0 {
					ownerLabel := methodSetOwnerLabel(spec, currentSubstitution, name)
					for i := range obligations {
						if obligations[i].Owner == "" || !strings.Contains(obligations[i].Owner, "::") {
							obligations[i].Owner = ownerLabel
						}
					}
					current.Obligations = append(current.Obligations, obligations...)
				}
			}
			if c.typeQualifiedSelfLookup && overload.TypeQualified {
				continue
			}
			if shouldBindSelfParam(current, object) && !overload.TypeQualified && !c.typeQualifiedSelfLookup {
				current = bindMethodType(current)
			}
			prepared = append(prepared, current)
		}
		if len(prepared) == 0 {
			continue
		}
		method = prepared[0]
		if len(prepared) > 1 {
			method = FunctionType{Return: UnknownType{}}
		}
		selection := MethodSelection{
			Kind:              MethodSelectionMethodSet,
			MethodSet:         spec.Definition,
			Target:            spec.Target,
			GenericNamedUnion: methodSetTargetsGenericNamedUnion(spec),
			Overloads:         prepared,
		}
		if len(prepared) == 1 {
			selection.Function = prepared[0].Definition
		}
		candidates = append(candidates, candidate{
			fn:        method,
			score:     score,
			selection: selection,
			pkg:       spec.Package,
		})
	}
	if len(candidates) == 0 {
		return FunctionType{}, -1, false, ""
	}
	bestIdx := 0
	for idx := 1; idx < len(candidates); idx++ {
		if candidates[idx].score > candidates[bestIdx].score {
			bestIdx = idx
		}
	}
	best := candidates[bestIdx]
	named := -1 // the tied method whose name the call site binds (spec 9.4)
	for idx, cand := range candidates {
		if cand.score == best.score && functionSignaturesEquivalent(cand.fn, best.fn) && c.memberAccessEnv != nil && c.methodNearness(c.memberAccessEnv, name, cand.selection.Function) == nearOwn {
			if named >= 0 {
				named = -1
				break
			}
			named = idx
		}
	}
	if named >= 0 {
		c.lastMethodSelection = candidates[named].selection
		return candidates[named].fn, candidates[named].score, true, ""
	}
	var tied []string
	for _, cand := range candidates {
		if cand.score == best.score && functionSignaturesEquivalent(cand.fn, best.fn) {
			tied = append(tied, methodSetLabel(cand.selection, cand.pkg, name, cand.fn))
		}
	}
	if len(tied) > 1 {
		return FunctionType{}, -1, false, strings.TrimPrefix(ambiguousOverloadMessage(tied), "typechecker: ")
	}
	// Different signatures form one pool wherever they were declared (spec 9.4).
	pool := append([]FunctionType(nil), best.selection.Overloads...)
	for idx, cand := range candidates {
		if idx == bestIdx {
			continue
		}
		for _, overload := range cand.selection.Overloads {
			if !overloadPoolHides(pool, overload, cand.score < best.score) {
				pool = append(pool, overload)
			}
		}
	}
	if len(pool) > len(best.selection.Overloads) {
		selection := best.selection
		selection.Overloads, selection.Function = pool, nil
		c.lastMethodSelection = selection
		return FunctionType{Return: UnknownType{}}, best.score, true, ""
	}
	c.lastMethodSelection = best.selection
	return best.fn, best.score, true, ""
}

// overloadPoolHides reports a method another one in the pool replaces: the
// same signature, or, from a less specific target, the same arity.
func overloadPoolHides(pool []FunctionType, method FunctionType, lessSpecific bool) bool {
	for _, known := range pool {
		if functionSignaturesEquivalent(known, method) || lessSpecific && len(known.Params) == len(method.Params) {
			return true
		}
	}
	return false
}

func (c *Checker) methodFromMethodSetConstraints(obligations []ConstraintObligation, substitution map[string]Type, methodName string) (FunctionType, bool) {
	if len(obligations) == 0 {
		return FunctionType{}, false
	}
	for _, ob := range obligations {
		if ob.Constraint == nil {
			continue
		}
		constraint := ob.Constraint
		if len(substitution) > 0 {
			constraint = substituteType(constraint, substitution)
		}
		res := c.resolveConstraintInterfaceType(constraint)
		if res.err != "" {
			continue
		}
		if res.iface.Methods == nil {
			continue
		}
		method, ok := res.iface.Methods[methodName]
		if !ok {
			continue
		}
		replacement := cloneTypeMap(substitution)
		if len(res.iface.TypeParams) > 0 {
			if replacement == nil {
				replacement = make(map[string]Type)
			}
			for idx, param := range res.iface.TypeParams {
				var arg Type = UnknownType{}
				if idx < len(res.args) && res.args[idx] != nil {
					arg = res.args[idx]
				}
				replacement[param.Name] = arg
			}
		}
		if len(replacement) > 0 {
			method = substituteFunctionScope(method, replacement)
		}
		return method, true
	}
	return FunctionType{}, false
}

func methodSetOwnerLabel(spec MethodSetSpec, substitution map[string]Type, methodName string) string {
	subject, ok := substitution["Self"]
	if !ok || subject == nil || isUnknownType(subject) {
		subject = spec.Target
	}
	label := nonEmpty(typeName(subject))
	return fmt.Sprintf("methods for %s::%s", label, methodName)
}

type implementationMethodBuild struct {
	fn           FunctionType
	substitution map[string]Type
	actualArgs   []Type
}

func (c *Checker) buildImplementationMethodCandidate(spec *ImplementationSpec, object Type, name string) (implementationMethodBuild, int, bool, string) {
	if _, written := spec.Methods[name]; !written && spec.Interface.InterfaceName != "" && !spec.Interface.DefaultMethods[name] {
		return implementationMethodBuild{}, 0, false, "" // Most implementations, for most names.
	}
	if !c.implicitImplementationVisible(spec, object) {
		return implementationMethodBuild{}, 0, false, ""
	}
	iface := spec.Interface
	if iface.InterfaceName == "" {
		if res := c.interfaceFromName(spec.InterfaceName); res.err == "" && res.iface.InterfaceName != "" {
			iface = res.iface
		}
	}
	method, ok := spec.Methods[name]
	written := ok
	if !ok {
		if iface.InterfaceName != "" && iface.DefaultMethods != nil && iface.DefaultMethods[name] {
			if ifaceMethod, found := iface.Methods[name]; found {
				method = ifaceMethod
				ok = true
			}
		}
	}
	if !ok {
		return implementationMethodBuild{}, 0, false, ""
	}
	subst, score, ok := c.matchImplementationTarget(object, spec.Target, spec.TypeParams)
	if !ok {
		return implementationMethodBuild{}, 0, false, ""
	}
	substitution := cloneTypeMap(subst)
	if substitution == nil {
		substitution = make(map[string]Type)
	}
	if object != nil {
		substitution["Self"] = object
	}
	if iface.InterfaceName != "" {
		extendImplementationSubstitution(substitution, iface, spec.InterfaceArgs)
		applySelfPatternBindings(c, substitution, *spec, iface)
		c.applySelfPatternConstructorSubstitution(substitution, iface, object)
		selfType := method
		if c.interfaceStaticMethod(iface, name) {
			// No parameter carries the receiver; the implemented type does.
			selfType = FunctionType{}
			if interfaceConstructorArity(iface) != 0 {
				selfType.Params = []Type{applyInterfaceArgsToTargetType(spec.Target, constructorHoleArguments(iface, spec.InterfaceArgs))}
			}
		}
		c.bindImplementationParamsFromSelf(substitution, selfType, object)
	}
	// `Array.unit(5)` leaves the arguments of its type to the call (spec 10.3.2).
	var open []GenericParamSpec
	static := c.interfaceStaticMethod(iface, name)
	for _, param := range spec.TypeParams {
		if param.Name == "" {
			continue
		}
		if static && c.leftToCall(substitution[param.Name]) {
			open = append(open, param)
			substitution[param.Name] = TypeParameterType{ParameterName: param.Name}
		}
		if _, ok := substitution[param.Name]; !ok {
			substitution[param.Name] = UnknownType{}
		}
	}
	interfaceScope := cloneTypeMap(substitution)
	restoreImplementationParams(substitution, *spec, subst)
	actualArgs := make([]Type, len(spec.InterfaceArgs))
	for i, arg := range spec.InterfaceArgs {
		actualArgs[i] = substituteType(arg, substitution)
	}
	var substitutedObligations []ConstraintObligation
	if len(spec.Obligations) > 0 {
		populated := populateObligationSubjects(spec.Obligations, object)
		substitutedObligations = substituteObligations(populated, substitution)
		if ok, detail, ob := c.obligationSetSatisfied(substitutedObligations); !ok {
			annotated := annotateImplementationFailure(detail, *spec, object, substitution, actualArgs, ob)
			return implementationMethodBuild{}, 0, false, annotated + c.shallowCopyNote(object, name)
		}
	}
	if written {
		method = substituteFunctionScope(method, substitution)
	} else {
		bindInterfaceParams(interfaceScope, iface, actualArgs)
		method = substituteFunctionScope(method, interfaceScope)
	}
	method.TypeParams = append(open, method.TypeParams...)
	if len(substitutedObligations) > 0 {
		method.Obligations = append(method.Obligations, substitutedObligations...)
	}
	// An impl for an interface (`impl Iterable T for Iterator T`) writes that
	// interface as its self type; the receiver is any type implementing it.
	if !c.interfaceStaticMethod(iface, name) && (shouldBindSelfParam(method, object) || shouldBindSelfParam(method, substituteType(spec.Target, substitution))) {
		method = bindMethodType(method)
	}
	return implementationMethodBuild{
		fn:           method,
		substitution: substitution,
		actualArgs:   actualArgs,
	}, score, true, ""
}

// leftToCall reports the argument of a type that only names its constructor.
func (c *Checker) leftToCall(argument Type) bool {
	if parameter, ok := argument.(TypeParameterType); ok {
		return !c.typeParamInScope(parameter.ParameterName)
	}
	return argument == nil || isUnknownType(argument)
}

type implementationMethodCandidate struct {
	match  implementationMatch
	method FunctionType
	score  int
}

func (c *Checker) lookupMethodInImplementations(object Type, name string, allow bool) (FunctionType, int, bool, string) {
	if len(c.implementations) == 0 || !allow {
		return FunctionType{}, -1, false, ""
	}
	var (
		candidates []implementationMethodCandidate
		bestDetail string
	)
	implementations := c.implementations
	bit := nameBit(name)
	for i := range implementations {
		spec := &implementations[i]
		if spec.methodNames != 0 && spec.methodNames&bit == 0 {
			continue
		}
		if c.callsValue() && spec.InterfaceName != applyInterface {
			continue
		}
		method, score, ok, detail := c.buildImplementationMethodCandidate(spec, object, name)
		if !ok {
			if detail != "" && len(detail) > len(bestDetail) {
				bestDetail = detail
			}
			continue
		}
		candidates = append(candidates, implementationMethodCandidate{
			match: implementationMatch{
				spec:           *spec,
				substitution:   method.substitution,
				actualArgs:     method.actualArgs,
				specificity:    computeImplementationSpecificity(*spec),
				constraintKeys: buildImplementationConstraintKeySet(*spec),
				isConcrete:     !implementationTargetUsesTypeParams(spec.Target),
			},
			method: method.fn,
			score:  score,
		})
	}
	if len(candidates) == 0 {
		if hint := c.hiddenMethodHint(object, name); hint != "" {
			bestDetail = hint
		}
		return FunctionType{}, -1, false, bestDetail
	}
	candidates = c.dropInheritedImplementationCopies(candidates, name)
	if len(candidates) == 1 {
		cand := candidates[0]
		c.lastMethodSelection = methodSelectionForImplementation(cand.match.spec)
		return cand.method, cand.score, true, ""
	}
	contenders := undominatedMethodCandidates(candidates)
	best := contenders[0]
	if len(contenders) == 1 {
		c.lastMethodSelection = methodSelectionForImplementation(best.match.spec)
		return best.method, best.score, true, ""
	}
	if overloadedByInterfaceArguments(contenders) {
		c.lastMethodSelection = methodSelectionForImplementation(best.match.spec)
		c.lastMethodSelection.InterfaceArguments = true
		c.lastMethodSelection.Overloads = nil
		for _, contender := range contenders {
			c.lastMethodSelection.Overloads = append(c.lastMethodSelection.Overloads, contender.method)
		}
		return FunctionType{Return: UnknownType{}}, best.score, true, ""
	}
	return FunctionType{}, -1, false, c.ambiguousImplementationMethod(contenders, object, name)
}

func (c *Checker) lookupImplementationNamespaceMethod(ns ImplementationNamespaceType, name string) (FunctionType, string, bool) {
	if ns.Impl == nil {
		return FunctionType{}, "implementation has no methods", false
	}
	method, ok := ns.Impl.Methods[name]
	if !ok {
		method, ok = c.namedImplementationDefault(ns.Impl, name)
	}
	if !ok {
		label := "implementation"
		if ns.Impl.ImplName != "" {
			label = fmt.Sprintf("implementation '%s'", ns.Impl.ImplName)
		}
		return FunctionType{}, fmt.Sprintf("%s has no method '%s'", label, name), false
	}
	substitution := make(map[string]Type)
	target := ns.Impl.Target
	if target != nil {
		substitution["Self"] = target
	}
	if iface := ns.Impl.Interface; iface.InterfaceName != "" {
		extendImplementationSubstitution(substitution, iface, ns.Impl.InterfaceArgs)
	} else if res := c.interfaceFromName(ns.Impl.InterfaceName); res.err == "" && res.iface.InterfaceName != "" {
		extendImplementationSubstitution(substitution, res.iface, ns.Impl.InterfaceArgs)
	}
	for _, param := range ns.Impl.TypeParams {
		if param.Name == "" {
			continue
		}
		if _, ok := substitution[param.Name]; !ok {
			substitution[param.Name] = TypeParameterType{ParameterName: param.Name}
		}
	}
	if len(substitution) > 0 {
		method = substituteFunctionScope(method, substitution)
	}
	if len(ns.Impl.Obligations) > 0 {
		obligations := populateObligationSubjects(ns.Impl.Obligations, target)
		obligations = substituteObligations(obligations, substitution)
		method.Obligations = append(method.Obligations, obligations...)
	}
	return method, "", true
}

func (c *Checker) lookupUfcsInherentMethod(object Type, name string) (FunctionType, bool) {
	if len(c.methodSets) == 0 {
		return FunctionType{}, false
	}
	var (
		found     bool
		bestScore = -1
		bestFn    FunctionType
	)
	for _, spec := range c.methodSets {
		subst, score, ok := matchMethodTarget(object, spec.Target, spec.TypeParams)
		if !ok {
			continue
		}
		substitution := cloneTypeMap(subst)
		if substitution == nil {
			substitution = make(map[string]Type)
		}
		if object != nil {
			substitution["Self"] = object
		}
		method, ok := spec.Methods[name]
		derivedFromConstraints := false
		if !ok {
			if inferred, inferredOK := c.methodFromMethodSetConstraints(spec.Obligations, substitution, name); inferredOK {
				method = inferred
				ok = true
				derivedFromConstraints = true
			}
		}
		if !ok {
			continue
		}
		if len(substitution) > 0 {
			method = substituteFunctionScope(method, substitution)
		}
		if len(spec.Obligations) > 0 && !derivedFromConstraints {
			obligations := populateObligationSubjects(spec.Obligations, object)
			obligations = substituteObligations(obligations, substitution)
			if len(obligations) > 0 {
				ownerLabel := methodSetOwnerLabel(spec, substitution, name)
				for i := range obligations {
					if obligations[i].Owner == "" || !strings.Contains(obligations[i].Owner, "::") {
						obligations[i].Owner = ownerLabel
					}
				}
				method.Obligations = append(method.Obligations, obligations...)
			}
		}
		if !shouldBindSelfParam(method, object) {
			continue
		}
		method = bindMethodType(method)
		if !found || score > bestScore {
			bestScore = score
			bestFn = method
			found = true
		}
	}
	return bestFn, found
}

func (c *Checker) functionWithoutMethod(env *Environment, object Type, name string, methodFound bool) (Type, bool) {
	if methodFound {
		return nil, false
	}
	return c.lookupUfcsFreeFunction(env, object, name)
}

func (c *Checker) lookupUfcsFreeFunction(env *Environment, object Type, name string) (Type, bool) {
	if env == nil {
		return nil, false
	}
	typ, ok := env.Lookup(name)
	if !ok {
		return nil, false
	}
	switch fnType := typ.(type) {
	case FunctionType:
		if bound, ok := c.bindUfcsReceiver(fnType, object); ok {
			c.memberFunctionUsed = true
			return bound, true
		}
		return nil, false
	case FunctionOverloadType:
		matches := make([]FunctionType, 0, len(fnType.Overloads))
		origins := make([]FunctionType, 0, len(fnType.Overloads))
		for _, overload := range fnType.Overloads {
			bound, ok := c.bindUfcsReceiver(overload, object)
			if !ok {
				continue
			}
			duplicate := false
			for _, existing := range origins {
				if functionSignaturesEquivalent(existing, overload) {
					duplicate = true
					break
				}
			}
			if duplicate {
				continue
			}
			matches = append(matches, bound)
			origins = append(origins, overload)
		}
		if len(matches) == 0 {
			return nil, false
		}
		c.memberFunctionUsed = true
		if len(matches) == 1 {
			return matches[0], true
		}
		return FunctionOverloadType{Overloads: matches}, true
	default:
		return nil, false
	}
}

func (c *Checker) lookupTypeParamMethod(paramName, methodName string) (FunctionType, bool) {
	constraints := c.typeParamConstraints(paramName)
	for _, constraint := range constraints {
		if fnType, ok := c.methodFromConstraint(paramName, constraint, methodName); ok {
			return fnType, true
		}
	}
	// `impl Iterable T for Iterator T` serves every `I: Iterator T`.
	for _, constraint := range constraints {
		if _, _, ok := interfaceFromType(constraint); ok {
			if fnType, _, ok, _ := c.lookupMethodInImplementations(constraint, methodName, true); ok {
				return fnType, true
			}
		}
	}
	return FunctionType{}, false
}

func (c *Checker) methodFromConstraint(paramName string, constraint Type, methodName string) (FunctionType, bool) {
	res := c.resolveConstraintInterfaceType(constraint)
	if res.err != "" {
		return FunctionType{}, false
	}
	if res.iface.Methods == nil {
		return FunctionType{}, false
	}
	method, ok := res.iface.Methods[methodName]
	if !ok {
		return FunctionType{}, false
	}
	bindReceiver := len(method.Params) > 0 && isExactSelfType(method.Params[0])
	subst := make(map[string]Type)
	subst["Self"] = TypeParameterType{ParameterName: paramName}
	for idx, spec := range res.iface.TypeParams {
		var arg Type = UnknownType{}
		if idx < len(res.args) && res.args[idx] != nil {
			arg = res.args[idx]
		}
		subst[spec.Name] = arg
	}
	if len(subst) > 0 {
		method = substituteFunctionScope(method, subst)
	}
	if bindReceiver {
		method = bindMethodType(method)
	}
	return method, true
}

func bindMethodType(method FunctionType) FunctionType {
	if len(method.Params) == 0 {
		return method
	}
	params := make([]Type, len(method.Params)-1)
	copy(params, method.Params[1:])
	return FunctionType{
		Params:           params,
		Return:           method.Return,
		TypeParams:       method.TypeParams,
		Where:            method.Where,
		Obligations:      method.Obligations,
		Definition:       method.Definition,
		receiverParam:    method.receiverParam,
		receiverConcrete: method.receiverConcrete,
	}
}

func functionSignaturesEquivalent(a, b FunctionType) bool {
	if len(a.Params) != len(b.Params) {
		return false
	}
	for i := range a.Params {
		if !typesEquivalentForSignature(a.Params[i], b.Params[i]) {
			return false
		}
	}
	return true
}

func shouldBindSelfParam(method FunctionType, subject Type) bool {
	if len(method.Params) == 0 {
		return false
	}
	first := method.Params[0]
	if typesEquivalentForSignature(first, subject) {
		return true
	}
	switch v := first.(type) {
	case TypeParameterType:
		return v.ParameterName == "Self"
	default:
		if infoParam, ok := structInfoFromType(first); ok {
			if infoSubject, ok := structInfoFromType(subject); ok && infoParam.name != "" && infoParam.name == infoSubject.name {
				return true
			}
		}
	}
	if subject != nil && !isUnknownType(subject) {
		if typeAssignable(subject, first) {
			return true
		}
	}
	return false
}

// bindImplementationParamsFromSelf binds implementation parameters that the
// target alone leaves open, such as A in `impl Enumerable A for Array`, by
// unifying the method's self parameter (`C A`, with C already bound to the
// constructor) with the receiver: `Array A` against `Array i32` gives A = i32.
func (c *Checker) bindImplementationParamsFromSelf(substitution map[string]Type, method FunctionType, object Type) {
	if object == nil || isUnknownType(object) || len(method.Params) == 0 || isExactSelfType(method.Params[0]) {
		return // `self: Self` says nothing, and names in object are the caller's.
	}
	// Unknown entries mark parameters still to be solved; keep them as
	// variables so unification with the receiver can bind them.
	known := make(map[string]Type, len(substitution))
	for name, typ := range substitution {
		if typ != nil && !isUnknownType(typ) {
			known[name] = typ
		}
	}
	selfParam := substituteType(method.Params[0], known)
	inferred := make(map[string]Type)
	_ = c.inferTypeArguments(selfParam, object, inferred, nil, -1)
	changed := false
	for name, typ := range inferred {
		if typ == nil || isUnknownType(typ) {
			continue
		}
		if existing, ok := substitution[name]; !ok || shouldOverrideSelfPatternPlaceholder(existing, name) {
			substitution[name] = typ
			changed = true
		}
	}
	if !changed {
		return
	}
	// Interface parameters mapped to implementation parameters follow them.
	for name, typ := range substitution {
		if param, ok := typ.(TypeParameterType); ok && param.ParameterName != name {
			if bound, ok := substitution[param.ParameterName]; ok && bound != nil && !isUnknownType(bound) {
				if _, still := bound.(TypeParameterType); !still {
					substitution[name] = bound
				}
			}
		}
	}
}

// shallowCopyNote ends the message about a collection whose items cannot be
// cloned: it can still be copied with the same items.
func (c *Checker) shallowCopyNote(object Type, name string) string {
	if name != "clone" || object == nil {
		return ""
	}
	previous := c.lastMethodSelection
	defer func() { c.lastMethodSelection = previous }()
	if _, ok, _ := c.lookupMethod(object, "clone_shallow", true, false); !ok {
		return ""
	}
	return "; clone_shallow() makes a new collection with the same items"
}
