package graal

import "able/interpreter-go/pkg/ast"

type numericUnionPlan struct {
	types     [2]valType
	result    valType
	uniform   bool
	originals []binding
	stages    [][]binding
	out       binding
}

func (g *gen) scanNumericUnion(expr *ast.BinaryExpression) error {
	if g.ownsPlaceholder(expr) || !arithmetic(expr.Operator) && !isComparison(expr.Operator) {
		return nil
	}
	left, right, err := g.inferNumericOperands(expr)
	if err != nil {
		return err
	}
	result, uniform := g.numericUnionBinaryType(left, right, expr.Operator)
	if !uniform {
		var found bool
		result, found, err = g.numericUnionDispatchType(expr, left, right)
		if err != nil || !found {
			return err
		}
	}
	if old := g.numericUnions[expr]; old != nil && old.types[0].same(left) && old.types[1].same(right) && old.result.same(result) {
		return nil
	}
	plan := &numericUnionPlan{types: [2]valType{left, right}, result: result, uniform: uniform}
	for _, typ := range plan.types {
		if uniform {
			typ = result
		}
		plan.originals = append(plan.originals, g.allocSlot(typ))
	}
	if !uniform {
		plan.stages = make([][]binding, 2)
		for i, typ := range plan.types {
			for _, variant := range numericUnionVariants(typ) {
				plan.stages[i] = append(plan.stages[i], g.allocSlot(variant))
			}
		}
		plan.out = g.allocSlot(result)
	}
	if g.numericUnions == nil {
		g.numericUnions = map[*ast.BinaryExpression]*numericUnionPlan{}
	}
	g.numericUnions[expr] = plan
	return nil
}
