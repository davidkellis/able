package graal

// An inferred/result-context binding is not a declaration-fixed argument type.
// Keep those cases in ordinary invariant unification, in either argument order.
func fixedGenericBindings(fn *fnSig, bound map[string]valType, explicitCount int) map[string]valType {
	fixed := copyEnv(fn.subst)
	parameters := map[string]bool{}
	for _, name := range fn.typeParams {
		parameters[name] = true
		delete(fixed, name)
	}
	for name, typ := range bound {
		if !parameters[name] {
			fixed[name] = typ
		}
	}
	for index, name := range sourceTypeParameters(fn) {
		if index < explicitCount {
			if typ, ok := bound[name]; ok {
				fixed[name] = typ
			}
		}
	}
	return fixed
}

// Preserve the unresolved void-union policy. A cycle or open carrier also
// supplies no positive proof that contextual conversion is appropriate.
func fixedArgumentContextAllowed(typ valType) bool {
	active := map[string]bool{}
	var allowed func(valType) bool
	allowed = func(value valType) bool {
		switch value.kind {
		case kindVoid, kindUnit, kindFieldValue:
			return false
		case kindOption, kindResult:
			return value.elem != nil && allowed(*value.elem)
		case kindUnion:
			layout := unionValueLayout(value)
			if layout == nil || active[value.class] {
				return false
			}
			active[value.class] = true
			defer delete(active, value.class)
			for _, member := range layout.variants {
				if !allowed(member) {
					return false
				}
			}
		}
		return true
	}
	return allowed(typ)
}
