package typechecker

import (
	"fmt"
	"slices"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// Open values: `[]`, `#{}`, a struct literal or a generic call whose type
// arguments nothing where it stands determines (spec 4.1.6, 6.1.7-6.1.9). Each
// is noted when it is checked without a context that settles it. When its
// function has been checked, it is followed outward through the expressions
// that pass it on (branches, elements, fields, generic calls) while their types
// stay open too. It is an error only where the value ends in a place known to
// say nothing about its type: a receiver, an iterable, a comparison with
// another open value, a dropped statement and the like. A place that is not
// listed here reports nothing, so a gap costs a message, never a valid program.
// A declaration `name := value` waits for later uses (later_use_inference.go).

// noteOpenValue remembers expr if its type is still open.
func (c *Checker) noteOpenValue(expr ast.Expression, typ Type) {
	if c.typeUndetermined(typ) {
		c.openValues = append(c.openValues, expr)
	}
}

// noteOpenCall remembers a call that leaves type arguments of its result open,
// though the types of its arguments are known.
func (c *Checker) noteOpenCall(call *ast.FunctionCall, result Type) {
	if result == nil || isUnknownType(result) {
		return // a dynamic value
	}
	if _, function := result.(FunctionType); function {
		if c.openPartial(call) {
			c.openValues = append(c.openValues, call)
		}
		return
	}
	if c.typeUndetermined(result) && c.undeterminedConstructor(call) && c.ownParameterOpen(call, result) || c.openNilArgument(call) {
		c.openValues = append(c.openValues, call)
	}
}

// openNilArgument reports a call of `fn take<T>(x: ?T)` that passes nil alone,
// or of a function whose types do not mention T: nothing binds T, whether or
// not the result mentions it.
func (c *Checker) openNilArgument(call *ast.FunctionCall) bool {
	if c.openPartial(call) {
		return true
	}
	if c.undeterminableParameter(call) != "" {
		return true
	}
	callee, _ := c.infer.get(call.Callee)
	fn, ok := callee.(FunctionType)
	if !ok || len(fn.TypeParams) == 0 {
		return false
	}
	omitted := len(call.Arguments) == len(fn.Params)-1 && hasOptionalLastParam(fn.Params)
	if len(call.Arguments) != len(fn.Params) && !omitted {
		return false
	}
	if _, name := call.Callee.(*ast.Identifier); name && fn.Definition != nil {
		for i, param := range fn.Definition.GenericParams {
			if param == nil || param.Name == nil || i < len(call.TypeArguments) && !isWildcard(call.TypeArguments[i]) {
				continue
			}
			if name := map[string]bool{param.Name.Name: true}; !typeMentionsParameters(fn, name) && c.ownParameterOpen(call, TypeParameterType{ParameterName: param.Name.Name}) {
				return true // `fn size<T>() -> i64`: no argument or result ever says what T is
			}
		}
	}
	bound := map[string]Type{}
	null := omitted // which passes nil
	for i, arg := range call.Arguments {
		typ, known := c.infer.get(arg)
		if !known || containsUnknownType(typ) || c.typeUndetermined(typ) {
			return false
		}
		null = null || isNilType(typ)
		_ = c.inferTypeArguments(fn.Params[i], typ, bound, arg, i)
	}
	if !null || len(call.TypeArguments) != 0 && !slices.ContainsFunc(call.TypeArguments, isWildcard) {
		return false
	}
	for _, param := range sourceCallTypeParameters(fn) {
		name := map[string]bool{param.Name: true}
		if bound[param.Name] == nil && !typeMentionsParameters(fn.Return, name) &&
			slices.ContainsFunc(fn.Params, func(typ Type) bool { return typeMentionsParameters(typ, name) }) && c.ownParameterOpen(call, TypeParameterType{ParameterName: param.Name}) {
			return true
		}
	}
	return false
}

// partialForExpected gives a partial application the types that a written
// function type says: U of `first: String -> i32 := choose(7)` for
// `fn choose<T, U>(first: T, second: U) -> T`.
func (c *Checker) partialForExpected(partial FunctionType, expected Type, own map[string]bool) FunctionType {
	want, ok := expected.(FunctionType)
	if !ok || len(want.Params) != len(partial.Params) || !typeMentionsParameters(partial, own) {
		return partial
	}
	found := map[string]Type{}
	for i, param := range partial.Params {
		_ = c.inferTypeArguments(param, want.Params[i], found, nil, -1)
	}
	_ = c.inferTypeArguments(partial.Return, want.Return, found, nil, -1)
	for name := range found {
		if !own[name] || c.typeParamInScope(name) {
			delete(found, name)
		}
	}
	return substituteFunctionType(partial, found)
}

// openPartial reports a call with fewer arguments than parameters that leaves
// a type parameter of the function open, as in `copy()` for `fn copy<T>(v: T)`:
// a function value has one type.
func (c *Checker) openPartial(call *ast.FunctionCall) bool {
	callee, _ := c.infer.get(call.Callee)
	fn, generic := callee.(FunctionType)
	result, _ := c.infer.get(call)
	rest, partial := result.(FunctionType)
	if !generic || !partial || len(fn.TypeParams) == 0 || len(rest.Params) != len(fn.Params)-len(call.Arguments) || len(rest.Params) == 0 {
		return false
	}
	for _, param := range fn.TypeParams {
		name := map[string]bool{param.Name: true}
		if param.Name == "" || !typeMentionsParameters(rest, name) {
			continue
		}
		if !slices.ContainsFunc(fn.Params[:len(call.Arguments)], func(typ Type) bool { return typeMentionsParameters(typ, name) }) && !c.typeParamInScope(param.Name) {
			return true
		}
	}
	return false
}

func isWildcard(arg ast.TypeExpression) bool {
	_, wildcard := arg.(*ast.WildcardTypeExpression)
	return wildcard
}

// ownParameterOpen excludes a call that leaves only a parameter of its
// receiver's type open, since the receiver is reported, and one whose bounds
// determine it: E of `fn held<T, E>(x: T) -> E where T: Holder E`.
func (c *Checker) ownParameterOpen(call *ast.FunctionCall, result Type) bool {
	callee, _ := c.infer.get(call.Callee)
	fn, ok := callee.(FunctionType)
	if !ok {
		return true
	}
	open := map[string]bool{}
	for _, param := range fn.TypeParams {
		open[param.Name] = true
	}
	_, constructor := constructorOwner(call)
	if _, member := call.Callee.(*ast.MemberAccessExpression); member && !constructor && fn.Definition != nil {
		open = map[string]bool{}
		for _, param := range fn.Definition.GenericParams {
			if param != nil && param.Name != nil {
				open[param.Name.Name] = true
			}
		}
	}
	for name := range open {
		if !typeMentionsParameters(result, map[string]bool{name: true}) {
			delete(open, name)
		}
	}
	bounded := func(constraints []Type) bool {
		return slices.ContainsFunc(constraints, func(bound Type) bool { return typeMentionsParameters(bound, open) })
	}
	return (len(open) != 0 || constructor) &&
		!slices.ContainsFunc(fn.TypeParams, func(param GenericParamSpec) bool { return bounded(param.Constraints) }) &&
		!slices.ContainsFunc(fn.Where, func(where WhereConstraintSpec) bool { return bounded(where.Constraints) })
}

// openValueDiagnostics reports the open values noted since mark in body, the
// body of a function with the given written and inferred result, or a
// statement of the package.
func (c *Checker) openValueDiagnostics(mark int, body ast.Node, result Type) []Diagnostic {
	noted := c.openValues[mark:]
	if len(noted) == 0 {
		return nil
	}
	flow := openValueFlow{c: c, parents: parentNodes(body), body: body, result: result}
	var diags []Diagnostic
	seen := map[ast.Node]bool{}
	for _, value := range noted {
		// Checking a value again with its context determines it.
		if typ, ok := c.infer.get(value); !ok || !c.typeUndetermined(typ) {
			if call, isCall := value.(*ast.FunctionCall); isCall && !seen[value] && c.openNilArgument(call) {
				seen[value] = true
				diags = append(diags, Diagnostic{Message: c.openValueMessage(value), Node: value})
			}
			continue
		}
		end, open := flow.end(value)
		if !open || end == nil || seen[end] || seen[value] {
			continue
		}
		seen[end], seen[value] = true, true
		diags = append(diags, Diagnostic{Message: c.openValueMessage(value), Node: value})
	}
	return diags
}

// openValueReaches reports that an open value noted since mark is the value of
// expr or a part of it that keeps the type of expr open.
func (c *Checker) openValueReaches(mark int, expr ast.Expression) bool {
	noted := c.openValues[mark:]
	if len(noted) == 0 {
		return false
	}
	if slices.Contains(noted, expr) {
		return true
	}
	flow := openValueFlow{c: c, parents: parentNodes(expr), body: expr}
	for _, value := range noted {
		if flow.parents[value] != nil && flow.reaches(value) {
			return true
		}
	}
	return false
}

func (c *Checker) openValueMessage(value ast.Expression) string {
	switch v := value.(type) {
	case *ast.ArrayLiteral:
		return "typechecker: cannot infer the element type of [] here; give it a name with a type first (xs: Array Type := []), or write Array.new<Type>()"
	case *ast.MapLiteral:
		return "typechecker: cannot infer the key and value types of #{} here; write them, as in #<Key, Value>{}"
	case *ast.StructLiteral:
		name := "it"
		if v.StructType != nil {
			name = v.StructType.Name
		}
		return fmt.Sprintf("typechecker: cannot infer the type arguments of %s here; write them, as in %s<Type> { ... }", name, name)
	case *ast.FunctionCall:
		if message, ok := c.undeterminableMessage(v); ok {
			return message
		}
		callee := calleeText(v.Callee)
		return fmt.Sprintf("typechecker: cannot infer %s of this call to %s; write it explicitly, as in %s<Type>(...)", c.openArgumentNames(v), callee, callee)
	}
	return "typechecker: cannot infer the type of this value; annotate it"
}

func (c *Checker) openArgumentNames(call *ast.FunctionCall) string {
	if name := c.undeterminableParameter(call); name != "" {
		return "type argument " + name
	}
	callee, _ := c.infer.get(call.Callee)
	if fn, ok := callee.(FunctionType); ok {
		for _, param := range sourceCallTypeParameters(fn) {
			name := map[string]bool{param.Name: true}
			if typeMentionsParameters(fn.Return, name) || slices.ContainsFunc(fn.Params, func(typ Type) bool { return typeMentionsParameters(typ, name) }) && len(sourceCallTypeParameters(fn)) == 1 || !typeMentionsParameters(fn, name) {
				return "type argument " + strings.TrimSuffix(param.Name, ownParameterMark)
			}
		}
	}
	return "the type arguments"
}

func calleeText(callee ast.Expression) string {
	switch v := callee.(type) {
	case *ast.Identifier:
		return v.Name
	case *ast.MemberAccessExpression:
		if member, ok := v.Member.(*ast.Identifier); ok {
			if owner, ok := v.Object.(*ast.Identifier); ok {
				return owner.Name + "." + member.Name
			}
			return member.Name
		}
	}
	return "it"
}

// openStructValue reports a literal of a generic struct that leaves a type
// argument open though the type of every field value is known.
func (c *Checker) openStructValue(expr *ast.StructLiteral, values []Type) bool {
	if len(expr.TypeArguments) != 0 || len(expr.FunctionalUpdateSources) != 0 {
		return false
	}
	return !slices.ContainsFunc(values, func(typ Type) bool { return containsUnknownType(typ) || c.typeUndetermined(typ) })
}

// withoutOpenDuplicates drops from types that meet the open ones that another
// completes: in `[[], [1]]` the first element is an `Array i32` too.
func (c *Checker) withoutOpenDuplicates(types []Type) []Type {
	var kept []Type
	for i, typ := range types {
		drop := false
		if typ != nil && !isUnknownType(typ) && !isTypeParameter(typ) && c.typeUndetermined(typ) {
			for j, other := range types {
				if i == j || other == nil || isUnknownType(other) || isTypeParameter(other) || !invariantTypeEquivalent(typ, other) {
					continue
				}
				if drop = j < i || !c.typeUndetermined(other); drop {
					break
				}
			}
		}
		if drop {
			if kept == nil {
				kept = slices.Clone(types[:i])
			}
		} else if kept != nil {
			kept = append(kept, typ)
		}
	}
	if kept == nil {
		return types
	}
	return kept
}

// openLambdaResult reports the type of a lambda whose result alone is open:
// `{ => [] }`.
func (c *Checker) openLambdaResult(typ Type) bool {
	fn, ok := typ.(FunctionType)
	return ok && len(fn.TypeParams) == 0 && !slices.ContainsFunc(fn.Params, c.typeUndetermined) && c.typeUndetermined(fn.Return)
}

func parentNodes(root ast.Node) map[ast.Node]ast.Node {
	parents := map[ast.Node]ast.Node{}
	var visit func(ast.Node)
	visit = func(node ast.Node) {
		var children []ast.Node
		ast.Walk(node, func(child ast.Node) bool {
			if child == node {
				return true
			}
			if _, known := parents[child]; !known && child != root {
				parents[child] = node
				children = append(children, child)
			}
			return false
		})
		for _, child := range children {
			if _, nested := child.(*ast.FunctionDefinition); !nested {
				visit(child)
			}
		}
	}
	visit(root)
	return parents
}

type openValueFlow struct {
	c       *Checker
	parents map[ast.Node]ast.Node
	body    ast.Node
	result  Type // of the function whose body it is
}

// verdict says what the parent of an open value does with it.
type verdict int

const (
	settles verdict = iota // determines the type, or it is not known that it does not
	passes                 // the parent's value contains it
	leaves                 // uses it and leaves its type open
)

// end follows value to the place that ends its way. It returns the last
// expression that contains it and whether that is left open there.
func (f openValueFlow) end(value ast.Node) (ast.Node, bool) {
	for node := value; ; {
		if node == f.body {
			return node, f.bodyLeavesOpen(node)
		}
		parent := f.outer(node)
		if parent == nil {
			return node, false
		}
		switch f.use(node, parent) {
		case settles:
			return node, false
		case leaves:
			return node, true
		}
		node = parent
	}
}

// outer is the parent of node, or for the value of a break the expression that
// the break leaves with it. A break in a nested function is not followed.
func (f openValueFlow) outer(node ast.Node) ast.Node {
	stmt, ok := f.parents[node].(*ast.BreakStatement)
	if !ok {
		return f.parents[node]
	}
	for outer := f.parents[stmt]; outer != nil; outer = f.parents[outer] {
		switch target := outer.(type) {
		case *ast.LambdaExpression, *ast.IteratorLiteral, *ast.SpawnExpression:
			return nil
		case *ast.WhileLoop, *ast.ForLoop:
			if stmt.Label == nil {
				return nil
			}
		case *ast.LoopExpression:
			if stmt.Label == nil {
				return target
			}
		case *ast.BreakpointExpression:
			if stmt.Label != nil && target.Label != nil && target.Label.Name == stmt.Label.Name {
				return target
			}
		}
	}
	return nil
}

func (f openValueFlow) reaches(value ast.Node) bool {
	for node := value; node != f.body; node = f.outer(node) {
		if parent := f.outer(node); parent == nil || f.use(node, parent) != passes {
			return false
		}
	}
	return true
}

// bodyLeavesOpen judges the result of the whole body: an omitted result type
// that is open, or a value that a void function drops.
func (f openValueFlow) bodyLeavesOpen(node ast.Node) bool {
	return f.result != nil && (isVoidType(f.result) || f.c.typeUndetermined(f.result))
}

// open reports that the checked type of node leaves type arguments open.
func (f openValueFlow) open(node ast.Node) bool {
	typ, ok := f.c.infer.get(node)
	return ok && f.c.typeUndetermined(typ)
}

// determined reports that the type of node is known and says more than nil.
func (f openValueFlow) determined(node ast.Node) bool {
	typ, ok := f.c.infer.get(node)
	return !ok || !f.c.typeUndetermined(typ) && !containsUnknownType(typ) && !isNilType(typ)
}

// passesIfOpen judges a parent whose type shows what became of the value. A
// type that is wholly unknown shows nothing.
func (f openValueFlow) passesIfOpen(parent ast.Node) verdict {
	if typ, _ := f.c.infer.get(parent); !isUnknownType(typ) && f.open(parent) {
		return passes
	}
	return settles
}

func (f openValueFlow) use(node, parent ast.Node) verdict {
	switch p := parent.(type) {
	case *ast.BlockExpression:
		if len(p.Body) == 0 || ast.Node(p.Body[len(p.Body)-1]) != node {
			return leaves
		}
		return passes
	case *ast.ArrayLiteral, *ast.MapLiteral, *ast.StructLiteral, *ast.SpawnExpression,
		*ast.PropagationExpression, *ast.UnwrapExpression:
		return f.passesIfOpen(parent)
	case *ast.StructFieldInitializer, *ast.MapLiteralEntry:
		return passes
	case *ast.LambdaExpression:
		if typ, _ := f.c.infer.get(p); p.ReturnType == nil && f.c.openLambdaResult(typ) {
			return passes
		}
	case *ast.ElseIfClause:
		if node == ast.Node(p.Condition) {
			return leaves
		}
		return passes
	case *ast.IfExpression:
		if node == ast.Node(p.IfCondition) {
			return leaves
		}
		return f.passesIfOpen(parent)
	case *ast.MatchClause:
		if node == ast.Node(p.Body) {
			return passes
		}
	case *ast.MatchExpression:
		if node != ast.Node(p.Subject) {
			return f.passesIfOpen(parent)
		}
		if !slices.ContainsFunc(p.Clauses, func(clause *ast.MatchClause) bool { return namesType(clause.Pattern) }) {
			return leaves
		}
	case *ast.LoopExpression:
		if node == ast.Node(p.Body) {
			return leaves
		}
		return f.passesIfOpen(parent)
	case *ast.RescueExpression, *ast.EnsureExpression, *ast.BreakpointExpression:
		return f.passesIfOpen(parent)
	case *ast.OrElseExpression:
		if node == ast.Node(p.Expression) {
			return leaves
		}
		return f.passesIfOpen(parent)
	case *ast.ForLoop:
		return leaves // the iterable, or the end of the body
	case *ast.WhileLoop, *ast.StringInterpolation:
		return leaves
	case *ast.TypeCastExpression:
		return leaves // a cast gives its operand no context (spec 6.1.1, 6.3.5)
	case *ast.IndexExpression:
		if node == ast.Node(p.Object) {
			if assignment, ok := f.parents[p].(*ast.AssignmentExpression); !ok || ast.Node(assignment.Left) != parent {
				return leaves
			}
		}
	case *ast.MemberAccessExpression:
		if node == ast.Node(p.Object) && !f.receiverSettled(p) {
			return leaves
		}
	case *ast.BinaryExpression:
		return f.comparison(node, p)
	case *ast.FunctionCall:
		return f.argument(node, p)
	case *ast.ReturnStatement:
		return f.returned(node)
	}
	return settles
}

// namesType reports a pattern that names a type its value may have.
func namesType(pattern ast.Pattern) bool {
	named := false
	ast.Walk(pattern, func(node ast.Node) bool {
		switch node.(type) {
		case *ast.TypedPattern, *ast.StructPattern:
			named = true
		}
		return !named
	})
	return named
}

// receiverSettled reports a method call whose arguments may say what the
// receiver holds: `[].push(3)`.
func (f openValueFlow) receiverSettled(member *ast.MemberAccessExpression) bool {
	call, ok := f.parents[member].(*ast.FunctionCall)
	if !ok || ast.Node(call.Callee) != ast.Node(member) {
		return false
	}
	return slices.ContainsFunc(call.Arguments, func(arg ast.Expression) bool { return f.determined(arg) })
}

func (f openValueFlow) comparison(node ast.Node, expr *ast.BinaryExpression) verdict {
	switch expr.Operator {
	case "|>":
		return f.piped(node, expr)
	case "==", "!=", "<", "<=", ">", ">=":
	default:
		return settles
	}
	other := ast.Node(expr.Left)
	if other == node {
		other = expr.Right
	}
	if f.determined(other) || other == ast.Node(expr.Left) && f.open(other) {
		return settles // or the other operand is reported
	}
	return leaves
}

// piped judges `value |> { x => ... }`: the lambda takes what comes.
func (f openValueFlow) piped(node ast.Node, expr *ast.BinaryExpression) verdict {
	lambda, ok := expr.Right.(*ast.LambdaExpression)
	if ok && ast.Node(expr.Left) == node && untypedLambdaParameters(lambda, 1) {
		return leaves
	}
	return settles
}

// argument judges an open value passed to a function. Only a parameter whose
// type mentions a type parameter of the callee leaves it open, unless another
// argument determines the same type parameter; so does one whose type is an
// interface without type arguments, which every value of the type may have.
func (f openValueFlow) argument(node ast.Node, call *ast.FunctionCall) verdict {
	index := slices.IndexFunc(call.Arguments, func(arg ast.Expression) bool { return ast.Node(arg) == node })
	callee, _ := f.c.infer.get(call.Callee)
	fn, ok := callee.(FunctionType)
	if index < 0 || !ok || index >= len(fn.Params) || fn.Params[index] == nil {
		return settles
	}
	if isUnknownType(fn.Params[index]) && f.builtin(call.Callee) {
		return leaves // print
	}
	names := map[string]bool{}
	bound := map[string]Type{}
	if typ, ok := f.c.infer.get(node); ok {
		_ = f.c.inferTypeArguments(fn.Params[index], f.c.withoutUnboundParameters(typ), bound, nil, index)
	}
	for _, param := range fn.TypeParams {
		if bound[param.Name] != nil && !f.c.typeUndetermined(bound[param.Name]) {
			continue
		}
		if typeMentionsParameters(fn.Params[index], map[string]bool{param.Name: true}) {
			names[param.Name] = true
		}
	}
	if len(names) == 0 {
		if iface, args, ok := interfaceFromType(fn.Params[index]); ok && len(args) == 0 && len(iface.TypeParams) == 0 {
			return leaves
		}
		return settles
	}
	for i, arg := range call.Arguments {
		typ, known := f.c.infer.get(arg)
		if i == index || i >= len(fn.Params) || !typeMentionsParameters(fn.Params[i], names) {
			continue
		}
		if !known || isUnknownType(typ) {
			return settles // a dynamic value
		}
		other := map[string]Type{}
		_ = f.c.inferTypeArguments(fn.Params[i], f.c.withoutUnboundParameters(typ), other, arg, i)
		for name := range names {
			if other[name] != nil && !containsUnknownType(other[name]) {
				return settles
			}
		}
	}
	if _, partial := f.resultType(call).(FunctionType); partial {
		return settles // an argument to come may determine it
	}
	if f.open(call) {
		return passes
	}
	if typeMentionsParameters(fn.Return, names) {
		return settles // the context determined the result
	}
	return leaves
}

// builtin reports a function of the language, whose parameter without a type
// takes any value.
func (f openValueFlow) builtin(callee ast.Expression) bool {
	name, ok := callee.(*ast.Identifier)
	if !ok {
		return false
	}
	typ, _ := f.c.infer.get(callee)
	declared, _ := f.c.global.Lookup(name.Name)
	used, isFunction := typ.(FunctionType)
	language, defined := declared.(FunctionType)
	return isFunction && defined && name.Name == "print" && used.Definition == nil && language.Definition == nil
}

func (f openValueFlow) resultType(call *ast.FunctionCall) Type {
	typ, _ := f.c.infer.get(call)
	return typ
}

// returned judges the operand of a `return` of the function itself.
func (f openValueFlow) returned(node ast.Node) verdict {
	for outer := f.parents[node]; outer != nil && outer != f.body; outer = f.parents[outer] {
		switch outer.(type) {
		case *ast.LambdaExpression, *ast.IteratorLiteral, *ast.SpawnExpression:
			return settles
		}
	}
	if f.bodyLeavesOpen(node) {
		return leaves
	}
	return settles
}
