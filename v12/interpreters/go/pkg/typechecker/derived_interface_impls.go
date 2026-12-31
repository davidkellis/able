package typechecker

import "able/interpreter-go/pkg/ast"

// An impl of an interface with base interfaces also implements those bases:
// the impl supplies or inherits their methods. `impl SizedIterator u8 for R`
// makes R an `Iterator u8`, and `impl Eq for R` makes it a `PartialEq R`.
func (c *Checker) implementsThroughDerivedInterface(subject Type, iface InterfaceType, args []Type) bool {
	for i := range c.implementations {
		spec := &c.implementations[i]
		if len(spec.Interface.Bases) == 0 {
			continue
		}
		bindings, _, ok := c.matchImplementationTarget(subject, spec.Target, spec.TypeParams)
		if !ok {
			continue
		}
		if !c.implicitImplementationVisible(spec, subject) {
			continue
		}
		childArgs := substituteTypes(spec.InterfaceArgs, bindings)
		// `impl Enumerable A for Array` leaves A to the subject: `Array String`
		// implements `Enumerable String`, and no other.
		arity := interfaceConstructorArity(spec.Interface)
		if _, holes, applied := c.interfaceSelfConstructor(subject, arity); applied && len(childArgs) >= arity {
			copy(childArgs[len(childArgs)-arity:], holes)
		}
		if !baseInterfacesInclude(spec.Interface, childArgs, subject, iface, args, 0) {
			continue
		}
		substitution := cloneTypeMap(bindings)
		if substitution == nil {
			substitution = map[string]Type{}
		}
		substitution["Self"] = subject
		c.anchorCurrentConstraintProof()
		obligations := substituteObligations(populateObligationSubjects(spec.Obligations, subject), substitution)
		if ok, _, _ := c.obligationSetSatisfied(obligations); ok {
			return true
		}
	}
	return false
}

func baseInterfacesInclude(child InterfaceType, childArgs []Type, subject Type, target InterfaceType, targetArgs []Type, depth int) bool {
	if depth > 8 {
		return false
	}
	subst := interfaceBaseSubstitution(child, childArgs, subject)
	for _, base := range child.Bases {
		baseIface, baseArgs, ok := interfaceFromType(base)
		if !ok {
			continue
		}
		baseArgs = substituteTypes(baseArgs, subst)
		if baseIface.InterfaceName == target.InterfaceName && interfaceArgsEquivalent(baseArgs, targetArgs) {
			return true
		}
		if baseInterfacesInclude(baseIface, baseArgs, subject, target, targetArgs, depth+1) {
			return true
		}
	}
	return false
}

// interfaceBaseSubstitution binds the names an interface's base list may use.
func interfaceBaseSubstitution(child InterfaceType, childArgs []Type, subject Type) map[string]Type {
	subst := map[string]Type{"Self": subject}
	if pattern, ok := child.SelfTypePattern.(*ast.SimpleTypeExpression); ok && pattern.Name != nil {
		subst[pattern.Name.Name] = subject
	}
	for i, param := range child.TypeParams {
		if param.Name != "" && i < len(childArgs) && childArgs[i] != nil {
			subst[param.Name] = childArgs[i]
		}
	}
	return subst
}

func interfaceArgsEquivalent(have, want []Type) bool {
	if len(want) == 0 {
		return true
	}
	if len(have) != len(want) {
		return false
	}
	for i := range want {
		if have[i] == nil || want[i] == nil || isUnknownType(have[i]) || isUnknownType(want[i]) {
			continue
		}
		if !typeAssignable(have[i], want[i]) || !typeAssignable(want[i], have[i]) {
			return false
		}
	}
	return true
}
