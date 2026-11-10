package typechecker

// Expected interface types (§7.1.4). When a call's expected type is an
// interface application `I A1 … An` and its result is a nominal `N T1 … Tm`
// other than I, the single most-specific visible unnamed implementation
// `impl I B1 … Bn for N P1 … Pm` relates the two: P is unified with the
// call's result, and the implementation's interface arguments B with A. The
// expected type binds only parameters that are still unbound (or pending
// literals); argument bindings always take precedence.
func (c *Checker) inferThroughExpectedInterface(result, expected Type, subst map[string]Type) bool {
	ifaceName, ifaceArgs, ok := interfaceApplication(expected)
	if !ok {
		return false
	}
	nominal := nominalBaseName(result)
	if nominal == "" || nominal == ifaceName {
		return false
	}
	var chosen *ImplementationSpec
	bestScore := -1
	tie := false
	for i := range c.implementations {
		spec := &c.implementations[i]
		if spec.ImplName != "" || spec.InterfaceName != ifaceName || nominalBaseName(spec.Target) != nominal {
			continue
		}
		if len(spec.InterfaceArgs) != len(ifaceArgs) {
			continue
		}
		score := typeSpecificityScore(spec.Target)
		switch {
		case score > bestScore:
			chosen, bestScore, tie = spec, score, false
		case score == bestScore:
			tie = true
		}
	}
	if chosen == nil || tie {
		return false
	}
	implSubst := make(map[string]Type)
	_ = c.inferTypeArguments(chosen.Target, result, implSubst, nil, -1)
	trial := make(map[string]Type, len(subst))
	for name, bound := range subst {
		if bound != nil && !isUnknownType(bound) && !isPendingIntegerLiteral(bound) {
			trial[name] = bound
		}
	}
	for i, arg := range chosen.InterfaceArgs {
		_ = c.inferTypeArguments(substituteType(arg, implSubst), ifaceArgs[i], trial, nil, -1)
	}
	changed := false
	for name, bound := range trial {
		existing, ok := subst[name]
		if ok && existing != nil && !isUnknownType(existing) && !isPendingIntegerLiteral(existing) {
			continue
		}
		subst[name] = bound
		changed = true
	}
	return changed
}

// interfaceApplication splits an interface type or application into its name
// and arguments.
func interfaceApplication(t Type) (string, []Type, bool) {
	switch v := t.(type) {
	case InterfaceType:
		return v.InterfaceName, nil, v.InterfaceName != ""
	case AppliedType:
		if iface, ok := v.Base.(InterfaceType); ok && iface.InterfaceName != "" {
			return iface.InterfaceName, v.Arguments, true
		}
	case AliasType:
		if target, _ := instantiateAlias(v, nil); target != nil {
			return interfaceApplication(target)
		}
	}
	return "", nil, false
}
