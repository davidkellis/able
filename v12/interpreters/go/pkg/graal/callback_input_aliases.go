package graal

import "able/interpreter-go/pkg/ast"

// Lexical identities distinguish shadowed variables. Only unchanged aliases
// can constrain the original callback; a reassigned alias supplies no evidence.
func callbackInputAliases(statements []ast.Statement, name string) (map[string]bool, bool) {
	relations := map[string]string{}
	writes := map[string]int{}
	for _, statement := range statements {
		ast.Walk(statement, func(node ast.Node) bool {
			if _, nested := node.(*ast.FunctionDefinition); nested {
				return false
			}
			assignment, ok := node.(*ast.AssignmentExpression)
			if !ok {
				return true
			}
			ast.Walk(assignment.Left, func(target ast.Node) bool {
				if id, ok := target.(*ast.Identifier); ok {
					writes[id.Name]++
				}
				return true
			})
			if assignment.Operator == ast.AssignmentDeclare {
				left, leftOK := assignment.Left.(*ast.Identifier)
				right, rightOK := assignment.Right.(*ast.Identifier)
				if leftOK && rightOK {
					relations[left.Name] = right.Name
				}
			}
			return true
		})
	}
	aliases := map[string]bool{name: true}
	for changed := true; changed; {
		changed = false
		for alias, source := range relations {
			if !aliases[alias] && aliases[source] && writes[alias] == 1 {
				aliases[alias], changed = true, true
			}
		}
	}
	return aliases, writes[name] != 0
}

func (g *gen) callbackStoreInputs(assignment *ast.AssignmentExpression) ([]valType, bool) {
	if typed, ok := assignment.Left.(*ast.TypedPattern); ok {
		return callbackContractInputs(typed.TypeAnnotation, g.structs, g.ifaces, g.subst, map[any]bool{})
	}
	if member, ok := assignment.Left.(*ast.MemberAccessExpression); ok {
		if typ, err := g.inferHandleType(member); err == nil {
			return callbackValueInputs(typ)
		}
	}
	return nil, false
}
