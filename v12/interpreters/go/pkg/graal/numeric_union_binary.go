package graal

import "able/interpreter-go/pkg/ast"

// A uniform operator promotion can project numeric alternatives into the same
// native carrier. Other unions retain their ordinary dispatch/error path.
func (g *gen) numericUnionBinaryType(left, right valType, op string) (valType, bool) {
	if !arithmetic(op) || op == "/%" || op == ".<<" || op == ".>>" {
		return valType{}, false
	}
	if left.kind != kindUnion && right.kind != kindUnion {
		return valType{}, false
	}
	var result valType
	for _, a := range numericUnionVariants(left) {
		for _, b := range numericUnionVariants(right) {
			if !a.numeric() || !b.numeric() || a.character || b.character {
				return valType{}, false
			}
			typ := numericPromotion(a, b, op)
			if result.kind != kindVoid && !result.same(typ) || typ.integer() && typ.bits() > 128 {
				return valType{}, false
			}
			result = typ
		}
	}
	return result, result.numeric() && g.assignable(left, result) && g.assignable(right, result)
}

func numericUnionVariants(typ valType) []valType {
	if typ.kind == kindUnion {
		if layout := unionValueLayout(typ); layout != nil && layout.source == "" {
			return layout.variants
		}
		return nil // Nominal unions retain their declared protocol behavior.
	}
	return []valType{typ}
}

func (g *gen) emitNumericUnionBinary(expr *ast.BinaryExpression, typ valType) (valType, error) {
	plan := g.numericUnions[expr]
	if plan == nil || !plan.uniform || !plan.result.same(typ) {
		return valType{}, g.fail(expr, "numeric union operator was not planned")
	}
	previous := g.overlay
	defer func() { g.overlay = previous }()
	var operands []ast.Expression
	for i, operand := range []ast.Expression{expr.Left, expr.Right} {
		got, err := g.emitExpected(operand, typ)
		if err != nil {
			return valType{}, err
		}
		if err := g.coerce(got, typ, operand); err != nil {
			return valType{}, err
		}
		bound := plan.originals[i]
		g.store(bound.slot, bound.typ)
		name := g.fresh("numeric_union")
		g.overlay = g.withOverlay(name, bound)
		operands = append(operands, ast.NewIdentifier(name))
	}
	operation := ast.NewBinaryExpression(expr.Operator, operands[0], operands[1])
	ast.SetSpan(operation, expr.Span())
	return g.emitBinary(operation)
}
