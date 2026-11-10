package main

import "able/interpreter-go/pkg/ast"

// namedFunctionTieWinner applies the §9.4 step 3 tie-break. Among equally
// specific candidates, a single free function whose name is bound at the call
// site wins over inherent methods visible only through their method sets. It
// returns nil when the tie involves anything else (interface methods, two
// named functions) or when the named function is itself an inherent method
// imported by name, which already competes through its method set.
func (g *gen) namedFunctionTieWinner(candidates []*callableCandidate) *callableCandidate {
	var named *callableCandidate
	for i, candidate := range candidates {
		dominated := false
		for j, other := range candidates {
			if i != j && g.callableMoreSpecific(other, candidate) {
				dominated = true
				break
			}
		}
		if dominated || candidate.inherent {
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
	return named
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
