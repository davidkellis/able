package graal

import (
	"strconv"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

// compoundOperandAt has the place of the operand in the body of a compound
// assignment to a field or a package variable (compound_order.go).
var compoundOperandAt map[*ast.BlockExpression]int

// compound writes `target OP= e` as its steps (spec 5.3.1): the parts of the
// target once each, the old value, e, the operation, the store.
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
	// A literal-only operand stays in the operation, where it adopts the
	// target's type (spec 6.1.1). It has no effects to order.
	rhs, operand := expr.Right, (*ast.AssignmentExpression)(nil)
	literal := typechecker.UntypedNumericExpression(rhs)
	stage := func() {
		if !literal {
			rhs = temporary(rhs)
			operand = statements[len(statements)-1].(*ast.AssignmentExpression)
		}
	}
	var target ast.AssignmentTarget
	var read ast.Expression
	local, first, indexed := false, false, false
	switch left := expr.Left.(type) {
	case *ast.Identifier:
		target, read = left, left
		resolved := r.lookup(left.Name)
		local = activeGlobals == nil || activeGlobals.byID[resolved] == nil
		first = local && !r.writtenByOperand(left.Name, rhs)
	case *ast.MemberAccessExpression:
		object := temporary(left.Object)
		member := ast.NewMemberAccessExpression(object, left.Member)
		ast.SetSpan(member, left.Span())
		target, read = member, member
	case *ast.ImplicitMemberExpression:
		target, read = left, left
	case *ast.IndexExpression:
		object, index := temporary(left.Object), temporary(left.Index)
		element := ast.NewIndexExpression(object, index)
		ast.SetSpan(element, left.Span())
		target, read, indexed = element, element, true
	default:
		return expr
	}
	if first {
		stage()
	}
	old := temporary(read)
	at := len(statements)
	if !first {
		stage()
	}
	operation := ast.NewBinaryExpression(op, old, rhs)
	ast.SetSpan(operation, expr.Span())
	value := temporary(operation)
	write := ast.NewAssignmentExpression(ast.AssignmentAssign, target, value)
	if _, name := target.(*ast.Identifier); name && operand != nil && op != ".<<" && op != ".>>" {
		compoundOperands[write] = operand
	}
	ast.SetSpan(write, expr.Span())
	// The final store converts the computed value and fails as a plain `=`
	// would. Expose its result rather than the unconverted temporary (§5.3).
	statements = append(statements, write)
	body := ast.NewBlockExpression(statements)
	ast.SetSpan(body, expr.Span())
	if indexed {
		indexCompoundReads[body] = true
	} else if !local && operand != nil {
		compoundOperandAt[body] = at
	}
	return body
}
