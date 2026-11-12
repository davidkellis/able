package graal

import "able/interpreter-go/pkg/ast"

// namedFunctionTieWinner applies the §9.4 step 3 tie-break. Among equally
// specific candidates, a single free function whose name is bound at the call
// site wins over inherent methods visible only through their method sets. It
// returns nil when the tie involves anything else (interface methods, two
// named functions), when the named function is itself an inherent method
// imported by name, which already competes through its method set, or when
// the remaining signatures are merely incomparable rather than equal.
func (g *gen) namedFunctionTieWinner(candidates []*callableCandidate) *callableCandidate {
	var named *callableCandidate
	var rest []*callableCandidate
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
		if candidate.inherent {
			rest = append(rest, candidate)
			continue
		}
		if candidate.bound != nil || candidate.field != nil || candidate.sig == nil || isInherentMethodDefinition(candidate.sig.fn) {
			return nil
		}
		if named != nil {
			return nil
		}
		named = candidate
	}
	if named == nil {
		return nil
	}
	for _, other := range rest {
		if !g.callableEquallySpecific(named, other) {
			return nil
		}
	}
	return named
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

func isInherentMethodDefinition(fn *ast.FunctionDefinition) bool {
	if fn == nil {
		return false
	}
	for _, target := range methodTargets {
		if target.fn == fn {
			return true
		}
	}
	return false
}
