package graal

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

// Infer an otherwise untyped empty array from later writes in this lexical
// block. This changes only typing; allocation and every write retain their
// source evaluation order and ordinary type/error checks.
func (g *gen) arrayWriteContext(name string, initializer ast.Expression, following []ast.Statement) (valType, bool) {
	if literal, ok := initializer.(*ast.ArrayLiteral); !ok || len(literal.Elements) != 0 && !typechecker.OpenLiteral(literal) {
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
	note := func(value ast.Expression) {
		if typ, err := g.inferHandleType(value); err == nil {
			elements = append(elements, typ)
		} else if typ, ok := g.spawnTailStructType(value); ok {
			elements = append(elements, typ)
		}
	}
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
				note(value.Arguments[0])
			case *ast.AssignmentExpression:
				if target, ok := value.Left.(*ast.IndexExpression); ok && isIdentifierNamed(target.Object, name) {
					note(value.Right)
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

// assignedValueContext reads the type of a declaration that stays open from the
// first `name = value` after it (spec 5.1.2).
func (g *gen) assignedValueContext(name string, following []ast.Statement) (typ valType, found bool) {
	previous, hinted := g.hint, g.hinted
	g.hinted = false
	defer func() { g.hint, g.hinted = previous, hinted }()
	for _, statement := range following {
		ast.Walk(statement, func(node ast.Node) bool {
			switch value := node.(type) {
			case *ast.FunctionDefinition, *ast.LambdaExpression, *ast.IteratorLiteral, *ast.SpawnExpression:
				return false
			case *ast.AssignmentExpression:
				target, ok := value.Left.(*ast.Identifier)
				if !ok || target.Name != name || value.Operator != ast.AssignmentAssign {
					break
				}
				if assigned, err := g.inferHandleType(value.Right); err == nil {
					typ, found = assigned, true
				}
			}
			return !found
		})
		if found {
			return typ, true
		}
	}
	return valType{}, false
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

// spawnTailStructType types `spawn { ...; S { ... } }` by its final struct
// literal when the whole body cannot be typed yet: locals declared between
// the array and the push are not in scope while its element type is chosen.
// Lowering the push still checks the spawned value against it.
func (g *gen) spawnTailStructType(expr ast.Expression) (valType, bool) {
	spawn, ok := expr.(*ast.SpawnExpression)
	if !ok {
		return valType{}, false
	}
	block, ok := spawn.Expression.(*ast.BlockExpression)
	if !ok || len(block.Body) == 0 {
		return valType{}, false
	}
	literal, ok := block.Body[len(block.Body)-1].(*ast.StructLiteral)
	if !ok {
		return valType{}, false
	}
	layout, err := g.structLayoutOf(literal)
	if err != nil || layout.template != nil || len(layout.subst) != 0 || primitiveStringLayout(layout) {
		return valType{}, false
	}
	return futureType(g.structLiteralType(literal, layout)), true
}
