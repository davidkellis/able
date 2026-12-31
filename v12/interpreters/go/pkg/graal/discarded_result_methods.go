package graal

import "able/interpreter-go/pkg/ast"

var discardedResultMethods map[string]*fnSig

func onlyUnitOrNil(typ valType) bool {
	return onlyUnitOrNilDepth(typ, 0)
}

func onlyUnitOrNilDepth(typ valType, depth int) bool {
	if depth > 32 {
		return false
	}
	switch typ.kind {
	case kindVoid, kindUnit, kindNil:
		return true
	case kindOption:
		return typ.elem != nil && onlyUnitOrNilDepth(*typ.elem, depth+1)
	case kindUnion:
		variants := unionValueLayout(typ).variants
		if len(variants) == 0 {
			return false
		}
		for _, variant := range variants {
			if !onlyUnitOrNilDepth(variant, depth+1) {
				return false
			}
		}
		return true
	}
	return false
}

// The original entry remains value-producing. Statement calls may use a void
// entry only after proving that removing its result context cannot change type
// selection, propagation, return effects, or capture behavior.
func (g *gen) discardedResultMethod(sig *fnSig) (*fnSig, error) {
	if sig.ret.kind != kindUnion && sig.ret.kind != kindOption || !onlyUnitOrNil(sig.ret) {
		return sig, nil
	}
	key := sig.jvm + sig.desc
	if replacement, checked := discardedResultMethods[key]; checked {
		if replacement != nil {
			return replacement, nil
		}
		return sig, nil
	}
	discardedResultMethods[key] = nil
	if !g.canDiscardUnitResult(sig) {
		return sig, nil
	}
	copy := *sig
	copy.jvm = sig.jvm + "$discard"
	copy.ret = valType{kind: kindVoid}
	copy.desc = methodDesc(copy.params, copy.ret)
	copy.inferReturn = false
	discardedResultMethods[key] = &copy // Publish before lowering recursive calls.
	method, err := emitFunction(g.file, g.a.pool, &copy, g.fns, g.spawns, g.structs, g.arrays, g.ifaces, g.generics, g.specs)
	if err != nil {
		return nil, err
	}
	lambdaInfos = append(lambdaInfos, method)
	return &copy, nil
}

func (g *gen) canDiscardUnitResult(sig *fnSig) bool {
	fn := sig.fn
	if fn == nil || fn.Body == nil || fn.ReturnType != nil || sig.generic || sig.self.kind != kindVoid || sig.namedMethod != nil || len(sig.captureNames) != 0 || len(fn.GenericParams) != 0 || len(fn.InferredGenericParams) != 0 {
		return false
	}
	fns, generics := g.fns, g.generics
	if sig.home != nil {
		fns, generics = sig.home.fnByName, sig.home.generics
	}
	ordinary := func(call *ast.FunctionCall) *fnSig {
		id, named := call.Callee.(*ast.Identifier)
		if !named || len(call.TypeArguments) != 0 || generics[id.Name] != nil {
			return nil
		}
		target := fns[id.Name]
		if target == nil || len(target.overloads) > 1 || target.generic || target.inferReturn {
			return nil
		}
		return target
	}
	safe := true
	var tailCalls []ast.Expression
	ast.Walk(fn.Body, func(node ast.Node) bool {
		switch value := node.(type) {
		case *ast.FunctionDefinition, *ast.LambdaExpression, *ast.IteratorLiteral, *ast.SpawnExpression, *ast.PropagationExpression, *ast.UnwrapExpression, *ast.AwaitExpression:
			safe = false
			return false
		case *ast.ReturnStatement:
			if value.TailCall { // a call in last position, written without `return`
				tailCalls = append(tailCalls, value.Argument)
			} else {
				safe = safe && value.Argument == nil
			}
		}
		return safe
	})
	if !safe {
		return false
	}
	var tail func(ast.Statement) bool
	var block func(*ast.BlockExpression) bool
	block = func(body *ast.BlockExpression) bool {
		if body == nil || len(body.Body) == 0 {
			return true
		}
		for _, stmt := range body.Body {
			if _, returned := stmt.(*ast.ReturnStatement); returned {
				return true
			}
		}
		return tail(body.Body[len(body.Body)-1])
	}
	tail = func(stmt ast.Statement) bool {
		switch value := stmt.(type) {
		case *ast.ReturnStatement, *ast.NilLiteral:
			return true
		case *ast.BlockExpression:
			return block(value)
		case *ast.IfExpression:
			if !block(value.IfBody) || !block(value.ElseBody) {
				return false
			}
			for _, clause := range value.ElseIfClauses {
				if !block(clause.Body) {
					return false
				}
			}
			return true
		case *ast.FunctionCall:
			if isPrint(value) {
				return true
			}
			callee := ordinary(value)
			return callee != nil && onlyUnitOrNil(callee.ret)
		}
		return false
	}
	for _, call := range tailCalls {
		if statement, ok := call.(ast.Statement); !ok || !tail(statement) {
			return false
		}
	}
	return block(fn.Body)
}
