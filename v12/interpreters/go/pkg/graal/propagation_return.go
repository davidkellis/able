package graal

// A propagated failure is returned intact. In particular, a void alternative
// cannot admit nil or Error by discarding it. Ordinary union coercion remains
// a separate question; this predicate is only for propagation return contracts.
func (g *gen) propagationFailureFits(failed, want valType, active map[string]bool) bool {
	if want.kind == kindVoid || want.kind == kindUnit {
		return false
	}
	key := typeKey(want)
	if active[key] {
		return false
	}
	active[key] = true
	defer delete(active, key)
	switch want.kind {
	case kindResult:
		return implementsErrorType(failed, g.structs) || want.elem != nil && g.propagationFailureFits(failed, *want.elem, active)
	case kindOption:
		return failed.kind == kindNil || want.elem != nil && g.propagationFailureFits(failed, *want.elem, active)
	case kindUnion:
		if layout := unionValueLayout(want); layout != nil {
			for _, member := range layout.variants {
				if g.propagationFailureFits(failed, member, active) {
					return true
				}
			}
		}
		return false
	default:
		return g.assignable(failed, want)
	}
}

// Synthetic module initializers are not annotated source functions. Top-level
// propagation retains its existing runtime behavior pending a separate rule.
func (g *gen) hasExplicitSourceReturnContract() bool {
	if g.fn == nil || g.fn.fn == nil || g.fn.fn.ReturnType == nil {
		return false
	}
	if g.fn.home != nil && g.fn.home.types.globals != nil && g.fn.fn == g.fn.home.types.globals.init {
		return false
	}
	return true
}
