package graal

import "slices"

// carrierMethodHidden reports a method of an array, future or iterator that
// no candidate stands for: the kernel's declarations are compiled only where a
// program imports them, and otherwise the method is an operation of the
// carrier, looked up after this pool. Candidates that the receiver only
// converts to (a method or function of a union it belongs to) are less
// specific than it (spec 9.4) and leave the call to that operation.
func (g *gen) carrierMethodHidden(value valType, name string, candidates []*callableCandidate) bool {
	var names []string
	switch value.kind {
	case kindArray:
		if slices.Contains(semanticArrayMethodNames, name) {
			break
		}
		names = []string{"capacity", "push_all", "set", "slice"}
	case kindFuture:
		names = []string{"value", "status", "cancel"}
	case kindIter:
		names = []string{"next", "close"}
	default:
		return false
	}
	if names != nil && !slices.Contains(names, name) {
		return false
	}
	return !slices.ContainsFunc(candidates, func(c *callableCandidate) bool {
		return len(c.params) == 0 || g.assignable(c.params[0], value)
	})
}
