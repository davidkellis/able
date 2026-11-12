package graal

import "able/interpreter-go/pkg/ast"

// The task memoizes one canonical payload. Every handle view decodes that same
// value; conversion never creates a new task or copies a mutable payload.
func futurePayloadABI(payload valType) valType {
	return callableABIValue(valueType(payload))
}

func (g *gen) decodeFuturePayload(payload valType, at ast.Node) error {
	storage := futurePayloadABI(payload)
	g.unbox(storage)
	return g.convertBoundaryValue(storage, valueType(payload), at)
}

func equivalentFutureCarrier(left, right valType, structs map[string]*structLayout) bool {
	if left.kind != kindFuture || right.kind != kindFuture || left.class != right.class || left.elem == nil || right.elem == nil {
		return false
	}
	a, b := callableABIValue(left), callableABIValue(right)
	return sameCallableRepresentation(*a.elem, *b.elem) && equivalentCallableMember(*left.elem, *right.elem, structs) &&
		!conflictingTypeEvidence(a, b) && !narrowsOpaqueTypeEvidence(a, b) && !narrowsOpaqueTypeEvidence(b, a) &&
		argumentDictionariesMatch(left, right, structs) && argumentDictionariesMatch(right, left, structs)
}
