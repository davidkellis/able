package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

func (g *gen) emitPlaceholder(expr ast.Expression) (valType, bool, error) {
	lambda, ok, err := g.placeholderLambda(expr)
	if !ok || err != nil {
		return valType{}, ok, err
	}
	typ, err := g.emitLambda(lambda)
	return typ, true, err
}

func (g *gen) placeholderType(expr ast.Expression) (valType, bool, error) {
	lambda, ok, err := g.placeholderLambda(expr)
	if !ok || err != nil {
		return valType{}, ok, err
	}
	typ, err := g.lambdaType(lambda)
	return typ, true, err
}

func (g *gen) placeholderLambda(expr ast.Expression) (*ast.LambdaExpression, bool, error) {
	if !g.ownsPlaceholder(expr) {
		return nil, false, nil
	}
	if callable, ok := g.applyContext(g.hint); ok && g.hinted {
		saved := g.hint
		g.hint = callable
		defer func() { g.hint = saved }()
	}
	original := expr
	var err error
	expr, err = g.bindNestedPlaceholderArguments(expr, g.placeholderRootContext())
	if err != nil {
		return nil, true, err
	}
	arity, err := placeholderArity(expr)
	if err != nil {
		return nil, true, g.fail(expr, "%v", err)
	}
	if (!g.hinted || g.hint.kind != kindFunc) && (truthyPlaceholder(expr) || callWithUsing(expr) && !g.inDynamicRealm() || g.openPlaceholder) {
		return genericPlaceholder(original, expr, arity), true, nil
	}
	types := make([]valType, arity)
	var ret valType
	if g.hinted && g.hint.kind == kindFunc {
		shape, found := knownFunctionShape(g.hint)
		if !found || len(shape.params) != arity {
			return nil, true, g.fail(expr, "this placeholder function takes %d arguments, but the expected function takes a different number", arity)
		}
		copy(types, shape.params)
		ret = shape.ret
	} else {
		ret, err = g.constrainPlaceholder(expr, valType{}, types)
		if call, ok := expr.(*ast.FunctionCall); ok && err == nil && callWithUsing(call) && passesPlaceholderTo(call, types, holdsInterface) {
			return nil, true, g.fail(call.Using[0], "%s is not used by this call: the type of `@` is not known here; write a lambda whose parameter has a type, like `{ x: Cat => announce(x) using Loud }`", call.Using[0].Name)
		}
		if err != nil || placeholderTypesOpen(types) {
			// Without an expected function type, parameters the body does not
			// pin down stay generic and are specialized at each typed use.
			return genericPlaceholder(original, expr, arity), true, nil
		}
	}
	if err != nil {
		return nil, true, err
	}
	params := make([]*ast.FunctionParameter, arity)
	for i, typ := range types {
		if typ.kind == 0 {
			return nil, true, g.fail(expr, "cannot infer the type of @%d", i+1)
		}
		typeExpr, ok := typeExprOf(typ)
		if !ok {
			return nil, true, g.fail(expr, "this placeholder type is not lowered yet")
		}
		params[i] = ast.NewFunctionParameter(ast.NewIdentifier(fmt.Sprintf("ph%d", i+1)), typeExpr)
	}
	retExpr, ok := typeExprOf(ret)
	if !ok {
		return nil, true, g.fail(expr, "this placeholder result is not lowered yet")
	}
	body := rewritePlaceholder(expr)
	return ast.NewLambdaExpression(params, body, retExpr, nil, nil, true), true, nil
}

