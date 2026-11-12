package graal

// Preserve an existing nominal identity when every reachable edge has that
// type; otherwise join exactly the reachable alternatives.
func (g *gen) joinFlowTypes(types []valType) (valType, error) {
	var reachable []valType
	for _, typ := range types {
		if typ.kind != kindNever {
			reachable = append(reachable, typ)
		}
	}
	if len(reachable) == 0 {
		return valType{kind: kindNever}, nil
	}
	for _, typ := range reachable {
		if typ.kind == kindFieldValue && typ.openValue {
			// An open producer can already yield any of the other alternatives.
			// Keep their actual semantic payloads in that carrier, without guessing
			// a closed union or discarding values through a void alternative.
			return dynamicValueType(), nil
		}
	}
	same := true
	for _, typ := range reachable[1:] {
		same = same && typ.same(reachable[0])
	}
	if same {
		joined := reachable[0]
		for _, value := range reachable[1:] {
			joined = commonTypeEvidence(joined, value)
		}
		return joined, nil
	}
	for _, candidate := range reachable {
		// A void context can discard any value; inference must retain it.
		if candidate.kind == kindVoid || candidate.kind == kindUnit {
			continue
		}
		fits := true
		for _, typ := range reachable {
			fits = fits && g.assignable(typ, candidate)
			// A control-flow join is not an assignment conversion (§8.1.1 E1).
			// Distinct numeric alternatives retain their observable widths.
			if typ.numeric() && candidate.numeric() && !typ.same(candidate) {
				fits = false
			}
		}
		if fits {
			return candidate, nil
		}
	}
	return g.unionOf(reachable)
}
