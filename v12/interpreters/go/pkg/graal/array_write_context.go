package graal

import "able/interpreter-go/pkg/ast"

// Infer an otherwise untyped empty array from later writes in this lexical
// block. This changes only typing; allocation and every write retain their
// source evaluation order and ordinary type/error checks.
func (g *gen) arrayWriteContext(name string, initializer ast.Expression, following []ast.Statement) (valType, bool) {
	if literal, ok := initializer.(*ast.ArrayLiteral); !ok || len(literal.Elements) != 0 {
		call, ok := initializer.(*ast.FunctionCall)
		if !ok {
			return valType{}, false
		}
		if _, _, factory := g.arrayFactory(call); !factory || len(call.TypeArguments) != 0 {
			return valType{}, false
		}
	}
	previous, hinted := g.hint, g.hinted
	g.hinted = false
	defer func() { g.hint, g.hinted = previous, hinted }()
	var elements []valType
	for _, statement := range following {
		ast.Walk(statement, func(node ast.Node) bool {
			switch value := node.(type) {
			case *ast.FunctionDefinition, *ast.LambdaExpression, *ast.IteratorLiteral, *ast.SpawnExpression:
				return false
			case *ast.BlockExpression:
				for _, child := range value.Body {
					if declaration, ok := child.(*ast.AssignmentExpression); ok && declaration.Operator == ast.AssignmentDeclare && patternNames(declaration.Left, name) {
						return false
					}
				}
			case *ast.ForLoop:
				if patternNames(value.Pattern, name) {
					return false
				}
			case *ast.MatchClause:
				if patternNames(value.Pattern, name) {
					return false
				}
			case *ast.RescueExpression:
				return false
			case *ast.FunctionCall:
				member, ok := value.Callee.(*ast.MemberAccessExpression)
				if !ok || member.Safe || len(value.Arguments) != 1 {
					break
				}
				owner, ok := member.Object.(*ast.Identifier)
				method, named := member.Member.(*ast.Identifier)
				if !ok || !named || owner.Name != name || method.Name != "push" {
					break
				}
				if typ, err := g.inferHandleType(value.Arguments[0]); err == nil {
					elements = append(elements, typ)
				}
			}
			return true
		})
	}
	if len(elements) == 0 {
		return valType{}, false
	}
	element, err := g.joinFlowTypes(elements)
	if err != nil {
		return valType{}, false
	}
	return g.trackArray(arrayType(element)), true
}

func patternNames(node ast.Node, name string) bool {
	found := false
	ast.Walk(node, func(child ast.Node) bool {
		if id, ok := child.(*ast.Identifier); ok && id.Name == name {
			found = true
		}
		return !found
	})
	return found
}
