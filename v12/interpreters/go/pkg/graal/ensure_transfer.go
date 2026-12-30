package graal

import "able/interpreter-go/pkg/ast"

type ensureTransfer struct {
	label  string
	depth  int
	prefix []vinfo
	ret    bool
}

type ensureExit struct {
	entry string
	next  ensureTransfer
}

type ensureScope struct {
	body  *ast.BlockExpression
	exits []ensureExit
}

func (g *gen) returnValue(typ valType) error {
	if len(g.ensureStack) == 0 {
		return g.rawReturn(typ)
	}
	if typ.kind != kindVoid {
		g.store(g.returnLocal.slot, typ)
	}
	g.trimOperandStack(nil)
	g.routeEnsureTransfer(ensureTransfer{ret: true})
	return nil
}

// Every cleanup continuation is outside that ensure's protected range. A
// cleanup raise can reach outer handlers without re-entering its own cleanup.
func (g *gen) routeEnsureTransfer(next ensureTransfer) {
	if len(g.ensureStack) > next.depth {
		scope := g.ensureStack[len(g.ensureStack)-1]
		for _, exit := range scope.exits {
			if exit.next.label == next.label && exit.next.depth == next.depth && exit.next.ret == next.ret {
				g.a.gotoLabel(exit.entry)
				return
			}
		}
		exit := ensureExit{entry: g.fresh("ensure_exit"), next: next}
		scope.exits = append(scope.exits, exit)
		g.a.gotoLabel(exit.entry)
		return
	}
	if next.ret {
		if g.fn.ret.kind != kindVoid {
			g.load(g.returnLocal.slot, g.fn.ret)
		}
		_ = g.rawReturn(g.fn.ret) // no expanded body has an ensure
	} else {
		g.a.gotoLabel(next.label)
	}
}

func (g *gen) trimOperandStack(prefix []vinfo) {
	for len(g.a.stack) > len(prefix) {
		top := g.a.stack[len(g.a.stack)-1]
		switch top.kind {
		case vtLong:
			g.a.popLong()
		case vtDouble, vtFloat:
			g.a.floatPop(top)
		case vtInt:
			g.a.popInt()
		default:
			g.a.pop(top.kind)
			g.a.u8(0x57)
		}
	}
}

func (g *gen) emitEnsureCleanup(body *ast.BlockExpression) (bool, error) {
	if body == nil {
		return false, nil
	}
	return g.emitStmtList(body.Body)
}
