package graal

import "able/interpreter-go/pkg/ast"

const awaitName = "await"

// awaitMemberCalls has, for a call `x.await()`, the `await(x)` it means when x
// has no method of that name.
var awaitMemberCalls map[*ast.FunctionCall]*ast.AwaitExpression

// builtinAwait reports that the name `await` means the built-in function here.
func (r *bindingResolver) builtinAwait() bool {
	return r.lookup(awaitName) == "" && (activeGlobals == nil || !activeGlobals.functionNames[awaitName])
}

// awaitCall gives a call of the built-in `await` its own node (spec 12.6).
func (r *bindingResolver) awaitCall(call *ast.FunctionCall) *ast.AwaitExpression {
	if len(call.TypeArguments) != 0 {
		return nil
	}
	var operand ast.Expression
	switch callee := call.Callee.(type) {
	case *ast.Identifier:
		if callee.Name == awaitName && len(call.Arguments) == 1 {
			operand = call.Arguments[0]
		}
	case *ast.MemberAccessExpression:
		name, ok := callee.Member.(*ast.Identifier)
		if ok && name.Name == awaitName && !callee.Safe && len(call.Arguments) == 0 {
			operand = callee.Object
		}
	}
	if operand == nil || ast.ContainsPlaceholder(operand) || !r.builtinAwait() {
		return nil
	}
	expr := ast.NewAwaitExpression(operand)
	ast.SetSpan(expr, call.Span())
	return expr
}

// awaitFunctionValue is `await` where it is used as a value.
func awaitFunctionValue(at *ast.Identifier) ast.Expression {
	value := ast.ID("$awaited")
	body := ast.NewAwaitExpression(value)
	lambda := ast.NewLambdaExpression([]*ast.FunctionParameter{ast.NewFunctionParameter(ast.ID("$awaited"), nil)}, body, nil, nil, nil, false)
	ast.SetSpan(body, at.Span())
	ast.SetSpan(lambda, at.Span())
	return lambda
}

// awaited is the ordinary expression an `await` of a single value stands for:
// `value()` of a task, `receive()` of a channel, and a list of one otherwise.
// It is nil for a list, and for any other expression.
func (g *gen) awaited(expr ast.Expression) ast.Expression {
	node, ok := expr.(*ast.AwaitExpression)
	if call, member := expr.(*ast.FunctionCall); member && awaitMemberCalls[call] != nil {
		node, ok = awaitMemberCalls[call], true
		receiver, err := g.inferType(node.Expression)
		if err != nil {
			return nil
		}
		methods, err := methodsNamed(receiver, awaitName, g.structs, g.ifaces, g.defaultInterfaceContext(receiver))
		if err != nil || len(methods) != 0 {
			return nil
		}
		if single := g.awaited(node); single != nil {
			return single
		}
		return node
	}
	if !ok {
		return nil
	}
	if _, list := node.Expression.(*ast.ArrayLiteral); list {
		return nil
	}
	if known, ok := g.awaitedValues[node]; ok {
		return known
	}
	restore := g.withoutValueContext()
	operand, err := g.inferType(node.Expression)
	restore()
	if err != nil {
		return nil
	}
	method := ""
	var single ast.Expression
	switch {
	case operand.kind == kindFuture:
		method = "value"
	case operand.kind == kindChannel:
		method = "receive"
	default:
		commit, err := g.protocolMethod(operand, "Awaitable", "commit", nil, node)
		if err == nil && commit != nil {
			single = ast.NewAwaitExpression(ast.Arr(node.Expression))
		}
	}
	if method != "" {
		member := ast.Member(node.Expression, method)
		ast.SetSpan(member, node.Span())
		single = ast.NewFunctionCall(member, nil, nil, false)
	}
	if single != nil {
		ast.SetSpan(single, node.Span())
	}
	if g.awaitedValues == nil {
		g.awaitedValues = map[*ast.AwaitExpression]ast.Expression{}
	}
	g.awaitedValues[node] = single
	return single
}
