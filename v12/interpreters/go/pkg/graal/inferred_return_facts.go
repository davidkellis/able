package graal

import (
	"able/interpreter-go/pkg/ast"
)

// bindThroughInferredReturn binds the type parameters that the arguments of a
// call leave open through the expected type, for a callee that writes no return
// type. The checker knows it.
//
//	fn wrap(xs: Array T) { Box { xs } }
//	fn make() -> Box i64 { wrap([]) }
func (g *gen) bindThroughInferredReturn(tmpl *fnSig, bound map[string]valType, params map[string]bool) (map[string]valType, bool) {
	if !g.hinted || tmpl.fn == nil || tmpl.fn.ReturnType != nil || tmpl.fn.ID == nil {
		return nil, false
	}
	result, ok := checkedReturnType(tmpl.fn, g.file)
	if !ok {
		return nil, false
	}
	structs, ifaces, leave := enterParameterTypes(tmpl, g.structs, g.ifaces)
	defer leave()
	candidate := copyEnv(bound)
	if err := bindTypeExpr(result, g.hint, candidate, params, structs, ifaces, nil); err != nil {
		return nil, false
	}
	return candidate, len(candidate) > len(bound)
}

// checkedReturnType is the return type the checker inferred for fn.
func checkedReturnType(fn *ast.FunctionDefinition, file string) (ast.TypeExpression, bool) {
	if checkedLaterUse.returns == nil {
		load := checkedLaterUse.loadLiterals
		if load == nil {
			load = checkedLaterUse.loadBound // source compiled at run time
		}
		if load != nil {
			checkedLaterUse.returns = map[boundReceiverKey]ast.TypeExpression{}
			if result, err := load(); err == nil {
				checkedLaterUse.returns = checkedTypeTable(result.Returns)
			}
		}
	}
	result, ok := checkedLaterUse.returns[boundReceiverKeyOf(fn.ID, sourceFile(fn, file))]
	return result, ok
}

// writeOwnResult gives a method without a result type the one that the checker
// found, where it is a value of the block's own generic type: its body may
// leave type arguments open, and they are the block's (spec 7.1.1).
func writeOwnResult(filename string, block *ast.MethodsDefinition, fn *ast.FunctionDefinition) {
	target, ok := block.TargetType.(*ast.GenericTypeExpression)
	if !ok || fn.ReturnType != nil {
		return
	}
	base := ast.TypeLabel(target.Base)
	named := false
	ast.Walk(fn.Body, func(node ast.Node) bool {
		if id, ok := node.(*ast.Identifier); ok {
			named = named || id.Name == base
		}
		return !named
	})
	if !named {
		return
	}
	file := sourceOrigins[fn.ID] // the function itself may have no origin yet
	if file == "" {
		file = sourceFile(fn, filename)
	}
	result, known := checkedReturnType(fn, file)
	if !known && loadUntypedInstances() {
		for _, instance := range checkedLaterUse.instances[boundReceiverKeyOf(fn.ID, file)] {
			if instance.result == nil || result != nil && ast.TypeLabel(result) != ast.TypeLabel(instance.result) {
				return // each call has a result of its own
			}
			result = instance.result
		}
	}
	if result == nil {
		return
	}
	own := false
	ast.Walk(result, func(node ast.Node) bool {
		if made, ok := node.(*ast.GenericTypeExpression); ok {
			own = own || ast.TypeLabel(made) == ast.TypeLabel(target)
		}
		return !own
	})
	if own {
		fn.ReturnType = ast.Copy(result)
	}
}
