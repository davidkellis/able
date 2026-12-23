package typechecker

const maxParameterProofDepth = 8

// lookupParameterBlanketMethod finds a method that a blanket implementation
// (`impl<T: A> Show for T`) gives a value typed by a type parameter. The
// parameter's own bounds must prove the implementation's (§10.2.5).
func (c *Checker) lookupParameterBlanketMethod(parameter TypeParameterType, name string) (FunctionType, bool, string) {
	c.provingParameters++
	defer func() { c.provingParameters-- }()
	method, _, ok, detail := c.lookupMethodInImplementations(parameter, name, true)
	return method, ok, detail
}

// parameterImplements reports whether the bounds in scope prove that every
// type the parameter stands for implements iface.
func (c *Checker) parameterImplements(parameter TypeParameterType, iface InterfaceType, args []Type) bool {
	if c.provingParameters > maxParameterProofDepth {
		return false
	}
	c.provingParameters++
	defer func() { c.provingParameters-- }()
	for _, bound := range c.typeParamConstraints(parameter.ParameterName) {
		res := c.resolveConstraintInterfaceType(bound)
		if res.err != "" {
			continue
		}
		if res.iface.InterfaceName == iface.InterfaceName && interfaceArgsEquivalent(res.args, args) ||
			baseInterfacesInclude(res.iface, res.args, parameter, iface, args, 0) {
			return true
		}
	}
	if iface.Composite {
		subst := interfaceBaseSubstitution(iface, args, parameter)
		for _, base := range iface.Bases {
			constituent, baseArgs, ok := resolveInterfaceDecl(base, nil)
			if !ok || !c.parameterImplements(parameter, constituent, substituteTypes(baseArgs, subst)) {
				return false
			}
		}
		return len(iface.Bases) != 0
	}
	ok, _ := c.implementationProvidesInterface(parameter, iface, args)
	return ok
}
