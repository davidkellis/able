package typechecker

import "fmt"

// unprovenParameterBounds reports the obligations of a call in a generic body
// that are about the enclosing declaration's own type parameters and do not
// follow from their bounds (§9.5). Obligations about concrete types wait for
// the end of the module.
func (c *Checker) unprovenParameterBounds(obligations []ConstraintObligation) []Diagnostic {
	var diags []Diagnostic
	reported := map[string]int{}
	for _, ob := range obligations {
		if ob.undetermined || !implementationTargetUsesTypeParams(ob.Subject) || !c.typeOverScopedParameters(ob.Subject) || !c.typeOverScopedParameters(ob.Constraint) {
			continue
		}
		res := c.resolveConstraintInterfaceType(ob.Constraint)
		if res.err != "" || interfaceExplicitParamCountFromType(res.iface) > 0 && len(res.args) == 0 {
			continue
		}
		if c.parametersProve(openApplication(ob.Subject, ob.places), res.iface, res.args) {
			continue
		}
		detail := fmt.Sprintf("%s does not implement %s", formatType(ob.Subject), formatInterfaceApplication(res.iface, writtenBoundArguments(res.args, ob.places)))
		diag := Diagnostic{
			Message: fmt.Sprintf("typechecker: %s constraint on %s is not satisfied: %s", ob.Owner, ob.TypeParam, detail),
			Node:    ob.Node,
		}
		// A block's bound arrives with the block and with its method; name the method.
		if at, again := reported[detail]; again {
			diags[at] = diag
			continue
		}
		reported[detail] = len(diags)
		diags = append(diags, diag)
	}
	return diags
}

// parametersProve reports whether the bounds in scope prove that subject
// implements iface.
func (c *Checker) parametersProve(subject Type, iface InterfaceType, args []Type) bool {
	// Proofs are cached by type; one about parameters holds only in this scope.
	proofs, stack := c.constraintProofs, c.constraintProofStack
	c.constraintProofs, c.constraintProofStack = nil, nil
	c.provingParameters++
	defer func() {
		c.provingParameters--
		c.constraintProofs, c.constraintProofStack = proofs, stack
	}()
	if parameter, ok := subject.(TypeParameterType); ok {
		return c.parameterImplements(parameter, iface, args)
	}
	ok, _ := c.typeProvesBound(subject, iface, args)
	return ok
}

// typeOverScopedParameters reports a type whose type parameters all belong to
// the declarations being checked.
func (c *Checker) typeOverScopedParameters(typ Type) bool {
	scoped := true
	eachTypeParameter(typ, func(name string) { scoped = scoped && c.typeParamInScope(name) })
	return scoped
}

// obligationUndetermined reports an obligation that mentions a parameter of
// the callee the call does not bind.
func obligationUndetermined(ob ConstraintObligation, params []GenericParamSpec, bound map[string]Type) bool {
	undetermined := false
	visit := func(name string) {
		if bound[name] != nil {
			return
		}
		for _, param := range params {
			undetermined = undetermined || param.Name == name
		}
	}
	if ob.Subject == nil {
		visit(ob.TypeParam)
	}
	eachTypeParameter(ob.Subject, visit)
	eachTypeParameter(ob.Constraint, visit)
	return undetermined
}

func eachTypeParameter(typ Type, visit func(string)) {
	all := func(types []Type) {
		for _, member := range types {
			eachTypeParameter(member, visit)
		}
	}
	switch t := typ.(type) {
	case TypeParameterType:
		visit(t.ParameterName)
	case ArrayType:
		eachTypeParameter(t.Element, visit)
	case MapType:
		all([]Type{t.Key, t.Value})
	case RangeType:
		eachTypeParameter(t.Element, visit)
	case IteratorType:
		eachTypeParameter(t.Element, visit)
	case FutureType:
		eachTypeParameter(t.Result, visit)
	case NullableType:
		eachTypeParameter(t.Inner, visit)
	case UnionLiteralType:
		all(t.Members)
	case UnionType:
		all(t.Variants)
	case AppliedType:
		eachTypeParameter(t.Base, visit)
		all(t.Arguments)
	case StructInstanceType:
		all(t.TypeArgs)
	case FunctionType:
		all(t.Params)
		eachTypeParameter(t.Return, visit)
	}
}
