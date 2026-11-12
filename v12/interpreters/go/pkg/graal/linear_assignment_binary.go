package graal

import "able/interpreter-go/pkg/ast"

// Recognize an ordinary write or its ordered compound-assignment expansion.
// Return the actual operator node, retaining the single RHS evaluation/read.
func linearAssignmentBinary(stmt ast.Statement) (*ast.Identifier, *ast.BinaryExpression, ast.Expression) {
	if write, ok := stmt.(*ast.AssignmentExpression); ok && write.Operator == ast.AssignmentAssign {
		name, named := write.Left.(*ast.Identifier)
		binary, operated := write.Right.(*ast.BinaryExpression)
		if named && operated {
			if read, ok := binary.Left.(*ast.Identifier); ok && read.Name == name.Name {
				return name, binary, binary.Right
			}
		}
	}
	block, ok := stmt.(*ast.BlockExpression)
	if !ok || len(block.Body) < 3 {
		return nil, nil, nil
	}
	end := len(block.Body)
	write, written := block.Body[end-1].(*ast.AssignmentExpression)
	operation, operated := block.Body[end-2].(*ast.AssignmentExpression)
	read, readBack := block.Body[end-3].(*ast.AssignmentExpression)
	if !written || !operated || !readBack || write.Operator != ast.AssignmentAssign || operation.Operator != ast.AssignmentDeclare || read.Operator != ast.AssignmentDeclare {
		return nil, nil, nil
	}
	name, named := write.Left.(*ast.Identifier)
	stored, storedID := write.Right.(*ast.Identifier)
	result, resultID := operation.Left.(*ast.Identifier)
	previous, previousID := read.Left.(*ast.Identifier)
	source, sourceID := read.Right.(*ast.Identifier)
	binary, binaryOp := operation.Right.(*ast.BinaryExpression)
	if !named || !storedID || !resultID || !previousID || !sourceID || !binaryOp || stored.Name != result.Name || source.Name != name.Name {
		return nil, nil, nil
	}
	left, ok := binary.Left.(*ast.Identifier)
	if !ok || left.Name != previous.Name {
		return nil, nil, nil
	}
	rhs := binary.Right
	if id, ok := rhs.(*ast.Identifier); ok {
		writes := 0
		for _, stmt := range block.Body[:end-3] {
			ast.Walk(stmt, func(node ast.Node) bool {
				if assignment, ok := node.(*ast.AssignmentExpression); ok {
					for _, name := range globalPatternNames(assignment.Left) {
						if name.Name == id.Name {
							writes++
						}
					}
				}
				return true
			})
			if declaration, ok := stmt.(*ast.AssignmentExpression); ok && declaration.Operator == ast.AssignmentDeclare {
				if name, ok := declaration.Left.(*ast.Identifier); ok && name.Name == id.Name {
					rhs = declaration.Right
				}
			}
		}
		if writes != 1 {
			rhs = binary.Right
		}
	}
	return name, binary, rhs
}
