package graal

import (
	"strconv"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

// Evaluate the RHS first, then capture the address and read its current value.
// The operator and ordinary assignment reuse those single evaluations (§5.3).
// Lexical temporaries keep nested assignments and loops independent.
func (r *bindingResolver) compound(expr *ast.AssignmentExpression, op string) ast.Expression {
	var statements []ast.Statement
	temporary := func(value ast.Expression) *ast.Identifier {
		r.next++
		id := ast.NewIdentifier("$address" + strconv.Itoa(r.next))
		ast.SetSpan(id, value.Span())
		decl := ast.NewAssignmentExpression(ast.AssignmentDeclare, id, value)
		ast.SetSpan(decl, expr.Span())
		statements = append(statements, decl)
		return id
	}
	rhs := expr.Right
	// A literal-only operand stays in the operation, where it adopts the
	// target's type (spec 6.1.1). It has no effects to order before the read.
	if !typechecker.UntypedNumericExpression(rhs) {
		rhs = temporary(rhs)
	}
	var target ast.AssignmentTarget
	var read ast.Expression
	switch left := expr.Left.(type) {
	case *ast.Identifier:
		target, read = left, left
	case *ast.MemberAccessExpression:
		object := temporary(left.Object)
		member := ast.NewMemberAccessExpression(object, left.Member)
		ast.SetSpan(member, left.Span())
		target, read = member, member
	case *ast.ImplicitMemberExpression:
		target, read = left, left
	case *ast.IndexExpression:
		object, index := temporary(left.Object), temporary(left.Index)
		indexed := ast.NewIndexExpression(object, index)
		ast.SetSpan(indexed, left.Span())
		target, read = indexed, indexed
	default:
		return expr
	}
	readIndex := len(statements)
	old := temporary(read)
	operation := ast.NewBinaryExpression(op, old, rhs)
	ast.SetSpan(operation, expr.Span())
	value := temporary(operation)
	write := ast.NewAssignmentExpression(ast.AssignmentAssign, target, value)
	if _, local := target.(*ast.Identifier); local && rhs != expr.Right && op != ".<<" && op != ".>>" {
		compoundOperands[write] = statements[0].(*ast.AssignmentExpression)
	}
	ast.SetSpan(write, expr.Span())
	// The final store converts the computed value and fails as a plain `=`
	// would. Expose its result rather than the unconverted temporary (§5.3).
	statements = append(statements, write)
	body := ast.NewBlockExpression(statements)
	ast.SetSpan(body, expr.Span())
	if _, indexed := read.(*ast.IndexExpression); indexed {
		indexCompoundReads[body] = readIndex
	}
	return body
}
