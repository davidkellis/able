package graal

import "able/interpreter-go/pkg/ast"

// transferValueTypes returns the types of the values that breaks carry out of
// body, and the empty literals among them that the others may type.
func (g *gen) transferValueTypes(body *ast.BlockExpression, label string) ([]valType, []ast.Expression, error) {
	var types []valType
	var open []ast.Expression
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
			if result := resultExpression(n.Value); !ok && g.untypedEmptyLiteral(result) {
				if g.hinted {
					if failure = g.adoptSiblingType(result, siblingTypes{g.hint}); failure != nil {
						return false
					}
				}
				open = append(open, result)
				return false
			}
			if !ok {
				typ, failure = g.inferType(n.Value)
			}
			types = append(types, typ)
			return false
		}
		return true
	})
	return types, open, failure
}

// completeOpenLiterals gives the empty literals in open the type of their
// siblings and adds their types.
func (g *gen) completeOpenLiterals(types []valType, open []ast.Expression) ([]valType, error) {
	siblings := siblingTypes(types)
	for _, literal := range open {
		if err := g.adoptSiblingType(literal, siblings); err != nil {
			return nil, err
		}
		typ, err := g.inferType(literal)
		if err != nil {
			return nil, err
		}
		types = append(types, typ)
	}
	return types, nil
}
