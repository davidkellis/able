package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) logicType(op string, left, right ast.Expression) (valType, error) {
	lhs, err := g.booleanOperandType(left)
	if err != nil {
		return valType{}, err
	}
	rhs, err := g.booleanOperandType(right)
	if err != nil {
		return valType{}, err
	}
	if lhs.kind == kindNever {
		return lhs, nil
	}
	if truth, known := g.expressionTruth(left, lhs); known {
		if (op == "&&" && !truth) || (op == "||" && truth) {
			return lhs, nil
		}
		return rhs, nil
	}
	if rhs.kind == kindNever {
		return lhs, nil
	}
	return g.unionOf([]valType{lhs, rhs})
}

func (g *gen) emitLogic(op string, left, right ast.Expression) (valType, error) {
	result, err := g.logicType(op, left, right)
	if err != nil {
		return valType{}, err
	}
	prefix := append([]vinfo(nil), g.a.stack...)
	lhs, err := g.emitBooleanOperand(left)
	if err != nil {
		return valType{}, err
	}
	if truth, known := g.expressionTruth(left, lhs); known {
		if (op == "&&" && !truth) || (op == "||" && truth) {
			return lhs, nil
		}
		g.discard(lhs)
		return g.emitBooleanOperand(right)
	}
	if lhs.kind == kindDouble {
		g.a.floatDup(lhs)
	} else if lhs.slots() == 2 {
		g.a.dup2()
	} else {
		g.a.dup()
	}
	g.truthy(lhs)
	selected, done := g.fresh("logic_left"), g.fresh("logic_done")
	branch := byte(0x99)
	if op == "||" {
		branch = 0x9a
	}
	g.a.ifBranch(branch, selected)
	g.discard(lhs)
	rhs, err := g.emitBooleanOperand(right)
	if err != nil && err != transferredOperand {
		return valType{}, err
	}
	if err == nil {
		if err := g.coerce(rhs, result, right); err != nil {
			return valType{}, err
		}
		g.a.gotoLabel(done)
	}
	g.a.setStack(append(append([]vinfo(nil), prefix...), lhs.vinfo()))
	g.a.label(selected)
	if err := g.coerce(lhs, result, left); err != nil {
		return valType{}, err
	}
	g.a.label(done)
	return result, nil
}

func (g *gen) emitNot(expr ast.Expression) (valType, error) {
	if err := g.emitCondition(expr); err != nil {
		return valType{}, err
	}
	g.a.iconst(1)
	g.a.ixor()
	return boolType(), nil
}
