package graal

import "able/interpreter-go/pkg/ast"

// A nonexistent positional field supplies no type. Independent write
// constraints can still give its lexical storage a type before an earlier
// undefined read or closure capture is lowered. This never evaluates a RHS.
func (g *gen) resolveFailedPatternWriteTypes() error {
	if g.fn == nil || g.fn.fn == nil || len(g.patternAssignmentState().pending) == 0 {
		return nil
	}
	var failure error
	walkScalarArrayAST(g.fn.fn.Body, nil, false, func(node, _ ast.Node, barrier bool) {
		write, ok := node.(*ast.AssignmentExpression)
		if !ok || barrier || write.Operator != ast.AssignmentAssign || failure != nil {
			return
		}
		var id *ast.Identifier
		var annotation ast.TypeExpression
		switch left := write.Left.(type) {
		case *ast.Identifier:
			id = left
		case *ast.TypedPattern:
			id, _ = left.Pattern.(*ast.Identifier)
			annotation = left.TypeAnnotation
		}
		if id == nil || g.pendingPatternBinding(id.Name) == nil {
			return
		}
		var typ valType
		var err error
		if annotation != nil {
			typ, err = g.typeOf(annotation)
			typ = valueType(typ)
		} else {
			// Only context-independent literal types are constraints here.
			// Calls and compound expressions stay in the ordinary scan order.
			switch literal := write.Right.(type) {
			case *ast.IntegerLiteral:
				if literal.IntegerType == nil {
					return
				}
				typ, err = g.integerLiteralType(literal)
			case *ast.FloatLiteral:
				if literal.FloatType == nil {
					return
				}
				typ = floatLiteralType(literal)
			case *ast.BooleanLiteral:
				typ = boolType()
			case *ast.CharLiteral:
				typ = charType()
			case *ast.StringLiteral:
				typ = stringType()
			default:
				return
			}
		}
		if err == nil {
			err = g.resolvePendingPatternBinding(id.Name, typ, ast.AssignmentAssign)
		}
		failure = err
	})
	return failure
}
