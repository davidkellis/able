package graal

func (g *gen) semanticComparisons(typ valType) ([]semanticOperator, error) {
	var operators []semanticOperator
	for _, group := range []struct {
		strong, method, weak, fallback string
		ops                            []string
	}{
		{"Eq", "eq", "PartialEq", "eq", []string{"==", "!="}},
		{"Ord", "cmp", "PartialOrd", "partial_cmp", []string{"<", "<=", ">", ">="}},
	} {
		method, err := g.semanticProtocolValue(typ, group.strong, group.method)
		total := err == nil && method != nil && group.strong == "Eq"
		if err == nil && method == nil {
			method, err = g.semanticProtocolValue(typ, group.weak, group.fallback)
		}
		if err != nil {
			return nil, err
		}
		if method == nil || len(method.params) != 2 {
			continue
		}
		if group.strong == "Eq" {
			if method.ret.kind != kindBool {
				continue
			}
		} else if _, _, err := g.orderingTags(method.ret, nil); err != nil {
			continue // Packing a value does not invoke an invalid comparison.
		}
		for _, op := range group.ops {
			operators = append(operators, semanticOperator{op: op, kind: semanticCompare, method: method, total: total})
		}
	}
	return operators, nil
}

// The ordinary native protocol result is still on the stack. Resolve Ordering
// through its declared union tags, just as the static comparison lowerer does.
func (g *gen) emitSemanticComparisonResult(result valType, op string) error {
	if op == "==" || op == "!=" {
		if op == "!=" {
			g.a.iconst(1)
			g.a.ixor()
		}
		return nil
	}
	less, greater, err := g.orderingTags(result, nil)
	if err != nil {
		return err
	}
	g.a.getfield(result.class, "tag", "I")
	tag, comparison := less, "=="
	switch op {
	case ">":
		tag = greater
	case "<=":
		tag, comparison = greater, "!="
	case ">=":
		comparison = "!="
	}
	g.a.iconst(tag)
	return g.emitBoolCompare(comparison)
}
