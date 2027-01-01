package graal

import (
	"slices"

	"able/interpreter-go/pkg/ast"
)

func (g *gen) functionReturn(fn *fnSig) (valType, error) {
	if !fn.inferReturn {
		return fn.ret, nil
	}
	if g.returnInference == nil {
		return g.solveFunctionReturns(fn)
	}
	return g.inferFunctionReturn(fn)
}

func (g *gen) inferFunctionReturn(fn *fnSig) (valType, error) {
	defer enterFunctionTypes(fn)()
	if !fn.inferReturn {
		return fn.ret, nil
	}
	if fn.inferring {
		return g.recursiveReturn(fn)
	}
	g.returnInference.remember(fn)
	fn.inferring = true
	defer func() { fn.inferring = false }()
	c := g.inferenceContext(fn)
	c.localVersions = &localVersionState{}
	g.returnInference.frames[fn] = c
	defer delete(g.returnInference.frames, fn)
	if err := c.prescan(fn.fn); err != nil {
		return valType{}, err
	}
	ret, err := c.bodyReturn(fn.fn.Body)
	if err != nil {
		return valType{}, err
	}
	fn.inferredAbrupt = ret.kind == kindNever
	if ret.kind == kindUnit || ret.kind == kindNever {
		ret = valType{kind: kindVoid}
	}
	fn.ret = ret
	fn.desc = methodDesc(fn.params, ret)
	if len(fn.captureTypes) > 0 {
		caps := make([]captured, len(fn.captureTypes))
		for i, typ := range fn.captureTypes {
			caps[i].typ = typ
		}
		fn.desc = closureDesc(caps, fn.params, ret)
	}
	fn.inferReturn = false
	return ret, nil
}

func (g *gen) inferenceContext(fn *fnSig) *gen {
	c := &gen{file: g.file, fn: fn, fns: g.fns, bindings: map[string]binding{},
		callbackInputs: g.callbackInputs,
		spawns:         g.spawns, structs: g.structs, ifaces: g.ifaces, generics: g.generics,
		specs: g.specs, subst: fn.subst, aliases: aliasesOf(fn), arrays: g.arrays,
		returnInference: g.returnInference, lambdaBodies: g.lambdaBodies}
	if fn.home != nil {
		c.fns, c.structs, c.ifaces = fn.home.fnByName, fn.home.structs, fn.home.ifaces
		c.generics, c.specs = fn.home.generics, fn.home.specs
	}
	return c
}

func (g *gen) bodyReturn(block *ast.BlockExpression) (valType, error) {
	// Pattern identities are unique after lexical resolution. Their types remain
	// available for return inference without extending their emitted scope.
	saved := g.bindings
	g.bindings = map[string]binding{}
	for name, bound := range saved {
		g.bindings[name] = bound
	}
	defer func() { g.bindings = saved }()
	for key, bound := range g.patBind {
		if id, ok := key.(*ast.Identifier); ok {
			g.bindings[id.Name] = bound
		}
	}
	for expr, bound := range g.orBound {
		if expr.ErrorBinding != nil {
			g.bindings[expr.ErrorBinding.Name] = bound
		}
	}
	var types []valType
	var inferErr error
	var open []openResult
	// An omitted return type includes the failure members of every `!` in
	// the body (§11.2.2). In a task block a propagated Error fails the task
	// and only nil is a result (§12.2.2); dynamic evaluation returns from the
	// evaluated snippet.
	task := g.fn != nil && g.fn.name == spawnBlockName
	failures := g.fn == nil || g.fn.name != dynamicEvaluationEntry
	g.walkFlowSyntax(block, func(node ast.Node) bool {
		switch node.(type) {
		case *ast.LambdaExpression, *ast.FunctionDefinition, *ast.SpawnExpression, *ast.IteratorLiteral:
			return false
		}
		if inferErr != nil {
			return false
		}
		if propagate, ok := node.(*ast.PropagationExpression); ok && failures {
			var failed []valType
			leave := g.enterReturnVersions(propagate)
			failed, inferErr = g.propagatedFailureTypes(propagate)
			leave()
			if task {
				failed = slices.DeleteFunc(failed, func(typ valType) bool { return typ.kind != kindNil })
			}
			types = append(types, failed...)
			return inferErr == nil
		}
		stmt, ok := node.(*ast.ReturnStatement)
		if !ok {
			return true
		}
		typ := unitType()
		if stmt.Argument != nil {
			leave := g.enterReturnVersions(stmt)
			typ, inferErr = g.inferType(stmt.Argument)
			leave()
			if inferErr != nil && !waitingForReturn(inferErr) {
				open = append(open, openResult{stmt: stmt, err: inferErr})
				inferErr = nil
				return failures
			}
		}
		types = append(types, typ)
		// A `!` in the returned expression still returns from this body.
		return inferErr == nil && failures
	})
	if inferErr != nil {
		return valType{}, inferErr
	}
	tail, err := g.blockValueType(block)
	if err != nil && !waitingForReturn(err) {
		open = append(open, openResult{err: err})
		tail, err = valType{kind: kindNever}, nil
	} else if err == nil && tail.kind == kindNever {
		tail = g.unreachableTailType(block)
	}
	if err != nil {
		return valType{}, err
	}
	if len(open) != 0 {
		return g.completeOpenResults(open, append(types, tail), block)
	}
	types = append(types, tail)
	return g.unifyTypes(types, block)
}

