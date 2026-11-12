package graal

import "able/interpreter-go/pkg/ast"

// A branch/iteration-local declaration needs no storage join with its caller.
// Resolved names distinguish it from outer bindings, whose conditional writes
// must remain excluded by the ordinary shared-storage analysis.
func regionLocalAssignments(body *ast.BlockExpression, roots map[*ast.AssignmentExpression]bool, declared map[string]bool) {
	if body == nil {
		return
	}
	localRoots := map[*ast.AssignmentExpression]bool{}
	localDeclarations := map[string]bool{}
	linearLocalAssignments(body, localRoots, localDeclarations)
	for write := range localRoots {
		name := write.Left.(*ast.Identifier).Name
		if localDeclarations[name] {
			roots[write] = true
		}
	}
	for name := range localDeclarations {
		declared[name] = true
	}
}
