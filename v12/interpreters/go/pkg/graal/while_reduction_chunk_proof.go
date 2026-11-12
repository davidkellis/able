package graal

import "able/interpreter-go/pkg/ast"

// The term is either invariant or an invariant plus/minus the private counter.
// Runtime entry guards prove its entire interval, not just its final value.
type reductionChunkTerm struct {
	value    ast.Expression
	operator *ast.BinaryExpression
	counter  bool
}

func (g *gen) reductionChunkProof(loop *ast.WhileLoop) (binding, *binding, boundedAddition, reductionChunkTerm, bool) {
	if g.schedulerBudget < 0 || loop.Body == nil || len(loop.Body.Body) != 2 {
		return binding{}, nil, boundedAddition{}, reductionChunkTerm{}, false
	}
	counter, bound, plans := g.boundedAdditionPlans(loop)
	if len(plans) != 1 || g.undefinedSlots[counter.slot] != "" || bound != nil && g.undefinedSlots[bound.slot] != "" {
		return binding{}, nil, boundedAddition{}, reductionChunkTerm{}, false
	}
	_, expression, term := linearAssignmentBinary(loop.Body.Body[0])
	if expression != plans[0].expression || !g.privateReductionSyntax(loop.Body) {
		return binding{}, nil, boundedAddition{}, reductionChunkTerm{}, false
	}
	_, _, writes, ok := g.boundedAdditionLoop(loop)
	if !ok {
		return binding{}, nil, boundedAddition{}, reductionChunkTerm{}, false
	}
	isCounter := func(expr ast.Expression) bool {
		id, ok := expr.(*ast.Identifier)
		if !ok {
			return false
		}
		value, ok := g.privateReductionLocal(id.Name)
		return ok && value.slot == counter.slot
	}
	invariant := func(expr ast.Expression) bool {
		if literal := integerLiteralValue(expr); literal != nil {
			return literal.IsInt64() && g.signedIndexLiteral(expr)
		}
		id, ok := expr.(*ast.Identifier)
		if !ok || writes[id.Name] != 0 {
			return false
		}
		_, ok = g.privateReductionLocal(id.Name)
		return ok
	}
	plan := reductionChunkTerm{value: term}
	switch {
	case isCounter(term):
		plan.counter = true
	case invariant(term):
	default:
		binary, ok := term.(*ast.BinaryExpression)
		if !ok || binary.Operator != "+" && binary.Operator != "-" {
			return binding{}, nil, boundedAddition{}, reductionChunkTerm{}, false
		}
		if isCounter(binary.Left) && invariant(binary.Right) {
			plan.value = binary.Right
		} else if isCounter(binary.Right) && invariant(binary.Left) {
			plan.value = binary.Left
		} else {
			return binding{}, nil, boundedAddition{}, reductionChunkTerm{}, false
		}
		plan.counter, plan.operator = true, binary
	}
	return counter, bound, plans[0], plan, true
}

// Exclude calls, shared/captured storage, control transfers and nominal
// operations. The original assignments still execute on every iteration.
func (g *gen) privateReductionSyntax(body *ast.BlockExpression) bool {
	valid := true
	ast.Walk(body, func(node ast.Node) bool {
		if !valid {
			return false
		}
		switch value := node.(type) {
		case *ast.BlockExpression:
		case *ast.AssignmentExpression:
			_, valid = value.Left.(*ast.Identifier)
		case *ast.Identifier:
			binding, exists := g.privateReductionLocal(value.Name)
			valid = exists && g.undefinedSlots[binding.slot] == ""
		case *ast.IntegerLiteral:
			valid = g.signedIndexLiteral(value)
		case *ast.BinaryExpression:
			valid = value.Operator == "+" || value.Operator == "-"
		case *ast.UnaryExpression:
			valid = integerLiteralValue(value) != nil && g.signedIndexLiteral(value)
		default:
			valid = false
		}
		return valid
	})
	return valid
}
