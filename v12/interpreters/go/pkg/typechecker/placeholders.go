package typechecker

import "able/interpreter-go/pkg/ast"

type placeholderPlan struct {
	paramCount int
}

func placeholderFunctionPlan(expr ast.Expression) (placeholderPlan, bool) {
	arity, ok, err := ast.PlaceholderLambdaArity(expr)
	if err != nil || !ok {
		return placeholderPlan{}, false
	}
	return placeholderPlan{paramCount: arity}, true
}

// placeholderLambdaPlan decides whether expr is a placeholder lambda (spec
// 7.6.3). For a call it first records which arguments expect a function: each
// such argument is its own lambda (`xs.filter(@ > 4)`), so a call whose
// placeholders all sit in those arguments is an ordinary call. The record on
// the call is what the Go runtimes follow.
func (c *Checker) placeholderLambdaPlan(env *Environment, expr ast.Expression) (placeholderPlan, bool) {
	call, isCall := expr.(*ast.FunctionCall)
	if isCall && call != nil && call.PlaceholderCallableArgs != nil {
		call.PlaceholderCallableArgs = nil
	}
	plan, ok := placeholderFunctionPlan(expr)
	if !ok || !isCall || call == nil || ast.ContainsPlaceholder(call.Callee) {
		return plan, ok
	}
	if !c.markPlaceholderCallableArguments(env, call) {
		return plan, ok
	}
	return placeholderFunctionPlan(expr)
}

func (c *Checker) markPlaceholderCallableArguments(env *Environment, call *ast.FunctionCall) bool {
	callee := c.placeholderCalleeType(env, call)
	var marks []bool
	for index, arg := range call.Arguments {
		if !ast.ContainsPlaceholder(arg) || !argumentExpectsFunction(callee, len(call.Arguments), index) {
			continue
		}
		if marks == nil {
			marks = make([]bool, len(call.Arguments))
		}
		marks[index] = true
	}
	call.PlaceholderCallableArgs = marks
	return marks != nil
}

// placeholderCalleeType resolves a call's callee before its arguments are
// checked. Diagnostics are dropped: the call or the lambda body checks the
// callee again.
func (c *Checker) placeholderCalleeType(env *Environment, call *ast.FunctionCall) Type {
	switch callee := call.Callee.(type) {
	case *ast.Identifier:
		if typ, ok := env.Lookup(callee.Name); ok {
			return typ
		}
	case *ast.MemberAccessExpression:
		_, typ := c.checkMemberCallTarget(env, callee)
		if selection, ok := c.methodSelections[callee]; ok && len(selection.Overloads) > 1 {
			return FunctionOverloadType{Overloads: selection.Overloads}
		}
		return typ
	}
	return UnknownType{}
}

// argumentExpectsFunction reports a function-typed parameter at index. An
// overloaded callee supplies it only when every candidate of this arity has
// the same parameter type there (spec 7.7).
func argumentExpectsFunction(callee Type, args, index int) bool {
	switch fn := callee.(type) {
	case FunctionType:
		return index < len(fn.Params) && isFunctionParameterType(fn.Params[index])
	case FunctionOverloadType:
		var agreed Type
		for _, overload := range fn.Overloads {
			if !overloadArityAccepts(overload, args) {
				continue
			}
			if index >= len(overload.Params) || !isFunctionParameterType(overload.Params[index]) {
				return false
			}
			if agreed == nil {
				agreed = overload.Params[index]
			} else if !typesEquivalentForSignature(agreed, overload.Params[index]) {
				return false
			}
		}
		return agreed != nil
	}
	return false
}

// checkPlaceholderArgument types an argument that is its own placeholder
// lambda. With a known expected function type of the same arity (for an
// overloaded callee, the type every candidate agrees on) the lambda takes that
// type, as its body is not checked separately.
func (c *Checker) checkPlaceholderArgument(env *Environment, arg ast.Expression, expected Type) ([]Diagnostic, Type) {
	diags, typ := c.checkExpression(env, arg)
	want, ok := expected.(FunctionType)
	if !ok {
		return diags, typ
	}
	if got, isFunction := typ.(FunctionType); isFunction && len(got.Params) == len(want.Params) {
		c.infer.set(arg, want)
		return diags, want
	}
	return diags, typ
}

func isFunctionParameterType(t Type) bool {
	for {
		alias, ok := t.(AliasType)
		if !ok {
			break
		}
		t = alias.Target
	}
	_, ok := t.(FunctionType)
	return ok
}

// placeholderArgumentsOnly reports a call whose placeholders are whole
// arguments, so the call itself can be checked with them unknown.
func placeholderArgumentsOnly(call *ast.FunctionCall) bool {
	if expressionContainsPlaceholder(call.Callee) {
		return false
	}
	for _, arg := range call.Arguments {
		if _, bare := arg.(*ast.PlaceholderExpression); !bare && expressionContainsPlaceholder(arg) {
			return false
		}
	}
	return true
}

func (c *Checker) checkPlaceholderUsingCall(env *Environment, call *ast.FunctionCall) []Diagnostic {
	previous := c.placeholderArguments
	c.placeholderArguments = make(map[*ast.PlaceholderExpression]bool, len(call.Arguments))
	for key := range previous {
		c.placeholderArguments[key] = true
	}
	for _, arg := range call.Arguments {
		if placeholder, ok := arg.(*ast.PlaceholderExpression); ok {
			c.placeholderArguments[placeholder] = true
		}
	}
	defer func() { c.placeholderArguments = previous }()
	diags, _ := c.checkFunctionCallExpression(env, call)
	return diags
}

func expressionContainsPlaceholder(expr ast.Expression) bool {
	return ast.ContainsPlaceholder(expr)
}