func typeExprOf(typ valType) (ast.TypeExpression, bool) {
	if dictionarySpecKey(typ) != "" {
		return resolvedTypeExpression(typ)
	}
	switch typ.kind {
	case kindVoid, kindUnit:
		return ast.Ty("void"), true
	case kindNil:
		return ast.Ty("nil"), true
	case kindFloat:
		return ast.Ty("f32"), true
	case kindDouble:
		return ast.Ty("f64"), true
	case kindLong:
		return ast.Ty(typ.integerName()), true
	case kindBool:
		return ast.Ty("bool"), true
	case kindString:
		return ast.Ty("String"), true
	case kindFunc:
		shape, ok := knownFunctionShape(typ)
		if !ok {
			return nil, false
		}
		params := make([]ast.TypeExpression, len(shape.params))
		for i, param := range shape.params {
			var ok bool
			params[i], ok = typeExprOf(param)
			if !ok {
				return nil, false
			}
		}
		ret, ok := typeExprOf(shape.ret)
		if !ok {
			return nil, false
		}
		return ast.NewFunctionTypeExpression(params, ret), true
	case kindArray, kindResult, kindOption:
		if typ.elem == nil {
			return nil, false
		}
		elem, ok := typeExprOf(*typ.elem)
		if !ok {
			return nil, false
		}
		switch typ.kind {
		case kindArray:
			return ast.NewGenericTypeExpression(ast.Ty("Array"), []ast.TypeExpression{elem}), true
		case kindResult:
			return ast.NewResultTypeExpression(elem), true
		default:
			return ast.NewNullableTypeExpression(elem), true
		}
	default:
		return resolvedTypeExpression(typ)
	}
}

func (g *gen) constrainPlaceholder(expr ast.Expression, expected valType, types []valType) (valType, error) {
	if !containsPlaceholder(expr) {
		got, err := g.inferType(expr)
		if err != nil {
			return valType{}, err
		}
		if expected.kind != 0 && !got.same(expected) && !g.assignable(got, expected) {
			return valType{}, g.fail(expr, "placeholder expression has the wrong type")
		}
		return got, nil
	}
	switch n := expr.(type) {
	case *ast.PlaceholderExpression:
		idx, err := placeholderIndex(n)
		if err != nil {
			return valType{}, g.fail(n, "%v", err)
		}
		if idx < 1 || idx > len(types) {
			return valType{}, g.fail(n, "placeholder @%d is out of range", idx)
		}
		if expected.kind == 0 {
			return valType{}, g.fail(n, "cannot infer the type of @%d", idx)
		}
		if types[idx-1].kind != 0 && !types[idx-1].same(expected) {
			return valType{}, g.fail(n, "placeholder @%d is used with two types", idx)
		}
		types[idx-1] = expected
		return expected, nil
	case *ast.FunctionCall:
		params, ret, ok, err := g.placeholderCallType(n)
		if err != nil {
			return valType{}, err
		}
		if !ok {
			return valType{}, g.fail(n, "this placeholder call is not lowered yet")
		}
		if len(n.Arguments) != len(params) {
			return valType{}, g.fail(n, "this function expects %d arguments", len(params))
		}
		for i, arg := range n.Arguments {
			if _, err := g.constrainPlaceholder(arg, params[i], types); err != nil {
				return valType{}, err
			}
		}
		if expected.kind != 0 && !ret.same(expected) && !g.assignable(ret, expected) {
			return valType{}, g.fail(n, "placeholder expression has the wrong type")
		}
		return ret, nil
	case *ast.BinaryExpression:
		got, err := g.constrainPlaceholderOperands(n, types)
		if err != nil {
			return valType{}, err
		}
		if expected.kind != 0 && !got.same(expected) && !g.assignable(got, expected) {
			return valType{}, g.fail(n, "placeholder expression has the wrong type")
		}
		return got, nil
	default:
		return valType{}, g.fail(expr, "this placeholder expression is not lowered yet")
	}
}

func (g *gen) placeholderCallType(call *ast.FunctionCall) ([]valType, valType, bool, error) {
	if mem, ok := call.Callee.(*ast.MemberAccessExpression); ok && mem != nil && !mem.Safe {
		return g.placeholderMemberType(mem, call)
	}
	id, ok := call.Callee.(*ast.Identifier)
	if !ok {
		if containsPlaceholder(call.Callee) {
			return nil, valType{}, false, nil
		}
		callee, err := g.inferType(call.Callee)
		if err != nil || callee.kind != kindFunc || callee.elem == nil {
			return nil, valType{}, false, nil
		}
		shape := functionShape(callee)
		return shape.params, shape.ret, true, nil
	}
	if sig, ok := g.fns[id.Name]; ok && sig != nil && !sig.generic {
		return sig.params, sig.ret, true, nil
	}
	bound, ok := g.lookupBinding(id.Name)
	if !ok {
		return g.placeholderGenericFunctionType(id, call)
	}
	if bound.typ.kind != kindFunc || bound.typ.elem == nil {
		return nil, valType{}, false, nil
	}
	shape := functionShape(bound.typ)
	return shape.params, *bound.typ.elem, true, nil
}

