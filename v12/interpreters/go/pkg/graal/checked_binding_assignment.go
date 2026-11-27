package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) checkedBindingAssignmentNeeded(expr *ast.AssignmentExpression, storage valType) bool {
	if expr.Operator != ast.AssignmentAssign || !g.checkedAssignmentNeeded(expr.Right, storage) {
		return false
	}
	id, ok := expr.Left.(*ast.Identifier)
	if !ok || g.fn == nil || g.fn.home == nil {
		return false
	}
	if g.sharedLocals != nil && g.sharedLocals.annotations[id.Name] != nil {
		return true
	}
	home := g.fn.home
	if home.assignmentContracts == nil && home.ast != nil {
		home.assignmentContracts = map[string]bool{}
		ast.Walk(home.ast, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.TypedPattern:
				if id, ok := n.Pattern.(*ast.Identifier); ok && n.TypeAnnotation != nil {
					home.assignmentContracts[id.Name] = true
				}
			case *ast.FunctionParameter:
				if id, ok := n.Name.(*ast.Identifier); ok && n.ParamType != nil {
					home.assignmentContracts[id.Name] = true
				}
			}
			return true
		})
	}
	return home.assignmentContracts[id.Name]
}

func (g *gen) emitCheckedBindingAssignment(expr *ast.AssignmentExpression, target binding, keep bool) (valType, error) {
	err := g.emitCheckedAssignment(expr.Right, target.typ, keep, g.patternAssignmentRaises(expr), nil, func(converted binding) error {
		g.load(converted.slot, converted.typ)
		g.store(target.slot, target.typ)
		return nil
	})
	return dynamicValueType(), err
}
