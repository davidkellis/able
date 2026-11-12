package graal

import "able/interpreter-go/pkg/ast"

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
		returnInference: g.returnInference}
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
	g.walkFlowSyntax(block, func(node ast.Node) bool {
		switch node.(type) {
		case *ast.LambdaExpression, *ast.FunctionDefinition, *ast.SpawnExpression, *ast.IteratorLiteral:
			return false
		}
		stmt, ok := node.(*ast.ReturnStatement)
		if !ok {
			return true
		}
		if inferErr != nil {
			return false
		}
		typ := unitType()
		if stmt.Argument != nil {
			leave := g.enterReturnVersions(stmt)
			typ, inferErr = g.inferHandleType(stmt.Argument)
			leave()
		}
		types = append(types, typ)
		return false
	})
	if inferErr != nil {
		return valType{}, inferErr
	}
	raw := g.rawFuture
	g.rawFuture = true
	tail, err := g.blockValueType(block)
	g.rawFuture = raw
	if err != nil {
		return valType{}, err
	}
	types = append(types, tail)
	return g.unifyTypes(types, block)
}
