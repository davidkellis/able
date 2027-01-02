package typechecker

import "able/interpreter-go/pkg/ast"

// lambdaContext is the function type that a union, option or result gives a
// function literal: that of its only member that takes as many arguments
// (`String | (i32 -> i32)`, `?(A -> B)`).
func (c *Checker) lambdaContext(lambda *ast.LambdaExpression, expected Type) (FunctionType, bool) {
	if callable, ok := callableContext(expected); ok {
		return callable, true
	}
	var found FunctionType
	count := 0
	members, _ := flatUnionMembers(expected, 0)
	for _, member := range members {
		if callable, ok := callableContext(member); ok {
			if len(members) == 2 || len(callable.Params) == len(lambda.Params) {
				found = callable
				count++
			}
		}
	}
	return found, count == 1
}

// adoptFunctionSiblings types the function literals without types among the
// elements of a literal from an element whose type is known, as
// adoptUntypedSiblings does for numbers: `[{ x: i32 => x + 1 }, { x => x * 2 }]`.
func (c *Checker) adoptFunctionSiblings(env *Environment, exprs []ast.Expression, types []Type) []Diagnostic {
	var diags []Diagnostic
	for i, expr := range exprs {
		lambda, ok := expr.(*ast.LambdaExpression)
		if !ok || i >= len(types) || untypedParameter(lambda, types[i]) == nil {
			continue
		}
		var known *FunctionType
		agree := true
		for _, typ := range types {
			fn, ok := typ.(FunctionType)
			if !ok || len(fn.Params) != len(lambda.Params) || unknownAmong(fn.Params) {
				continue
			}
			for j := range fn.Params {
				agree = agree && (known == nil || sameType(known.Params[j], fn.Params[j]))
			}
			known = &fn
		}
		if known == nil || !agree {
			continue
		}
		issues, typ := c.checkLambdaExpressionWithExpectedType(env, lambda, &FunctionType{Params: known.Params, Return: UnknownType{}})
		diags = append(diags, issues...)
		types[i] = typ
		c.infer.set(lambda, typ)
		c.noteLambdaParameters(lambda, known.Params)
	}
	return diags
}

// noteLambdaParameters tells the compiler the types found for the parameters of
// a function literal.
func (c *Checker) noteLambdaParameters(lambda *ast.LambdaExpression, types []Type) {
	for i, param := range lambda.Params {
		if param.ParamType == nil && i < len(types) {
			c.noteLambdaParameter(param, types[i])
		}
	}
}

func (c *Checker) noteLambdaParameter(param *ast.FunctionParameter, typ Type) {
	if name, ok := param.Name.(*ast.Identifier); ok {
		c.literalTypes[name] = LiteralType{File: c.nodeOrigins[name], Type: typ}
	}
}
