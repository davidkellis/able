package typechecker

import "able/interpreter-go/pkg/ast"

// A function literal passed as an `F` with the bound `F: Apply A R` is called
// with an A, which the other arguments give (`twice({ x => x + 1 }, 3)` and
// `twice(@ + 1, 3)`).

// boundCallback reports such an argument whose parameter has no written type.
func boundCallback(fn FunctionType, call *ast.FunctionCall) bool {
	for i, arg := range call.Arguments {
		if applyBound(fn, i, arg) >= 0 {
			return true
		}
	}
	return false
}

// applyBound is the index of the obligation that bounds the parameter by Apply,
// or -1.
func applyBound(fn FunctionType, index int, arg ast.Expression) int {
	if lambda, ok := arg.(*ast.LambdaExpression); ok {
		if len(lambda.Params) != 1 || lambda.Params[0] == nil || lambda.Params[0].ParamType != nil {
			return -1
		}
	} else if !ast.ContainsPlaceholder(arg) {
		return -1
	}
	return applyObligation(fn, index)
}

// applyObligation is applyBound for any argument. Such a parameter expects a
// function (spec 7.6.3).
func applyObligation(fn FunctionType, index int) int {
	if index >= len(fn.Params) {
		return -1
	}
	param, ok := fn.Params[index].(TypeParameterType)
	if !ok {
		return -1
	}
	for i, obligation := range fn.Obligations {
		if obligation.TypeParam != param.ParameterName {
			continue
		}
		if iface, args, ok := interfaceFromType(obligation.Constraint); ok && iface.InterfaceName == "Apply" && len(args) == 2 {
			return i
		}
	}
	return -1
}

// boundCallbacks is the instance of fn in which these parameters are functions.
func (c *Checker) boundCallbacks(fn, inst FunctionType, call *ast.FunctionCall) FunctionType {
	copied := false
	for i, arg := range call.Arguments {
		bound := applyBound(fn, i, arg)
		if bound < 0 || bound >= len(inst.Obligations) || i >= len(inst.Params) {
			continue
		}
		_, args, ok := interfaceFromType(inst.Obligations[bound].Constraint)
		if !ok || len(args) != 2 {
			continue
		}
		if !copied {
			inst.Params, copied = append([]Type(nil), inst.Params...), true
		}
		inst.Params[i] = FunctionType{Params: args[:1], Return: args[1]}
	}
	return inst
}
