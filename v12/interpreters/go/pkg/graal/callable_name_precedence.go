package graal

import "slices"

// namedFunctionTieWinner applies the §9.4 step 3 tie-break. Among equally
// specific candidates, a single function whose name is bound at the call site
// wins over inherent methods visible only through their method sets: a free
// function or, when the name binds none, an inherent method. The result is nil
// when the tie involves anything else (interface methods, two named functions)
// or when the signatures are merely incomparable rather than equal.
func (g *gen) namedFunctionTieWinner(candidates []*callableCandidate, name string) *callableCandidate {
	var free, bound, tied []*callableCandidate
	for i, candidate := range candidates {
		dominated := false
		for j, other := range candidates {
			if i != j && g.callableMoreSpecific(other, candidate) {
				dominated = true
				break
			}
		}
		if dominated {
			continue
		}
		tied = append(tied, candidate)
		switch {
		case candidate.inherent:
			if methodNameBound(name, candidate.declaration) {
				bound = append(bound, candidate)
			}
		case candidate.closure != nil:
			free = append(free, candidate) // a local function or lambda
		case candidate.bound != nil || candidate.field != nil || candidate.sig == nil:
			return nil
		default:
			free = append(free, candidate)
		}
	}
	named := free
	if len(named) == 0 {
		named = bound
	}
	if len(named) != 1 {
		return nil
	}
	for _, other := range tied {
		if other != named[0] && !g.callableEquallySpecific(named[0], other) {
			return nil
		}
	}
	return named[0]
}

// callableEquallySpecific reports an exact tie: each signature is at least as
// specific as the other at every position.
func (g *gen) callableEquallySpecific(a, b *callableCandidate) bool {
	if a.generic != b.generic || len(a.patterns) != len(b.patterns) {
		return false
	}
	for i := range a.patterns {
		if !callableShapeContains(a.patterns[i], b.patterns[i], g.structs) || !callableShapeContains(b.patterns[i], a.patterns[i], g.structs) {
			return false
		}
	}
	return true
}

// methodNameBound reports a method that the call site can also call directly
// by name.
func methodNameBound(name string, method *methodTarget) bool {
	return activeGlobals != nil && slices.Contains(activeGlobals.methodNames[name], method)
}