// openResult is a `return` whose value has no type of its own (`return []`),
// or, without a statement, such a final expression.
type openResult struct {
	stmt *ast.ReturnStatement
	err  error
}

// completeOpenResults types the open results of a body by its other ones.
func (g *gen) completeOpenResults(open []openResult, types []valType, block *ast.BlockExpression) (valType, error) {
	want, err := g.unifyTypes(types, block)
	if err != nil || want.kind == kindNever || want.kind == kindNil {
		return valType{}, open[0].err
	}
	previous, hinted := g.hint, g.hinted
	defer func() { g.hint, g.hinted = previous, hinted }()
	g.hint, g.hinted = want, true
	for _, result := range open {
		var typ valType
		if result.stmt == nil {
			typ, err = g.blockValueType(block)
		} else {
			leave := g.enterReturnVersions(result.stmt)
			typ, err = g.inferType(result.stmt.Argument)
			leave()
		}
		if err != nil {
			return valType{}, result.err
		}
		types = append(types, typ)
	}
	return g.unifyTypes(types, block)
}

// unreachableTailType is the type of a final expression that follows a raise
// or other jump: `{ raise e; 1 }` still has the type of its final expression.
// After a return the rest of the body has no part in the result.
func (g *gen) unreachableTailType(block *ast.BlockExpression) valType {
	never := valType{kind: kindNever}
	last, ok := block.Body[len(block.Body)-1].(ast.Expression)
	if !ok || g.statementTerminates(last) {
		return never
	}
	for _, stmt := range block.Body {
		if _, returns := stmt.(*ast.ReturnStatement); returns {
			return never
		}
	}
	if typ, err := g.statementValueType(last); err == nil {
		return typ
	}
	return never
}

// propagatedFailureTypes is what `operand!` can return: nil from an optional,
// the Error members of a result or union. An open dynamic operand may fail with
// anything: the result of runtime-defined code is then open too, and elsewhere
// the failure is checked when it happens.
func (g *gen) propagatedFailureTypes(expr *ast.PropagationExpression) ([]valType, error) {
	operand := expr.Expression
	if g.directDynamicResult(operand) {
		if g.inDynamicRealm() {
			return []valType{fieldValueType()}, nil
		}
		return nil, nil
	}
	var failed []valType
	inner, ok := g.nativeIndexPayload(operand)
	if ok {
		failed = append(failed, errorType()) // an index out of bounds
	} else {
		var err error
		if inner, err = g.inferType(operand); err != nil {
			return nil, err
		}
	}
	var visit func(valType)
	visit = func(value valType) {
		switch value.kind {
		case kindOption:
			failed = append(failed, nilType())
			visit(*value.elem)
		case kindResult:
			failed = append(failed, errorType())
			visit(*value.elem)
		case kindUnion:
			if valueError(value, g.structs) {
				failed = append(failed, value)
				return
			}
			for _, variant := range unionValueLayout(value).variants {
				visit(variant)
			}
		default:
			if value.kind == kindNil || isError(value, g.structs) {
				failed = append(failed, value)
			}
		}
	}
	visit(inner)
	rule := g.failureRule(expr, inner)
	return slices.DeleteFunc(failed, func(typ valType) bool { return !rule.fails(typ) }), nil
}
