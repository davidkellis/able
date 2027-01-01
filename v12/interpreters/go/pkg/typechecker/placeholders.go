package typechecker

import (
	"fmt"
	"slices"

	"able/interpreter-go/pkg/ast"
)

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
	if c.placeholderOwned(expr) {
		return placeholderPlan{}, false
	}
	if literal, ok := expr.(*ast.StructLiteral); ok && c.literalBoundsPlaceholders(literal, nil) {
		return placeholderPlan{}, false
	}
	c.markPlaceholderKeys(env, expr)
	if c.functionPositions[expr] {
		c.boundNestedPlaceholders(env, expr, nil)
		arity, ok, err := ast.PlaceholderFunctionArity(expr)
		return placeholderPlan{paramCount: arity}, ok && err == nil
	}
	call, isCall := expr.(*ast.FunctionCall)
	// Keep the record of a call on a placeholder receiver (`@.filter(@ > 2)`).
	if isCall && call != nil && call.PlaceholderCallableArgs != nil && !ast.HasVisiblePlaceholder(call.Callee) {
		call.PlaceholderCallableArgs = nil
	}
	plan, ok := placeholderFunctionPlan(expr)
	if !isCall || call == nil || ast.HasVisiblePlaceholder(call.Callee) || !ok && !slices.ContainsFunc(call.Arguments, ast.ContainsPlaceholder) {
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
		if !ast.ContainsPlaceholder(arg) || !argumentExpectsFunction(callee, len(call.Arguments), index) &&
			!c.literalBoundsPlaceholders(arg, argumentParameter(callee, index)) {
			continue
		}
		if marks == nil {
			marks = make([]bool, len(call.Arguments))
		}
		marks[index] = true
		if argumentExpectsFunction(callee, len(call.Arguments), index) {
			c.expectsFunction(arg)
		}
	}
	call.PlaceholderCallableArgs = marks
	return marks != nil
}

// markPlaceholderKeys records the indexes in expr that are lambdas of their
// own, because the value they index takes a function: `table[@ * 2]!!`.
func (c *Checker) markPlaceholderKeys(env *Environment, expr ast.Expression) {
	if !ast.ContainsPlaceholder(expr) {
		return
	}
	ast.Walk(expr, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.LambdaExpression, *ast.IteratorLiteral, *ast.SpawnExpression, *ast.AwaitExpression, *ast.FunctionDefinition:
			return false
		case *ast.IndexExpression:
			c.markPlaceholderKey(env, n)
			return !n.PlaceholderCallableKey
		}
		return true
	})
}

func (c *Checker) markPlaceholderKey(env *Environment, expr *ast.IndexExpression) {
	if !ast.ContainsPlaceholder(expr.Index) || ast.ContainsPlaceholder(expr.Object) && !c.placeholderOwned(expr.Object) {
		return
	}
	_, object := c.checkExpression(env, expr.Object)
	c.markPlaceholderKeyOf(expr, object)
}

func (c *Checker) markPlaceholderKeyOf(expr *ast.IndexExpression, object Type) {
	if object == nil || isUnknownType(object) {
		return // `@[@ > 1]`: the check of the body knows the type of `@`
	}
	expr.PlaceholderCallableKey = ast.ContainsPlaceholder(expr.Index) && isFunctionParameterType(c.indexKeyContext(object))
	if expr.PlaceholderCallableKey {
		c.expectsFunction(expr.Index)
	}
}

// expectsFunction notes that the position of expr expects a function.
func (c *Checker) expectsFunction(expr ast.Expression) {
	c.functionPositions[expr] = true
}

