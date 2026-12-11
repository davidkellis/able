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
	// A value that carries its implementation (Self inside a default method of
	// an impl specialized for captured evidence) reads that impl's arguments,
	// which keep the evidence; the carrier's first impl may be another variant.
	for _, dictionary := range got.dictionaries {
		if args := interfaceArgsNamed(dictionary, name); args != nil {
			return args
		}
	}
	for _, layout := range implementationLayoutsFor(got, structs) {
		for _, bound := range layout.methodImpls {
			if args := interfaceArgsNamed(bound.iface, name); args != nil {
				return args
			}
		}
	}
	return bridgedInterfaceArguments(name, got, structs)
}

// bridgedInterfaceArguments reads name's arguments through an
// interface-target implementation (`impl Iterable T for Iterator T`): a value
// implementing `Iterator i32` is an `Iterable i32`. ok only when every bridge
// agrees.
func bridgedInterfaceArguments(name string, got valType, structs map[string]*structLayout) []valType {
	var found []valType
	for _, template := range interfaceImplTemplates {
		if template.target == nil || template.iface == nil || template.definition == nil {
			continue
		}
		family := template.iface
		if family.template != nil {
			family = family.template
		}
		if family.name != name || len(template.definition.InterfaceArgs) == 0 {
			continue
		}
		for _, layout := range implementationLayoutsFor(got, structs) {
			for _, impl := range layout.methodImpls {
				owner := impl.iface
				if owner.origin != nil {
					owner = owner.origin
				}
				if owner.template != nil {
					owner = owner.template
				}
				if owner != template.target {
					continue
				}
				bridge := valType{kind: kindInterface, class: impl.iface.className, arguments: append([]valType(nil), impl.iface.args...)}
				params := map[string]bool{}
				for _, parameter := range implParameterNames(template.definition) {
					params[parameter] = true
				}
				bound := map[string]valType{}
				if bindTypeExpr(template.definition.TargetType, bridge, bound, params, template.structs, template.ifaces, nil) != nil {
					continue
				}
				var args []valType
				for _, expr := range template.definition.InterfaceArgs {
					arg, err := resolveTypeEnv(expr, template.structs, template.ifaces, bound)
					if err != nil {
						args = nil
						break
					}
					args = append(args, arg)
				}
				if args == nil {
					continue
				}
				if found != nil && !sameTypeList(found, args) {
					return nil
				}
				found = args
			}
		}
	}
	return found
}

func sameTypeList(a, b []valType) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !a[i].same(b[i]) {
			return false
		}
	}
	return true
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
	// Dependent bases (`interface Cursor for Self : Iterator Self`) live on
	// the concrete implementation dictionary rather than the erased graph.
	for _, base := range append(append([]*ifaceLayout(nil), iface.bases...), iface.concreteBaseLayouts...) {
		if args := interfaceArgsNamed(base, name); args != nil {
			return args
		}
	}
	return nil
}
