package typechecker

// nameBit is one of 64 bits for a method's name. An implementation without the
// bit has no such method, which a lookup finds out for nearly all of them.
func nameBit(name string) uint64 {
	hash := uint32(2166136261)
	for i := range len(name) {
		hash = (hash ^ uint32(name[i])) * 16777619
	}
	return 1 << (hash >> 26)
}

func implementationMethodNames(spec *ImplementationSpec) uint64 {
	if spec.Interface.InterfaceName == "" {
		return 0
	}
	var names uint64
	for name := range spec.Methods {
		names |= nameBit(name)
	}
	for name := range spec.Interface.DefaultMethods {
		names |= nameBit(name)
	}
	return names
}