func (g *gen) placeholderMemberType(mem *ast.MemberAccessExpression, call *ast.FunctionCall) ([]valType, valType, bool, error) {
	id, ok := mem.Member.(*ast.Identifier)
	if !ok {
		return nil, valType{}, false, nil
	}
	if params, found, err := g.staticPlaceholderParameters(mem, call); found || err != nil {
		return g.placeholderCallResult(call, params, err)
	}
	obj, err := g.inferType(mem.Object)
	if err != nil || obj.kind != kindStruct {
		return nil, valType{}, false, nil
	}
	layout := g.layoutByClass(obj.class)
	if layout == nil {
		return nil, valType{}, false, nil
	}
	method, ok := structMethodTemplateFor(layout.name, id.Name)
	if !ok || len(method.typeParams) > 0 {
		params, found, err := g.genericMethodPlaceholderParameters(obj, id.Name, call)
		if !found && err == nil {
			return nil, valType{}, false, nil
		}
		return g.placeholderCallResult(call, params, err)
	}
	fn := method.fn
	if fn == nil || len(fn.Params) == 0 {
		return nil, valType{}, false, nil
	}
	self := valType{kind: kindStruct, class: layout.className}
	params := make([]valType, 0, len(fn.Params)-1)
	for _, param := range fn.Params[1:] {
		_, typ, err := paramType(param, g.structs, self, g.ifaces, layout.subst)
		if err != nil {
			return nil, valType{}, false, err
		}
		params = append(params, typ)
	}
	ret, err := resolveMethodReturn(fn.ReturnType, self, g.structs, g.ifaces, layout.subst)
	if err != nil || ret.kind == kindVoid {
		return nil, valType{}, false, err
	}
	return params, ret, true, nil
}

func rewritePlaceholder(expr ast.Expression) ast.Expression {
	return rewriteNamedPlaceholder(expr, "ph")
}

func rewriteNamedPlaceholder(expr ast.Expression, prefix string) (rewritten ast.Expression) {
	if expr == nil || !containsPlaceholder(expr) {
		return expr
	}
	defer func() {
		if rewritten != nil {
			inheritDesignationRegion(expr, rewritten)
		}
		if rewritten != nil && lineOf(rewritten).line == 0 {
			ast.SetSpan(rewritten, expr.Span())
		}
	}()
	switch n := expr.(type) {
	case *ast.PlaceholderExpression:
		idx, _ := placeholderIndex(n)
		return ast.NewIdentifier(fmt.Sprintf("%s%d", prefix, idx))
	case *ast.FunctionCall:
		args := make([]ast.Expression, len(n.Arguments))
		for i, arg := range n.Arguments {
			args[i] = rewriteNamedPlaceholder(arg, prefix)
		}
		call := ast.NewFunctionCall(rewriteNamedPlaceholder(n.Callee, prefix), args, n.TypeArguments, n.IsTrailingLambda)
		// Partial application keeps the call's selections (spec 10.3.5).
		call.Using = n.Using
		ast.SetSpan(call, n.Span())
		return call
	case *ast.BinaryExpression:
		return ast.NewBinaryExpression(n.Operator, rewriteNamedPlaceholder(n.Left, prefix), rewriteNamedPlaceholder(n.Right, prefix))
	case *ast.UnaryExpression:
		return ast.NewUnaryExpression(n.Operator, rewriteNamedPlaceholder(n.Operand, prefix))
	case *ast.MemberAccessExpression:
		copy := *n
		copy.Object = rewriteNamedPlaceholder(n.Object, prefix)
		return &copy
	case *ast.IndexExpression:
		copy := *n
		copy.Object, copy.Index = rewriteNamedPlaceholder(n.Object, prefix), rewriteNamedPlaceholder(n.Index, prefix)
		return &copy
	case *ast.TypeCastExpression:
		copy := *n
		copy.Expression = rewriteNamedPlaceholder(n.Expression, prefix)
		return &copy
	case *ast.BlockExpression:
		return rewritePlaceholderBlock(n, prefix)
	default:
		if rewritten, ok := rewritePlaceholderLiteral(expr, prefix); ok {
			return rewritten
		}
		rewrite := func(part ast.Expression) ast.Expression { return rewriteNamedPlaceholder(part, prefix) }
		return mapPlaceholderOperands(expr, rewrite, rewrite)
	}
}

