package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) primitiveChunkProof(loop *ast.WhileLoop) (binding, *binding, int64, bool) {
	counter, bound, _, ok := g.boundedAdditionLoop(loop)
	if !ok || g.undefinedSlots[counter.slot] != "" || bound != nil && g.undefinedSlots[bound.slot] != "" {
		return binding{}, nil, 0, false
	}
	literal := int64(0)
	if bound == nil {
		condition := loop.Condition.(*ast.BinaryExpression)
		expression := condition.Right
		if condition.Operator == ">" {
			expression = condition.Left
		}
		literal = integerLiteralValue(expression).Int64()
	}
	private := func(name string) bool {
		value, ok := g.privateIndexRangeLocal(name)
		return ok && (value.typ.same(longType()) || value.typ.same(boolType())) && dictionarySpecKey(value.typ) == ""
	}
	valid, nodes := true, 0
	var visit func(ast.Node) bool
	visit = func(node ast.Node) bool {
		nodes++
		if !valid || nodes > 128 {
			valid = false
			return false
		}
		switch value := node.(type) {
		case *ast.BlockExpression, *ast.IfExpression, *ast.ElseIfClause:
		case *ast.AssignmentExpression:
			id, ok := value.Left.(*ast.Identifier)
			valid = ok && private(id.Name)
		case *ast.Identifier:
			valid = private(value.Name)
		case *ast.IntegerLiteral:
			valid = g.signedIndexLiteral(value)
		case *ast.BooleanLiteral:
		case *ast.UnaryExpression:
			valid = value.Operator == "-" || value.Operator == "+" || value.Operator == ".~" || value.Operator == "!"
		case *ast.BinaryExpression:
			switch value.Operator {
			case "+", "-", "*", "%", ".&", ".|", ".^", ".<<", ".>>", "==", "!=", "<", "<=", ">", ">=", "&&", "||":
			default:
				valid = false
			}
		case *ast.FunctionCall:
			member, ok := value.Callee.(*ast.MemberAccessExpression)
			if !ok || member.Safe || len(value.Arguments) != 1 || len(value.TypeArguments) != 0 {
				valid = false
				return false
			}
			id, local := member.Object.(*ast.Identifier)
			name, named := member.Member.(*ast.Identifier)
			if !local || !named || !private(id.Name) {
				valid = false
				return false
			}
			binding, _ := g.lookupBinding(id.Name)
			mode, _, kernel := splitIntOp(name.Name)
			if !binding.typ.same(longType()) || !kernel || mode == "checked" {
				valid = false
				return false
			}
			ast.Walk(member.Object, visit)
			ast.Walk(value.Arguments[0], visit)
			return false // Only the reserved native integer operation is invoked.
		default:
			valid = false // No calls, captures, transfers, nested loops or nominal work.
		}
		return valid
	}
	ast.Walk(loop.Body, visit)
	return counter, bound, literal, valid
}
