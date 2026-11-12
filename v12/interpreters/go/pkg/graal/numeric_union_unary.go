package graal

import "able/interpreter-go/pkg/ast"

type numericUnaryUnionPlan struct {
	typ      valType
	original binding
	variants []binding
	out      binding
}

func numericUnaryUnion(typ valType, operator ast.UnaryOperator) bool {
	if typ.kind != kindUnion || operator != ast.UnaryOperatorNegate && operator != ast.UnaryOperatorBitNot {
		return false
	}
	variants := numericUnionVariants(typ)
	if len(variants) == 0 {
		return false
	}
	for _, variant := range variants {
		if !variant.numeric() || variant.character || operator == ast.UnaryOperatorBitNot && !variant.integer() {
			return false
		}
	}
	return true
}

func (g *gen) scanNumericUnaryUnion(expr *ast.UnaryExpression) error {
	if expr.Operator != ast.UnaryOperatorNegate && expr.Operator != ast.UnaryOperatorBitNot || g.ownsPlaceholder(expr) {
		return nil
	}
	typ, err := g.inferType(expr.Operand)
	if err != nil || !numericUnaryUnion(typ, expr.Operator) {
		return err
	}
	if plan := g.numericUnaryUnions[expr]; plan != nil && plan.typ.same(typ) {
		return nil
	}
	plan := &numericUnaryUnionPlan{typ: typ, original: g.allocSlot(typ), out: g.allocSlot(typ)}
	for _, variant := range numericUnionVariants(typ) {
		plan.variants = append(plan.variants, g.allocSlot(variant))
	}
	if g.numericUnaryUnions == nil {
		g.numericUnaryUnions = map[*ast.UnaryExpression]*numericUnaryUnionPlan{}
	}
	g.numericUnaryUnions[expr] = plan
	return nil
}

func (g *gen) emitNumericUnaryUnion(expr *ast.UnaryExpression, typ valType) (valType, error) {
	plan := g.numericUnaryUnions[expr]
	if plan == nil || !plan.typ.same(typ) {
		return valType{}, g.fail(expr, "numeric union unary operator was not planned")
	}
	got, err := g.emitExpected(expr.Operand, typ)
	if err != nil {
		return valType{}, err
	}
	if err := g.coerce(got, typ, expr.Operand); err != nil {
		return valType{}, err
	}
	g.store(plan.original.slot, typ)
	previous := g.overlay
	defer func() { g.overlay = previous }()
	prefix := append([]vinfo(nil), g.a.stack...)
	labels := make([]string, len(plan.variants))
	for i := range labels {
		labels[i] = g.fresh("numeric_unary_case")
	}
	bad, done := g.fresh("numeric_unary_invalid"), g.fresh("numeric_unary_done")
	g.load(plan.original.slot, typ)
	g.a.getfield(typ.class, "tag", "I")
	g.a.tableSwitch(labels, bad)
	for tag, bound := range plan.variants {
		g.a.setStack(prefix)
		g.a.label(labels[tag])
		g.load(plan.original.slot, typ)
		g.loadUnionPayload(typ, tag)
		g.store(bound.slot, bound.typ)
		name := g.fresh("numeric_unary_operand")
		g.overlay = g.withOverlay(name, bound)
		operation := ast.NewUnaryExpression(expr.Operator, ast.NewIdentifier(name))
		ast.SetSpan(operation, expr.Span())
		value, err := g.emitExpr(operation)
		if err != nil {
			return valType{}, err
		}
		if err := g.coerce(value, typ, expr); err != nil {
			return valType{}, err
		}
		g.store(plan.out.slot, typ)
		g.a.gotoLabel(done)
	}
	g.a.setStack(prefix)
	g.a.label(bad)
	emitStateThrow(g.a, "invalid numeric union tag")
	g.a.setStack(prefix)
	g.a.label(done)
	g.load(plan.out.slot, typ)
	return typ, nil
}
