package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// Placeholder calls of generic functions and methods take their parameter
// types from the other arguments, as a partial application does (spec 7.5).

func (g *gen) placeholderGenericFunctionType(id *ast.Identifier, call *ast.FunctionCall) ([]valType, valType, bool, error) {
	group := functionGroup(g.fns[id.Name], g.generics[id.Name])
	if len(group) != 1 || !group[0].generic || len(group[0].fn.Params) != len(call.Arguments) {
		return nil, valType{}, false, nil
	}
	params, err := g.partialFunctionParameters(group[0], call.Arguments, call.TypeArguments)
	return g.placeholderCallResult(call, params, err)
}

func (g *gen) genericMethodPlaceholderParameters(receiver valType, name string, call *ast.FunctionCall) ([]valType, bool, error) {
	var selected []valType
	found := false
	for _, method := range methodTargetsNamed(name) {
		if method.static || !g.methodSetVisible(method) || len(method.fn.Params) != len(call.Arguments)+1 {
			continue
		}
		receiver, bound, matches := g.receiverView(method, receiver, name)
		if !matches {
			continue
		}
		params, err := g.partialMethodParameters(method, receiver, bound, call.Arguments, call.TypeArguments)
		if err != nil {
			continue
		}
		if found && !sameParameterTypes(selected, params) {
			return nil, false, nil
		}
		selected, found = params, true
	}
	return selected, found, nil
}

func (g *gen) staticPlaceholderParameters(mem *ast.MemberAccessExpression, call *ast.FunctionCall) ([]valType, bool, error) {
	owner, named := mem.Object.(*ast.Identifier)
	if !named || g.aliases[owner.Name] != nil {
		return nil, false, nil
	}
	if bound, exists := g.lookupBinding(owner.Name); exists && bound.typ.kind != kindDefinition {
		return nil, false, nil
	}
	params, found, err := g.staticCallableParameters(mem, call.Arguments, call.TypeArguments)
	if err != nil || !found || len(params) != len(call.Arguments) {
		return nil, false, err
	}
	return params, true, nil
}

// placeholderCallResult infers the call's result with each whole-argument
// placeholder bound to its parameter type.
func (g *gen) placeholderCallResult(call *ast.FunctionCall, params []valType, err error) ([]valType, valType, bool, error) {
	if err != nil {
		return nil, valType{}, false, err
	}
	if len(params) != len(call.Arguments) {
		return nil, valType{}, false, nil
	}
	saved := g.overlay
	defer func() { g.overlay = saved }()
	args := make([]ast.Expression, len(call.Arguments))
	for i, arg := range call.Arguments {
		args[i] = arg
		if _, placeholder := arg.(*ast.PlaceholderExpression); placeholder {
			name := fmt.Sprintf("$placeholder_probe_%d", i)
			g.overlay = g.withOverlay(name, binding{typ: params[i]})
			args[i] = ast.ID(name)
		} else if containsPlaceholder(arg) {
			return nil, valType{}, false, nil
		}
	}
	probe := ast.NewFunctionCall(call.Callee, args, call.TypeArguments, call.IsTrailingLambda)
	ast.SetSpan(probe, call.Span())
	ret, err := g.inferType(probe)
	if err != nil {
		return nil, valType{}, false, err
	}
	return params, ret, true, nil
}
