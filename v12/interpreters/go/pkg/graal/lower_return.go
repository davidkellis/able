package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) emitReturn(n *ast.ReturnStatement) (terminated bool, err error) {
	if round := roundJumps[n]; round != nil {
		return true, g.emitRoundJump(round)
	}
	if n.Argument == nil {
		if g.fn.ret.kind != kindVoid {
			if g.fn.ret.kind == kindUnit || g.assignable(unitType(), g.fn.ret) {
				g.emitUnit()
				return true, g.adaptReturn(unitType(), n)
			}
			return false, g.fail(n, "return needs a value")
		}
		return true, g.returnValue(valType{kind: kindVoid})
	}
	if n.TailCall {
		defer g.offerJump(n.Argument)()
	}
	if g.fn.ret.kind == kindVoid || g.fn.ret.kind == kindUnit {
		if statement, ok := n.Argument.(ast.Statement); ok && !n.TailCall {
			terminated, err := g.emitStmt(statement)
			if err != nil || terminated {
				return terminated, err
			}
		} else {
			typ, err := g.emitExpr(n.Argument)
			if err != nil || typ.kind == kindNever {
				return typ.kind == kindNever, err
			}
			g.discard(typ)
		}
		if g.fn.ret.kind == kindUnit {
			g.emitUnit()
		}
		return true, g.returnValue(g.fn.ret)
	}
	if err := g.noteExpectedLambda(n.Argument, g.fn.ret); err != nil {
		return false, err
	}
	leave := g.offerReturn(n.Argument)
	typ, err := g.emitExpected(n.Argument, g.fn.ret)
	leave()
	if err != nil {
		return false, err
	}
	if n.TailCall && typ.kind == kindNever {
		return true, nil
	}
	if err := g.adaptReturn(typ, n); err != nil {
		return false, err
	}
	return true, nil
}
