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

// Synthetic module initializers are not annotated source functions; `!` in
// one is package-level propagation. An omitted main return type means void
// (§15.2), but `!` there is left to the checker: unchecked compiles keep
// raising an Error and failing on nil at run time.
func (g *gen) hasExplicitSourceReturnContract() bool {
	if g.fn == nil || g.fn.fn == nil || g.fn.fn.ReturnType == nil {
		return false
	}
	return !g.inModuleInitializer()
}

func (g *gen) inModuleInitializer() bool {
	return g.fn != nil && g.fn.fn != nil && g.fn.home != nil && g.fn.home.types.globals != nil &&
		g.fn.fn == g.fn.home.types.globals.init
}
