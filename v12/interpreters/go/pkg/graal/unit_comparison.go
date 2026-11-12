package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) emitUnitComparison(expr *ast.BinaryExpression, left, right valType) (bool, error) {
	if expr.Operator != "==" && expr.Operator != "!=" || left.kind != kindUnit && right.kind != kindUnit {
		return false, nil
	}
	value := left
	if left.kind == kindUnit {
		value = right
	}
	if got, err := g.emitExpr(expr.Left); err != nil {
		return true, err
	} else if left.kind == kindUnit {
		g.discard(got)
	}
	if got, err := g.emitExpr(expr.Right); err != nil {
		return true, err
	} else if left.kind != kindUnit {
		g.discard(got)
	}
	prefix := append([]vinfo(nil), g.a.stack[:len(g.a.stack)-1]...)
	done := g.fresh("unit_equal")
	emit := func(typ valType) error {
		g.discard(typ)
		g.a.iconst(boolInt(typ.kind == kindUnit))
		g.a.gotoLabel(done)
		return nil
	}
	if err := g.dispatchOutcome(value, emit, emit); err != nil {
		return true, err
	}
	g.a.setStack(append(prefix, vinfo{kind: vtInt}))
	g.a.label(done)
	if expr.Operator == "!=" {
		g.a.iconst(1)
		g.a.ixor()
	}
	return true, nil
}
