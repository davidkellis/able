package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) numericUnionDispatchType(expr *ast.BinaryExpression, left, right valType) (valType, bool, error) {
	if left.kind != kindUnion && right.kind != kindUnion || !arithmetic(expr.Operator) && !isComparison(expr.Operator) {
		return valType{}, false, nil
	}
	lefts, rights := numericUnionVariants(left), numericUnionVariants(right)
	if len(lefts) == 0 || len(rights) == 0 {
		return valType{}, false, nil
	}
	for _, variants := range [][]valType{lefts, rights} {
		for _, typ := range variants {
			if !typ.numeric() || typ.character {
				return valType{}, false, nil
			}
		}
	}
	var results []valType
	for _, a := range lefts {
		for _, b := range rights {
			if isComparison(expr.Operator) {
				results = append(results, boolType())
				continue
			}
			switch expr.Operator {
			case "//", "%", "/%", ".&", ".|", ".^", ".<<", ".>>":
				if !a.integer() || !b.integer() {
					return valType{}, true, g.fail(expr, "operator %s requires integer alternatives", expr.Operator)
				}
			case "^":
				if a.integer() && !b.integer() {
					return valType{}, true, g.fail(expr, "an integer base requires an integer exponent")
				}
			}
			typ := numericPromotion(a, b, expr.Operator)
			if typ.integer() && typ.bits() > 128 {
				return valType{}, true, g.fail(expr, "integer promotion exceeds 128 bits")
			}
			if expr.Operator == "/%" {
				var err error
				typ, err = g.typedDivModType(typ)
				if err != nil {
					return valType{}, true, err
				}
			}
			results = append(results, typ)
		}
	}
	result, err := g.unifyTypes(results, expr)
	return result, true, err
}

// Stage both original operands before selecting their concrete alternatives.
// Each leaf uses the ordinary checked primitive operator and rejoins as the
// exact result union. Nominal operands never enter this syntax-level path.
func (g *gen) emitNumericUnionDispatch(expr *ast.BinaryExpression, left, right, result valType) (valType, error) {
	plan := g.numericUnions[expr]
	if plan == nil || plan.uniform || !plan.types[0].same(left) || !plan.types[1].same(right) || !plan.result.same(result) {
		return valType{}, g.fail(expr, "numeric union operator was not planned")
	}
	previous := g.overlay
	defer func() { g.overlay = previous }()
	types := []valType{left, right}
	originals := plan.originals
	for i, operand := range []ast.Expression{expr.Left, expr.Right} {
		got, err := g.emitExpected(operand, types[i])
		if err != nil {
			return valType{}, err
		}
		if err := g.coerce(got, types[i], operand); err != nil {
			return valType{}, err
		}
		bound := originals[i]
		g.store(bound.slot, bound.typ)
	}
	variants := [][]valType{numericUnionVariants(left), numericUnionVariants(right)}
	stages, out := plan.stages, plan.out
	prefix := append([]vinfo(nil), g.a.stack...)
	done := g.fresh("numeric_union_done")
	var operands []ast.Expression
	var dispatch func(int) error
	dispatch = func(index int) error {
		if index == 2 {
			operation := ast.NewBinaryExpression(expr.Operator, operands[0], operands[1])
			ast.SetSpan(operation, expr.Span())
			got, err := g.emitBinary(operation)
			if err != nil {
				return err
			}
			if err := g.coerce(got, result, expr); err != nil {
				return err
			}
			g.store(out.slot, out.typ)
			g.a.gotoLabel(done)
			return nil
		}
		emit := func(tag int) error {
			bound := stages[index][tag]
			g.load(originals[index].slot, types[index])
			if types[index].kind == kindUnion {
				g.loadUnionPayload(types[index], tag)
			}
			g.store(bound.slot, bound.typ)
			name := g.fresh("numeric_union_operand")
			g.overlay = g.withOverlay(name, bound)
			operands = append(operands, ast.NewIdentifier(name))
			err := dispatch(index + 1)
			operands = operands[:len(operands)-1]
			return err
		}
		if types[index].kind != kindUnion {
			return emit(0)
		}
		labels := make([]string, len(variants[index]))
		for i := range labels {
			labels[i] = g.fresh("numeric_union_case")
		}
		bad := g.fresh("numeric_union_invalid")
		g.load(originals[index].slot, types[index])
		g.a.getfield(types[index].class, "tag", "I")
		g.a.tableSwitch(labels, bad)
		for tag, label := range labels {
			g.a.setStack(prefix)
			g.a.label(label)
			if err := emit(tag); err != nil {
				return err
			}
		}
		g.a.setStack(prefix)
		g.a.label(bad)
		emitStateThrow(g.a, "invalid numeric union tag")
		return nil
	}
	if err := dispatch(0); err != nil {
		return valType{}, err
	}
	g.a.setStack(prefix)
	g.a.label(done)
	g.load(out.slot, out.typ)
	return result, nil
}
