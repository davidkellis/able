package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) emitNilComparison(expr *ast.BinaryExpression, left, right valType) (bool, error) {
	if expr.Operator != "==" && expr.Operator != "!=" {
		return false, nil
	}
	if left.kind != kindNil && right.kind != kindNil {
		return false, nil
	}
	value := left
	if left.kind == kindNil {
		value = right
	}
	// A value that is never nil is the instance of a type parameter here: the
	// checker rejects the comparison elsewhere.
	if value.kind == kindVoid || value.kind == kindNever {
		return false, nil
	}
	if got, err := g.emitExpr(expr.Left); err != nil {
		return true, err
	} else if left.kind == kindNil {
		g.discard(got)
	}
	if got, err := g.emitExpr(expr.Right); err != nil {
		return true, err
	} else if left.kind != kindNil {
		g.discard(got)
	}
	prefix := append([]vinfo(nil), g.a.stack[:len(g.a.stack)-1]...)
	done := g.fresh("nil_equal")
	emit := func(typ valType) error {
		if typ.kind == kindFieldValue {
			g.a.getfield(fieldValueClass, "kind", "I")
			g.a.iconst(fieldValueKind(nilType()))
			if err := g.emitBoolCompare("=="); err != nil {
				return err
			}
		} else {
			g.discard(typ)
			g.a.iconst(boolInt(typ.kind == kindNil))
		}
		g.a.gotoLabel(done)
		return nil
	}
	if err := g.dispatchLeaves(value, emit, emit); err != nil {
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
