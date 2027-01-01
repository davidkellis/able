package graal

import (
	"errors"
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// methodTooLargeError reports a method past the JVM's 64 KiB code limit (or
// its local or stack limits).
type methodTooLargeError struct {
	name string
	code int
}

func (e *methodTooLargeError) Error() string {
	return fmt.Sprintf("unsupported_static_lowering: method %s exceeds JVM code, local or stack limits", e.name)
}

// splitCodeBudget is the code size each split piece aims at, well below the
// 65535-byte limit because node counts only estimate code size.
const splitCodeBudget = 24000

var splitSerial int

// splitOversizedFunction answers a body too large for one JVM method with a
// copy whose statements run in a chain of nested closures, each called in
// tail position of the piece before it:
//
//	s1 ... sk
//	piece := fn() -> R { sk+1 ... sm; piece2 := ...; piece2() }
//	piece()
//
// Later pieces see earlier declarations by capture, and a closure called in
// tail position returns what the function would: a `return` or `!` in any
// piece ends the function with that value. Only bodies that already failed
// are split, so every other function is lowered as before.
func splitOversizedFunction(fn *fnSig, err error) *fnSig {
	var tooLarge *methodTooLargeError
	if !errors.As(err, &tooLarge) || tooLarge.code <= 0 || fn == nil || fn.fn == nil || fn.fn.Body == nil {
		return nil
	}
	stmts := fn.fn.Body.Body
	if len(stmts) < 2 {
		return nil
	}
	weights := make([]int, len(stmts))
	total := 0
	for i, stmt := range stmts {
		weights[i] = splitWeight(stmt)
		total += weights[i]
	}
	budget := total * splitCodeBudget / tooLarge.code
	if budget < 1 {
		budget = 1
	}
	var pieces [][]ast.Statement
	start, used := 0, 0
	for i := range stmts {
		if i > start && used+weights[i] > budget {
			pieces = append(pieces, stmts[start:i])
			start, used = i, 0
		}
		used += weights[i]
	}
	pieces = append(pieces, stmts[start:])
	if len(pieces) < 2 {
		// One statement carries the weight: split before it so the retry
		// lowers it in a method of its own.
		pieces = [][]ast.Statement{stmts[:len(stmts)-1], stmts[len(stmts)-1:]}
	}
	def := *fn.fn
	copy := *fn
	copy.fn = &def
	if fn.nextRound == nil && hasTailCall(fn.fn.Body) {
		copy.nextRound = newSplitRound(fn)
	}
	def.Body = splitPieces(fn, copy.nextRound, pieces)
	return &copy
}

func splitPieces(owner *fnSig, round *splitRound, pieces [][]ast.Statement) *ast.BlockExpression {
	fn := owner.fn
	inner := append([]ast.Statement(nil), pieces[len(pieces)-1]...)
	for i := len(pieces) - 2; i >= 0; i-- {
		first := inner[0]
		if round != nil {
			inner = append(round.mentions(), inner...)
		}
		lambda := ast.NewLambdaExpression(nil, ast.NewBlockExpression(inner), fn.ReturnType, nil, nil, true)
		name := fmt.Sprintf("__able_split_%d", splitSerial)
		splitSerial++
		decl := ast.NewAssignmentExpression(ast.AssignmentDeclare, ast.NewIdentifier(name), lambda)
		call := ast.NewFunctionCall(ast.NewIdentifier(name), nil, nil, false)
		for _, node := range []ast.Node{lambda, lambda.Body, decl, decl.Left, call, call.Callee} {
			ast.SetSpan(node, first.Span())
		}
		if round != nil {
			splitRounds[lambda] = round
		}
		if round == nil || i > 0 {
			inner = append(append([]ast.Statement(nil), pieces[i]...), decl, call)
			continue
		}
		inner = append(append(round.declarations(), pieces[i]...), decl)
		inner = append(inner, round.finish(call, owner.ret)...)
	}
	block := ast.NewBlockExpression(inner)
	ast.SetSpan(block, fn.Body.Span())
	return block
}

// splitWeight estimates a statement's code size by its node count. Nested
// functions are lowered as methods of their own.
func splitWeight(stmt ast.Statement) int {
	count := 0
	ast.Walk(stmt, func(node ast.Node) bool {
		count++
		switch node.(type) {
		case *ast.LambdaExpression, *ast.FunctionDefinition:
			return node == ast.Node(stmt)
		}
		return true
	})
	return count
}
