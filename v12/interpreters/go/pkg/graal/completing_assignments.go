package graal

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

// noteCompletingAssignments marks the assignments that end a callable returning
// a union with void, such as `!void` (spec 4.1.7). See assignmentType.
func (g *gen) noteCompletingAssignments(body *ast.BlockExpression) {
	g.completingAssignments = nil
	ret := valueType(g.fn.ret)
	if body == nil || ret.kind == kindUnit || !assignmentContainsVoid(ret) {
		return
	}
	g.completingAssignments = map[*ast.AssignmentExpression]bool{}
	ast.ResultAssignments(body, func(expr *ast.AssignmentExpression) { g.completingAssignments[expr] = true })
}

// dropsAssignedValue reports that expr completes its callable and that the
// result cannot hold its value.
func (g *gen) dropsAssignedValue(expr *ast.AssignmentExpression, typ valType) bool {
	if !g.completingAssignments[expr] || typ.kind == kindNever || typ.openValue {
		return false
	}
	return !g.assignable(typ, valueType(g.fn.ret)) || len(g.fn.subst) != 0 && g.checkedDrop(expr)
}

// checkedDrop is the checker's decision for the declaration: a value of type T
// is dropped in every instance of a generic function, also in one whose T
// happens to fit the result.
func (g *gen) checkedDrop(expr *ast.AssignmentExpression) bool {
	if checkedLaterUse.dropped == nil && checkedLaterUse.loadLiterals != nil {
		checkedLaterUse.dropped = map[boundReceiverKey]bool{}
		if result, err := checkedLaterUse.loadLiterals(); err == nil {
			checkedLaterUse.dropped = droppedAssignmentTable(result)
		}
	}
	return checkedLaterUse.dropped[g.checkedFactKey(assignmentFactName(expr))]
}

// assignmentFactName stands for the assignment in tables of the checker's facts.
func assignmentFactName(expr *ast.AssignmentExpression) *ast.Identifier {
	name := ast.NewIdentifier("=")
	ast.SetSpan(name, expr.Span())
	return name
}

func droppedAssignmentTable(result typechecker.CheckResult) map[boundReceiverKey]bool {
	table := map[boundReceiverKey]bool{}
	for _, facts := range result.DroppedAssignments {
		for expr, file := range facts {
			table[boundReceiverKeyOf(assignmentFactName(expr), file)] = true
		}
	}
	return table
}
