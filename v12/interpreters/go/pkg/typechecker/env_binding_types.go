package typechecker

// Flow facts may narrow a binding without replacing its assignment contract.
// An unannotated shadow stops lookup at the actual binding owner.
func (e *Environment) declaredBindingType(name string) (Type, bool) {
	for owner := e; owner != nil; owner = owner.parent {
		if _, exists := owner.symbols[name]; exists {
			typ, found := owner.declaredTypes[name]
			return typ, found
		}
	}
	return nil, false
}

func (e *Environment) declareBindingType(name string, typ Type) {
	if typ == nil || isUnknownType(typ) {
		return
	}
	for owner := e; owner != nil; owner = owner.parent {
		if _, exists := owner.symbols[name]; !exists {
			continue
		}
		if owner.declaredTypes == nil {
			owner.declaredTypes = make(map[string]Type)
		}
		if _, declared := owner.declaredTypes[name]; !declared {
			owner.declaredTypes[name] = typ
		}
		return
	}
}