// boundNestedPlaceholders walks expr, which stands where a function is
// expected, and records the arguments of its calls that are lambdas of their
// own (`@.filter(@ > 2).len()`). own gets the other placeholders, a receiver's
// before those of the arguments, which depend on its type.
func (c *Checker) boundNestedPlaceholders(env *Environment, expr ast.Node, own func(*ast.PlaceholderExpression)) {
	ast.Walk(expr, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.LambdaExpression, *ast.IteratorLiteral, *ast.SpawnExpression, *ast.AwaitExpression, *ast.FunctionDefinition:
			return false
		case *ast.BinaryExpression:
			return n.Operator != "|>" && n.Operator != "|>>"
		case *ast.PlaceholderExpression:
			if own != nil {
				own(n)
			}
		case *ast.IndexExpression:
			c.boundNestedPlaceholders(env, n.Object, own)
			c.markPlaceholderKey(env, n)
			if !n.PlaceholderCallableKey {
				c.boundNestedPlaceholders(env, n.Index, own)
			}
			return false
		case *ast.FunctionCall:
			if n == nil {
				return false
			}
			c.boundNestedPlaceholders(env, n.Callee, own)
			n.PlaceholderCallableArgs = nil
			holds := slices.ContainsFunc(n.Arguments, ast.ContainsPlaceholder)
			if holds && (own != nil || !ast.ContainsPlaceholder(n.Callee)) {
				c.markPlaceholderCallableArguments(env, n)
			}
			for i, arg := range n.Arguments {
				if !n.PlaceholderCallableArgument(i) {
					c.boundNestedPlaceholders(env, arg, own)
				}
			}
			return false
		}
		return true
	})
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
		if ast.ContainsPlaceholder(callee.Object) {
			c.keepReceiverCheck(env, callee.Object)
		}
		_, typ := c.checkMemberCallTarget(env, callee, call)
		if selection, ok := c.methodSelections[callee]; ok && len(selection.Overloads) > 1 {
			return FunctionOverloadType{Overloads: selection.Overloads}
		}
		return typ
	}
	return UnknownType{}
}

// literalBoundsPlaceholders reports an array or struct literal all of whose
// placeholders sit in elements or fields that expect a function: each of those
// is its own lambda (spec 7.6.3), so the literal is an ordinary value.
func (c *Checker) literalBoundsPlaceholders(expr ast.Expression, expected Type) bool {
	bounded := func(value ast.Expression, want Type) bool {
		return !ast.ContainsPlaceholder(value) || want != nil && isFunctionParameterType(want) ||
			c.literalBoundsPlaceholders(value, want)
	}
	switch literal := expr.(type) {
	case *ast.ArrayLiteral:
		if expected == nil {
			return false
		}
		element, ok := arrayElementType(expected)
		if !ok {
			return false
		}
		for _, value := range literal.Elements {
			if !bounded(value, element) {
				return false
			}
		}
		return true
	case *ast.StructLiteral:
		if literal.StructType == nil || len(literal.FunctionalUpdateSources) != 0 {
			return false
		}
		info, ok := c.lookupStructType(literal.StructType.Name)
		if !ok {
			return false
		}
		arguments := map[string]Type{}
		if expected != nil {
			for i, argument := range c.expectedLiteralArguments(info, expected) {
				if i < len(info.TypeParams) && argument != nil {
					arguments[info.TypeParams[i].Name] = argument
				}
			}
		}
		for i, field := range literal.Fields {
			if field == nil {
				continue
			}
			var want Type
			if field.Name != nil {
				want = info.Fields[field.Name.Name]
			} else if i < len(info.Positional) {
				want = info.Positional[i]
			}
			if want != nil && len(arguments) != 0 {
				want = substituteType(want, arguments)
			}
			if !bounded(field.Value, want) {
				return false
			}
		}
		return true
	}
	return false
}

// argumentParameter is the parameter type of a callee without overloads.
func argumentParameter(callee Type, index int) Type {
	if fn, ok := callee.(FunctionType); ok && index < len(fn.Params) {
		return fn.Params[index]
	}
	return nil
}