func (g *gen) placeholderRootContext() valType {
	if g.hinted && g.hint.kind != kindFunc {
		return g.hint
	}
	return valType{}
}

func (g *gen) ownsPlaceholder(expr ast.Expression) bool {
	if _, pipe := pipeExpression(expr); pipe {
		return false
	}
	var context valType
	if g.hinted {
		context = g.hint
	}
	if expr == g.functionPosition {
		return g.placeholderIn(expr, true, true, context)
	}
	// Where no function is expected, a nested call keeps its own boundary:
	// `show(f(@))` passes `{ x => f(x) }`.
	if g.hinted && context.kind == kindFunc && g.placeholderIn(expr, true, true, context) {
		return true
	}
	if g.operatorExpectsCallable(expr) || g.indexExpectsCallable(expr) {
		return false
	}
	return g.visiblePlaceholder(expr, true, context)
}

// visiblePlaceholder reports a placeholder that belongs to expr's enclosing
// lambda. context is the type expr's position expects, if known: elements and
// fields that expect a function bound their own lambdas.
func (g *gen) visiblePlaceholder(expr ast.Expression, root bool, context valType) bool {
	return g.placeholderIn(expr, root, false, context)
}

// placeholderIn is visiblePlaceholder that looks into nested calls too where
// the position of the whole expression expects a function: that is the smallest
// one that does (spec 7.6.3), so `ps.map(@.name()!!)` passes
// `{ x => x.name()!! }`.
func (g *gen) placeholderIn(expr ast.Expression, root, nested bool, context valType) bool {
	if expr == nil {
		return false
	}
	switch n := expr.(type) {
	case *ast.LambdaExpression:
		return false
	case *ast.PlaceholderExpression:
		return true
	case *ast.FunctionCall:
		if !root && !nested || placeholderCalleeOnly(n) && !(nested && ast.MemberChain(n.Callee)) {
			return false
		}
		if g.placeholderIn(n.Callee, false, nested, valType{}) {
			return true
		}
		params := g.placeholderArgumentContexts(n)
		for i, arg := range n.Arguments {
			if i < len(params) && params[i].kind == kindFunc {
				continue
			}
			var want valType
			if i < len(params) {
				want = params[i]
			}
			if g.placeholderIn(arg, false, nested, want) {
				return true
			}
		}
		return false
	case *ast.BinaryExpression:
		if isPipe(n.Operator) || g.operatorExpectsCallable(n) {
			return false
		}
		return g.placeholderIn(n.Left, false, nested, valType{}) || g.placeholderIn(n.Right, false, nested, valType{})
	case *ast.UnaryExpression:
		return g.placeholderIn(n.Operand, false, nested, valType{})
	case *ast.MemberAccessExpression:
		return g.placeholderIn(n.Object, false, nested, valType{})
	case *ast.IndexExpression:
		if g.indexExpectsCallable(n) {
			return false
		}
		return g.placeholderIn(n.Object, false, nested, valType{}) || g.placeholderIn(n.Index, false, nested, valType{})
	case *ast.TypeCastExpression:
		return g.placeholderIn(n.Expression, false, nested, valType{})
	case *ast.ArrayLiteral, *ast.StructLiteral, *ast.StringInterpolation:
		parts, _ := placeholderLiteralParts(n)
		contexts := g.literalPartContexts(n, context)
		for i, part := range parts {
			var want valType
			if i < len(contexts) {
				want = contexts[i]
			}
			if want.kind != kindFunc && g.placeholderIn(part, false, nested, want) {
				return true
			}
		}
		return false
	case *ast.BlockExpression:
		for _, stmt := range n.Body {
			value, ok := stmt.(ast.Expression)
			if ok && g.placeholderIn(value, false, nested, valType{}) {
				return true
			}
		}
		return false
	default:
		operands, _ := placeholderOperands(expr)
		for _, operand := range operands {
			if g.placeholderIn(operand, false, nested, valType{}) {
				return true
			}
		}
		return false
	}
}

