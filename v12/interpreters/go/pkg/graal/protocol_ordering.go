package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) emitInterfaceOrdering(expr *ast.BinaryExpression, value, other valType) (bool, error) {
	if expr.Operator != "<" && expr.Operator != ">" && expr.Operator != "<=" && expr.Operator != ">=" {
		return false, nil
	}
	totalSelected := hasSelectedNamedProtocol(value, "Ord")
	partialSelected := !totalSelected && hasSelectedNamedProtocol(value, "PartialOrd")
	builtin := primitiveOperand(value) && !totalSelected && !partialSelected
	if builtin && value.kind != kindBool && primitiveOperand(other) {
		return false, nil
	}
	args := []ast.Expression{expr.Right}
	var candidate *callableCandidate
	var err error
	if !partialSelected {
		candidate, err = g.protocolMethod(value, "Ord", "cmp", args, expr)
	}
	if err == nil && candidate == nil {
		candidate, err = g.protocolMethod(value, "PartialOrd", "partial_cmp", args, expr)
	}
	if err != nil || candidate == nil || builtin && !primitiveLeftCandidate(candidate, other) && !value.same(other) {
		return err != nil, err
	}
	less, greater, err := g.orderingTags(candidate.ret, expr)
	if err != nil {
		return true, err
	}
	if _, err := g.emitExpr(expr.Left); err != nil {
		return true, err
	}
	if _, err := g.emitProtocolMethod(candidate, value, expr); err != nil {
		return true, err
	}
	return true, g.emitOrderingTest(candidate.ret, expr.Operator, less, greater)
}

// emitOrderingTest turns the Ordering on the stack into the operator's result.
// `partial_cmp` gives nil for values that cannot be compared: then it is false.
func (g *gen) emitOrderingTest(result valType, op string, less, greater int) error {
	tag, comparison := less, "=="
	switch op {
	case ">":
		tag = greater
	case "<=":
		tag, comparison = greater, "!="
	case ">=":
		comparison = "!="
	}
	test := func(ordering valType) error {
		g.a.getfield(ordering.class, "tag", "I")
		g.a.iconst(tag)
		return g.emitBoolCompare(comparison)
	}
	if _, optional := orderingOf(result); !optional {
		return test(result)
	}
	prefix := append([]vinfo(nil), g.a.stack[:len(g.a.stack)-1]...)
	done := g.fresh("ordered")
	err := g.dispatchOutcome(result, func(ordering valType) error {
		if err := test(ordering); err != nil {
			return err
		}
		g.a.gotoLabel(done)
		return nil
	}, func(absent valType) error {
		g.discard(absent)
		g.a.iconst(0)
		g.a.gotoLabel(done)
		return nil
	})
	g.a.setStack(append(prefix, vinfo{kind: vtInt}))
	g.a.label(done)
	return err
}

func orderingOf(value valType) (valType, bool) {
	if value.kind == kindOption && value.elem != nil {
		return *value.elem, true
	}
	return value, false
}

// Ordering is a syntax protocol. Its payload still uses the ordinary nominal
// union layout; variant tags are resolved rather than assumed to be sorted.
func (g *gen) orderingTags(value valType, at ast.Node) (int, int, error) {
	value, _ = orderingOf(value)
	layout := unionValueLayout(value)
	if value.kind != kindUnion || layout == nil || len(layout.variants) != 3 {
		return 0, 0, g.fail(at, "comparison implementation must return Ordering")
	}
	tags := map[string]int{}
	for tag, variant := range layout.variants {
		part := g.layoutByClass(variant.class)
		if variant.kind != kindStruct || part == nil || len(part.fields) != 0 {
			return 0, 0, g.fail(at, "Ordering requires its nominal Less, Equal and Greater variants")
		}
		tags[part.name] = tag
	}
	less, hasLess := tags["Less"]
	_, hasEqual := tags["Equal"]
	greater, hasGreater := tags["Greater"]
	if !hasLess || !hasEqual || !hasGreater {
		return 0, 0, g.fail(at, "Ordering requires Less, Equal and Greater")
	}
	return less, greater, nil
}
