package graal

import "able/interpreter-go/pkg/ast"

// How well a lambda's result fits the one an overload asks for (spec 7.7).
const (
	lambdaDiscards = iota + 1 // to void
	lambdaConverts            // into a union member or an interface
	lambdaExact
)

// closerLambdaFits drops the candidates that another one beats only by fitting
// the call's lambdas more closely: with `i64 -> i64` and `i64 -> !i64`, the
// lambda `{ n => n + 1 }` selects the first.
func (g *gen) closerLambdaFits(candidates []*callableCandidate) []*callableCandidate {
	fits := make([][]int, len(candidates))
	found := false
	for i, candidate := range candidates {
		offset := len(candidate.params) - len(candidate.arguments)
		if offset < 0 {
			return candidates
		}
		fits[i] = make([]int, len(candidate.params))
		for j, arg := range candidate.arguments {
			if lambda, ok := arg.(*ast.LambdaExpression); ok && candidate.params[offset+j].kind == kindFunc {
				fits[i][offset+j] = g.lambdaFit(lambda, candidate.params[offset+j])
				found = true
			} else if candidate.params[offset+j].kind == kindFunc {
				if typ, err := g.inferType(arg); err == nil && typ.kind == kindFunc {
					fits[i][offset+j] = functionValueFit(typ, candidate.params[offset+j], g.structs)
					found = true
				}
			}
		}
	}
	if !found {
		return candidates
	}
	closer := func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if len(a.params) != len(b.params) || len(a.patterns) != len(a.params) || len(b.patterns) != len(b.params) || a.generic != b.generic {
			return false
		}
		strict := false
		for k := range a.params {
			if fits[i][k] != 0 && fits[j][k] != 0 {
				if fits[i][k] < fits[j][k] {
					return false
				}
				strict = strict || fits[i][k] > fits[j][k]
			} else if !callableShapeContains(a.patterns[k], b.patterns[k], g.structs) {
				return false
			}
		}
		return strict
	}
	var kept []*callableCandidate
	for i, candidate := range candidates {
		beaten := false
		for j := range candidates {
			beaten = beaten || i != j && closer(j, i)
		}
		if !beaten {
			kept = append(kept, candidate)
		}
	}
	return kept
}

// functionValueFit is lambdaFit for a function value, whose type is known.
func functionValueFit(got, want valType, structs map[string]*structLayout) int {
	if got.same(want) || equivalentFunctionCarrier(got, want, structs) {
		return lambdaExact
	}
	from, to := functionShape(got).ret, functionShape(want).ret
	if (to.kind == kindVoid || to.kind == kindUnit) && from.kind != kindVoid && from.kind != kindUnit {
		return lambdaDiscards
	}
	return lambdaConverts
}

func (g *gen) lambdaFit(lambda *ast.LambdaExpression, want valType) int {
	copy := *lambda
	copy.Params = make([]*ast.FunctionParameter, len(lambda.Params))
	for i, param := range lambda.Params {
		if param != nil {
			p := *param
			copy.Params[i] = &p
		}
	}
	if g.noteExpectedLambda(&copy, want) != nil {
		return lambdaConverts
	}
	ret := valueType(functionShape(want).ret)
	actual, err := g.lambdaBodyResult(&copy, want)
	discards := ret.kind == kindVoid || ret.kind == kindUnit
	switch {
	case err != nil:
		return lambdaConverts
	case discards && (actual.kind == kindVoid || actual.kind == kindUnit), !discards && valueType(actual).same(ret):
		return lambdaExact
	case discards:
		return lambdaDiscards
	}
	return lambdaConverts
}
