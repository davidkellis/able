package graal

// Follow semantic alternatives, rather than shorthand syntax or JVM carriers.
// A path guard permits recursive nominal unions without treating a cycle as nil.
func typeIncludesNil(typ valType) bool {
	return typeHasNil(typ, false)
}

func typeHasNil(typ valType, openIncludesNil bool) bool {
	active := map[string]bool{}
	var contains func(valType) bool
	contains = func(value valType) bool {
		switch value.kind {
		case kindNil, kindOption:
			return true
		case kindFieldValue:
			return openIncludesNil
		case kindResult:
			return value.elem != nil && contains(*value.elem)
		case kindUnion:
			layout := unionValueLayout(value)
			if layout == nil || active[value.class] {
				return false
			}
			active[value.class] = true
			defer delete(active, value.class)
			for _, member := range layout.variants {
				if contains(member) {
					return true
				}
			}
		}
		return false
	}
	return contains(typ)
}
