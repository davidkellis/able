package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) emitInterfaceOrdering(expr *ast.BinaryExpression, value valType) (bool, error) {
	if expr.Operator != "<" && expr.Operator != ">" && expr.Operator != "<=" && expr.Operator != ">=" {
		return false, nil
	}
	totalSelected := hasSelectedNamedProtocol(value, "Ord")
	partialSelected := !totalSelected && hasSelectedNamedProtocol(value, "PartialOrd")
	if (value.numeric() || value.kind == kindString) && !totalSelected && !partialSelected {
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
	if err != nil || candidate == nil {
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
	g.a.getfield(candidate.ret.class, "tag", "I")
	tag, comparison := less, "=="
	switch expr.Operator {
	case ">":
		tag = greater
	case "<=":
		tag, comparison = greater, "!="
	case ">=":
		comparison = "!="
	}
	g.a.iconst(tag)
	return true, g.emitBoolCompare(comparison)
}

// Ordering is a syntax protocol. Its payload still uses the ordinary nominal
// union layout; variant tags are resolved rather than assumed to be sorted.
func (g *gen) orderingTags(value valType, at ast.Node) (int, int, error) {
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
