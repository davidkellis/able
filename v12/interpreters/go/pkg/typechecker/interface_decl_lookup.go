package typechecker

// declaredInterfaceWithMember finds the complete declaration of the named
// interface, holding `member`, through the visible implementations. An
// interface method that returns its own interface (`Iterator.map` returning
// `Iterator U`) records only a bare reference, and resolving that name in
// the caller's scope finds the caller's binding (the builtin `Iterator`
// when the caller imported none), which lacks the stdlib's methods. The
// implementations keep their interface's full declaration.
func (c *Checker) declaredInterfaceWithMember(name string, member string) (InterfaceType, bool) {
	if c == nil || name == "" {
		return InterfaceType{}, false
	}
	for _, spec := range c.implementations {
		if spec.Interface.InterfaceName != name || spec.Interface.Methods == nil {
			continue
		}
		if _, ok := spec.Interface.Methods[member]; ok {
			return spec.Interface, true
		}
	}
	return InterfaceType{}, false
}
