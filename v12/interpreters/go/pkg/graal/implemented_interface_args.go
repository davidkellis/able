package graal

// implementedInterfaceArguments binds a generic interface pattern against a
// concrete argument through the argument's implementation: `items: Iterable
// T` given an `Array i32` binds T to i32 (`List.from([1, 2])`). Arrays,
// iterators and ranges are iterable over their elements; other types use the
// interface their implementation layout records. It returns nil when the
// argument does not implement the interface.
func implementedInterfaceArguments(name string, got valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) []valType {
	template := ifaces[name]
	if template == nil || len(template.typeParams) == 0 || got.kind == kindInterface {
		return nil
	}
	if name == "Iterable" && got.elem != nil && (got.kind == kindArray || got.kind == kindIter) {
		return []valType{*got.elem}
	}
	if name == "Iterable" && got.kind == kindRange {
		if got.elem != nil {
			return []valType{*got.elem}
		}
		return []valType{integerType(32, false)}
	}
	for _, layout := range implementationLayoutsFor(got, structs) {
		for _, bound := range layout.methodImpls {
			if args := interfaceArgsNamed(bound.iface, name); args != nil {
				return args
			}
		}
	}
	return nil
}

func interfaceArgsNamed(iface *ifaceLayout, name string) []valType {
	if iface == nil {
		return nil
	}
	owner := iface
	if owner.template != nil {
		owner = owner.template
	}
	if owner.name == name && len(iface.args) > 0 {
		return iface.args
	}
	for _, base := range iface.bases {
		if args := interfaceArgsNamed(base, name); args != nil {
			return args
		}
	}
	return nil
}