// argumentExpectsFunction reports a parameter at index that is a function or
// has the bound Apply. An
// overloaded callee supplies it only when every candidate of this arity has
// the same parameter type there (spec 7.7).
func argumentExpectsFunction(callee Type, args, index int) bool {
	switch fn := callee.(type) {
	case FunctionType:
		return index < len(fn.Params) && (isFunctionParameterType(fn.Params[index]) || applyObligation(fn, index) >= 0)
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
// type, and its body is checked against it.
func (c *Checker) checkPlaceholderArgument(env *Environment, arg ast.Expression, expected Type) ([]Diagnostic, Type) {
	diags, typ := c.checkExpression(env, arg)
	want, ok := callableContext(expected)
	if !ok {
		return diags, typ
	}
	if got, isFunction := typ.(FunctionType); isFunction && len(got.Params) == len(want.Params) {
		bodyDiags, want := c.checkPlaceholderBody(env, arg, want)
		diags = append(diags, bodyDiags...)
		c.infer.set(arg, want)
		return diags, want
	} else if isFunction && len(want.Params) != len(got.Params) {
		diags = append(diags, Diagnostic{
			Message: fmt.Sprintf("typechecker: this placeholder function takes %s, but %s is expected (spec 7.6.3)", argumentCount(len(got.Params)), typeName(want)),
			Node:    arg,
		})
		return diags, want
	}
	return diags, typ
}

// placeholderCallNote explains an operand like `f(@)` where no function is
// expected: the call is then a function by itself.
func placeholderCallNote(operand ast.Expression) string {
	call, ok := operand.(*ast.FunctionCall)
	if !ok {
		return ""
	}
	if _, lambda := placeholderFunctionPlan(call); !lambda {
		return ""
	}
	return ": no function is expected here, so the call with `@` is a function by itself (spec 7.6.3); write a lambda, `{ x => ... }`, for more than the call"
}

func argumentCount(n int) string {
	if n == 1 {
		return "1 argument"
	}
	return fmt.Sprintf("%d arguments", n)
}

func isFunctionParameterType(t Type) bool {
	for {
		alias, ok := t.(AliasType)
		if !ok {
			break
		}
		t = alias.Target
	}
	_, ok := callableContext(t)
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

// checkPlaceholderUsingApplied checks a partial application with a `using`
// clause that is called where it stands (`cat |> announce(@) using Loud`): the
// arguments give its placeholders their types.
func (c *Checker) checkPlaceholderUsingApplied(env *Environment, call, partial *ast.FunctionCall) ([]Diagnostic, Type) {
	var diags []Diagnostic
	want := FunctionType{Params: make([]Type, len(call.Arguments)), Return: UnknownType{}}
	for i, arg := range call.Arguments {
		argDiags, typ := c.checkExpression(env, arg)
		diags = append(diags, argDiags...)
		want.Params[i] = typ
	}
	partialDiags, typ := c.checkPlaceholderArgument(env, partial, want)
	diags = append(diags, partialDiags...)
	if fn, ok := typ.(FunctionType); ok {
		return diags, fn.Return
	}
	return diags, UnknownType{}
}

// placeholderConditionDiagnostics rejects `if @ > 2 { ... }` outside a
// placeholder lambda: the condition would be a function, not a test, and an
// `if` does not become the body of one.
func placeholderConditionDiagnostics(expr *ast.IfExpression) []Diagnostic {
	conditions := []ast.Expression{expr.IfCondition}
	for _, clause := range expr.ElseIfClauses {
		if clause != nil {
			conditions = append(conditions, clause.Condition)
		}
	}
	for _, condition := range conditions {
		if ast.HasVisiblePlaceholder(condition) {
			return []Diagnostic{{
				Message: "typechecker: a placeholder in an `if` condition does not make the `if` a function; write a lambda, `{ x => if ... { ... } }` (spec 7.6.3)",
				Node:    condition,
			}}
		}
	}
	return nil
}

// placeholderLoopDiagnostics does so for the condition or the sequence of a
// loop.
func (c *Checker) placeholderLoopDiagnostics(part ast.Expression, loop, shape string) []Diagnostic {
	if c.placeholderOwned(part) || !ast.HasVisiblePlaceholder(part) {
		return nil
	}
	return []Diagnostic{{
		Message: fmt.Sprintf("typechecker: a placeholder in the head of a `%s` does not make the loop a function; write a lambda, `{ x => %s }` (spec 7.6.3)", loop, shape),
		Node:    part,
	}}
}

func expressionContainsPlaceholder(expr ast.Expression) bool {
	return ast.ContainsPlaceholder(expr)
}

// checkPlaceholderCallArity rejects a partial application that supplies more
// arguments than its callee accepts. The body's types are unknown here, but no
// argument of the lambda can make such a call valid.
func (c *Checker) checkPlaceholderCallArity(env *Environment, call *ast.FunctionCall) []Diagnostic {
	if expressionContainsPlaceholder(call.Callee) {
		return nil
	}
	accepts := -1
	switch callee := c.placeholderCalleeType(env, call).(type) {
	case FunctionType:
		if isUnknownFunctionSignature(callee) {
			return nil
		}
		accepts = len(callee.Params)
	case FunctionOverloadType:
		for _, overload := range callee.Overloads {
			accepts = max(accepts, len(overload.Params))
		}
	default:
		if shape := builtinShape(callee); shape != "" && !c.mayImplementInterface(callee, "Apply") {
			return []Diagnostic{{
				Message: fmt.Sprintf("typechecker: cannot call a value of type %s: it is no function and has no method `apply`", typeName(callee)),
				Node:    call.Callee,
			}}
		}
	}
	if accepts < 0 || len(call.Arguments) <= accepts {
		return nil
	}
	return []Diagnostic{c.tooManyArguments(call, accepts, len(call.Arguments))}
}
