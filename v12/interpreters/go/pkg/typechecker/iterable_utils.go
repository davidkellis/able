package typechecker

func structName(t Type) (string, bool) {
	name, _, ok := structIdentity(t)
	return name, ok
}

// structIdentity is the name of a struct and the package that declares it,
// which is empty where only the name is known.
func structIdentity(t Type) (name, pkg string, ok bool) {
	switch s := t.(type) {
	case StructType:
		return s.StructName, s.Package, true
	case StructInstanceType:
		return s.StructName, s.Package, true
	case ArrayType:
		return "Array", "", true
	case AliasType:
		return structIdentity(s.Target)
	case AppliedType:
		if base, ok := s.Base.(StructType); ok {
			return base.StructName, base.Package, true
		}
		if base, ok := s.Base.(AliasType); ok {
			return structIdentity(base.Target)
		}
	}
	return "", "", false
}

func unionName(t Type) (string, bool) {
	switch u := t.(type) {
	case UnionType:
		return u.UnionName, u.UnionName != ""
	case AppliedType:
		return unionName(u.Base)
	}
	return "", false
}

func arrayElementType(t Type) (Type, bool) {
	switch arr := t.(type) {
	case ArrayType:
		return arr.Element, true
	case StructType:
		if arr.StructName == "Array" {
			return argumentOrUnknown(arr.Positional, 0), true
		}
	case StructInstanceType:
		if arr.StructName == "Array" {
			args := arr.TypeArgs
			if len(args) == 0 {
				args = arr.Positional
			}
			return argumentOrUnknown(args, 0), true
		}
	case AppliedType:
		if name, ok := structName(arr.Base); ok && name == "Array" {
			return argumentOrUnknown(arr.Arguments, 0), true
		}
	}
	return nil, false
}

// IsNativeIndexCarrier reports whether a checked value uses the language
// kernel's native static-Array carrier. Non-primitive nominal containers are
// intentionally excluded.
func IsNativeIndexCarrier(t Type) bool {
	_, ok := arrayElementType(t)
	return ok
}

func iterableElementType(t Type) (Type, bool) {
	if t == nil {
		return UnknownType{}, true
	}
	if _, ok := t.(UnknownType); ok {
		return UnknownType{}, true
	}
	if prim, ok := t.(PrimitiveType); ok && prim.Kind == PrimitiveString {
		return IntegerType{Suffix: "u8"}, true
	}
	if elem, ok := arrayElementType(t); ok {
		if elem == nil || isUnknownType(elem) {
			return UnknownType{}, true
		}
		return elem, true
	}
	if rng, ok := t.(RangeType); ok {
		if rng.Element == nil || isUnknownType(rng.Element) {
			return UnknownType{}, true
		}
		return rng.Element, true
	}
	if iter, ok := t.(IteratorType); ok {
		if iter.Element == nil || isUnknownType(iter.Element) {
			return UnknownType{}, true
		}
		return iter.Element, true
	}
	if name, ok := structName(t); ok {
		switch name {
		case "Array", "Iterator":
			elem := typeArgumentOrUnknown(t, 0)
			if elem == nil || isUnknownType(elem) {
				return UnknownType{}, true
			}
			return elem, true
		case "Range":
			return UnknownType{}, true
		}
	}
	if element, ok := interfaceIterableElement(t, map[string]bool{}); ok {
		return element, true
	}
	return UnknownType{}, false
}

// Follow ordinary nominal interface bases, retaining each application rather
// than assuming the iterator element is the derived interface's first argument.
func interfaceIterableElement(t Type, active map[string]bool) (Type, bool) {
	return interfaceIterationElement(t, "", active)
}

func interfaceIterationElement(t Type, protocol string, active map[string]bool) (Type, bool) {
	iface, args, ok := resolveInterfaceDecl(t, nil)
	if !ok || active[iface.InterfaceName] {
		return nil, false
	}
	if (iface.InterfaceName == "Iterator" || iface.InterfaceName == "Iterable") &&
		(protocol == "" || iface.InterfaceName == protocol) {
		return argumentOrUnknown(args, 0), true
	}
	active[iface.InterfaceName] = true
	defer delete(active, iface.InterfaceName)
	bound := make(map[string]Type)
	for i, parameter := range iface.TypeParams {
		bound[parameter.Name] = argumentOrUnknown(args, i)
	}
	for _, base := range iface.Bases {
		if element, ok := interfaceIterationElement(substituteType(base, bound), protocol, active); ok {
			return element, true
		}
	}
	return nil, false
}

func typeArgumentOrUnknown(t Type, idx int) Type {
	switch v := t.(type) {
	case StructType:
		return argumentOrUnknown(v.Positional, idx)
	case StructInstanceType:
		args := v.TypeArgs
		if len(args) == 0 {
			args = v.Positional
		}
		return argumentOrUnknown(args, idx)
	case AppliedType:
		return argumentOrUnknown(v.Arguments, idx)
	default:
		return UnknownType{}
	}
}
