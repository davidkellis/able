package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) transferValueTypes(body *ast.BlockExpression, label string) ([]valType, error) {
	var types []valType
	var failure error
	g.walkFlowSyntax(body, func(node ast.Node) bool {
		if failure != nil {
			return false
		}
		switch n := node.(type) {
		case *ast.FunctionDefinition, *ast.LambdaExpression, *ast.SpawnExpression, *ast.IteratorLiteral:
			return false
		case *ast.LoopExpression, *ast.WhileLoop, *ast.ForLoop:
			return label != ""
		case *ast.BreakpointExpression:
			return n.Label == nil || n.Label.Name != label
		case *ast.BreakStatement:
			if label == "" && n.Label != nil || label != "" && (n.Label == nil || n.Label.Name != label) {
				return false
			}
			if n.Value == nil {
				types = append(types, nilType())
				return false
			}
			typ, ok := g.breakTypes[n]
			if !ok {
				typ, failure = g.inferType(n.Value)
			}
			types = append(types, typ)
			return false
		}
		return true
	})
	return types, failure
}