func placeholderIndex(expr *ast.PlaceholderExpression) (int, error) {
	if expr == nil || expr.Index == nil {
		return 1, nil
	}
	if *expr.Index <= 0 {
		return 0, fmt.Errorf("placeholder index must be positive")
	}
	return *expr.Index, nil
}

func placeholderArity(expr ast.Expression) (int, error) {
	max := 0
	var walk func(ast.Expression) error
	walk = func(expr ast.Expression) error {
		if expr == nil {
			return nil
		}
		switch n := expr.(type) {
		case *ast.LambdaExpression:
			return nil
		case *ast.PlaceholderExpression:
			idx, err := placeholderIndex(n)
			if err != nil {
				return err
			}
			if idx > max {
				max = idx
			}
		case *ast.FunctionCall:
			if err := walk(n.Callee); err != nil {
				return err
			}
			for _, arg := range n.Arguments {
				if err := walk(arg); err != nil {
					return err
				}
			}
		case *ast.BinaryExpression:
			if isPipe(n.Operator) {
				return nil
			}
			if err := walk(n.Left); err != nil {
				return err
			}
			return walk(n.Right)
		case *ast.UnaryExpression:
			return walk(n.Operand)
		case *ast.MemberAccessExpression:
			return walk(n.Object)
		case *ast.IndexExpression:
			if err := walk(n.Object); err != nil {
				return err
			}
			return walk(n.Index)
		case *ast.TypeCastExpression:
			return walk(n.Expression)
		case *ast.ArrayLiteral, *ast.StructLiteral, *ast.StringInterpolation:
			parts, _ := placeholderLiteralParts(n)
			for _, part := range parts {
				if err := walk(part); err != nil {
					return err
				}
			}
		case *ast.BlockExpression:
			for _, stmt := range n.Body {
				if nested, ok := stmt.(ast.Expression); ok {
					if err := walk(nested); err != nil {
						return err
					}
				}
			}
		default:
			if !containsPlaceholder(expr) {
				return nil
			}
			parts, _ := placeholderOperands(expr)
			for _, part := range append(parts, placeholderBranches(expr)...) {
				if err := walk(part); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if err := walk(expr); err != nil {
		return 0, err
	}
	if max == 0 {
		max = 1
	}
	return max, nil
}

// placeholderFree has the operators that containsPlaceholder denied: a long sum
// is asked about once for each of its terms.
var placeholderFree map[*ast.BinaryExpression]bool

func containsPlaceholder(expr ast.Expression) bool {
	found := false
	var walk func(ast.Expression)
	walk = func(expr ast.Expression) {
		if expr == nil || found {
			return
		}
		switch n := expr.(type) {
		case *ast.LambdaExpression:
			return
		case *ast.PlaceholderExpression:
			found = true
		case *ast.FunctionCall:
			walk(n.Callee)
			for _, arg := range n.Arguments {
				walk(arg)
			}
		case *ast.BinaryExpression:
			if isPipe(n.Operator) || placeholderFree[n] {
				return
			}
			walk(n.Left)
			walk(n.Right)
			if !found {
				if placeholderFree == nil {
					placeholderFree = map[*ast.BinaryExpression]bool{}
				}
				placeholderFree[n] = true
			}
		case *ast.UnaryExpression:
			walk(n.Operand)
		case *ast.TypeCastExpression:
			walk(n.Expression)
		case *ast.BlockExpression:
			for _, stmt := range n.Body {
				if nested, ok := stmt.(ast.Expression); ok {
					walk(nested)
				}
			}
		case *ast.MemberAccessExpression:
			walk(n.Object)
		case *ast.IndexExpression:
			walk(n.Object)
			walk(n.Index)
		case *ast.ArrayLiteral, *ast.StructLiteral, *ast.StringInterpolation:
			parts, _ := placeholderLiteralParts(n)
			for _, part := range parts {
				walk(part)
			}
		default:
			operands, _ := placeholderOperands(expr)
			for _, operand := range operands {
				walk(operand)
			}
		}
	}
	walk(expr)
	return found
}
