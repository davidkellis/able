package graal

// A void annotation permits discarding a value. An inferred mutable binding
// must retain it instead, including when void is inside an optional/result.
func (g *gen) inferredUnitDiscard(got, want valType) bool {
	before := sharedStorageAlternatives([]valType{want})
	hasUnit := false
	for _, candidate := range before {
		hasUnit = hasUnit || candidate.kind == kindUnit
	}
	if !hasUnit {
		return false
	}
	for _, value := range sharedStorageAlternatives([]valType{got}) {
		retained := false
		for _, candidate := range before {
			if candidate.same(value) || candidate.kind != kindUnit && g.assignable(value, candidate) {
				retained = true
				break
			}
		}
		if !retained {
			return true
		}
	}
	return false
}
