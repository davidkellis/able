package graal

import "able/interpreter-go/pkg/ast"

// A proof belongs to this closed body, never its function signature. Source
// calls and free names are excluded: their live target may change after export.
func (g *gen) callableTaskProof(lambda *ast.LambdaExpression, sig *fnSig) bool {
	if sig.importedProducer != nil || dictionarySpecKey(sig.ret) != "" {
		return false
	}
	bound := map[string]bool{}
	parameters := map[string]valType{}
	for i, param := range lambda.Params {
		if param == nil {
			return false
		}
		id, ok := param.Name.(*ast.Identifier)
		if !ok || i >= len(sig.params) {
			return false
		}
		if dictionarySpecKey(sig.params[i]) != "" {
			return false
		}
		bound[id.Name], parameters[id.Name] = true, sig.params[i]
	}
	if len(replacedIn) != 0 {
		return false // a function it calls may be replaced
	}
	shadowed := false
	ast.Walk(sig.fn.Body, func(node ast.Node) bool {
		if declaration, ok := node.(*ast.AssignmentExpression); ok && declaration.Operator == ast.AssignmentDeclare {
			ast.Walk(declaration.Left, func(pattern ast.Node) bool {
				if _, typeNode := pattern.(ast.TypeExpression); typeNode {
					return false
				}
				if id, ok := pattern.(*ast.Identifier); ok {
					if _, parameter := parameters[id.Name]; parameter {
						shadowed = true
						return false
					}
					bound[id.Name] = true
				}
				return true
			})
		}
		return true
	})
	if shadowed {
		return false
	}
	kernels := map[*ast.FunctionCall]bool{}
	members := map[*ast.MemberAccessExpression]bool{}
	names := map[*ast.Identifier]bool{}
	safe := true
	ast.Walk(sig.fn.Body, func(node ast.Node) bool {
		if !safe {
			return false
		}
		if _, typeNode := node.(ast.TypeExpression); typeNode {
			return false
		}
		switch n := node.(type) {
		case *ast.TypeCastExpression, *ast.TypedPattern, *ast.NilLiteral, *ast.ReturnStatement:
			// Keep every intermediate primitive. Interface/union conversions
			// and their subsequent operators need separate effect proofs.
			safe = false
		case *ast.BinaryExpression:
			switch n.Operator {
			case "+", "-", "*", "/", "//", "%", "^", ".&", ".|", ".^", ".<<", ".>>", "==", "!=", "<", "<=", ">", ">=", "&&", "||":
			default:
				safe = false // Pipes may invoke Apply; divmod creates a nominal value.
			}
		case *ast.UnaryExpression:
			switch n.Operator {
			case "+", "-", "!", ".~":
			default:
				safe = false
			}
		case *ast.FunctionCall:
			member, ok := n.Callee.(*ast.MemberAccessExpression)
			if !ok || member.Safe || len(n.TypeArguments) != 0 || len(n.Arguments) != 1 {
				safe = false
				return false
			}
			receiver, local := member.Object.(*ast.Identifier)
			name, named := member.Member.(*ast.Identifier)
			if !local || !named {
				safe = false
				return false
			}
			typ := parameters[receiver.Name]
			mode, _, reserved := splitIntOp(name.Name)
			if !typ.integer() || typ.character || !reserved || mode == "checked" {
				safe = false
				return false
			}
			kernels[n], members[member], names[name] = true, true, true
		case *ast.MemberAccessExpression:
			safe = members[n]
		case *ast.Identifier:
			safe = names[n] || bound[n.Name]
		}
		return safe
	})
	return safe && g.proveBoundedSpawn(sig, false, kernels)
}
