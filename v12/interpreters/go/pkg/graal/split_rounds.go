package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// splitRound carries a self tail call (tail_calls.go) out of the pieces of a
// split function: a piece leaves the arguments of the next round in variables
// of the first piece, which is the method itself and jumps.
type splitRound struct {
	owner *fnSig
	again string
	next  []string // one per parameter
}

// splitRounds names the round of a piece.
var splitRounds = map[*ast.LambdaExpression]*splitRound{}

// roundJumps holds the `return` statements that start the next round.
var roundJumps = map[*ast.ReturnStatement]*splitRound{}

func newSplitRound(owner *fnSig) *splitRound {
	round := &splitRound{owner: owner, again: fmt.Sprintf("__able_again_%d", splitSerial)}
	for i := range owner.params {
		round.next = append(round.next, fmt.Sprintf("__able_next_%d_%d", splitSerial, i))
	}
	splitSerial++
	return round
}

func (r *splitRound) declarations() []ast.Statement {
	stmts := []ast.Statement{ast.NewAssignmentExpression(ast.AssignmentDeclare, ast.ID(r.again), ast.Bool(false))}
	for i, name := range r.next {
		if param, ok := r.owner.fn.Params[i].Name.(*ast.Identifier); ok {
			stmts = append(stmts, ast.NewAssignmentExpression(ast.AssignmentDeclare, ast.ID(name), ast.ID(param.Name)))
		}
	}
	return stmts
}

// mentions makes a piece capture the variables.
func (r *splitRound) mentions() []ast.Statement {
	stmts := []ast.Statement{ast.ID(r.again)}
	for _, name := range r.next {
		stmts = append(stmts, ast.ID(name))
	}
	return stmts
}

// finish ends the method with the result of the pieces, or the next round.
func (r *splitRound) finish(call ast.Statement, ret valType) []ast.Statement {
	jump := ast.NewReturnStatement(nil)
	roundJumps[jump] = r
	again := ast.NewIfExpression(ast.ID(r.again), ast.NewBlockExpression([]ast.Statement{jump}), nil, nil)
	if ret.kind == kindVoid || ret.kind == kindUnit {
		return []ast.Statement{call, again}
	}
	result := r.again + "_result"
	return []ast.Statement{ast.NewAssignmentExpression(ast.AssignmentDeclare, ast.ID(result), call.(ast.Expression)), again, ast.ID(result)}
}

// emitRoundJump starts the next round with what a piece left.
func (g *gen) emitRoundJump(round *splitRound) error {
	for i, name := range round.next {
		bound, ok := g.lookupBinding(name)
		if !ok {
			return g.fail(g.fn.fn, "missing argument %d of the next round", i)
		}
		g.load(bound.slot, bound.typ)
	}
	return g.repeat(g.fn.params)
}

// leaveRound ends a piece whose last step calls the split function, with the
// arguments on the stack.
func (g *gen) leaveRound(round *splitRound) error {
	for i := len(round.next) - 1; i >= 0; i-- {
		bound, ok := g.lookupBinding(round.next[i])
		if !ok {
			return g.fail(g.fn.fn, "missing argument %d of the next round", i)
		}
		g.store(bound.slot, bound.typ)
	}
	bound, ok := g.lookupBinding(round.again)
	if !ok {
		return g.fail(g.fn.fn, "missing state of the next round")
	}
	g.a.iconst(1)
	g.store(bound.slot, bound.typ)
	g.pushZero(g.fn.ret) // never looked at
	return g.rawReturn(g.fn.ret)
}

func (g *gen) pushZero(typ valType) {
	switch typ.kind {
	case kindVoid:
	case kindFloat, kindDouble:
		g.a.floatConst(0, typ.vinfo())
	case kindLong:
		g.a.lconst(0)
	case kindBool:
		g.a.iconst(0)
	default:
		g.a.aconstNull()
		g.a.checkcast(typ.vinfo().class)
	}
}
