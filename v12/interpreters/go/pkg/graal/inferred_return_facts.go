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
	if checkedLaterUse.returns == nil && checkedLaterUse.loadLiterals != nil {
		checkedLaterUse.returns = map[boundReceiverKey]ast.TypeExpression{}
		if result, err := checkedLaterUse.loadLiterals(); err == nil {
			checkedLaterUse.returns = checkedTypeTable(result.Returns)
		}
	}
	result, ok := checkedLaterUse.returns[boundReceiverKeyOf(fn.ID, sourceFile(fn, file))]
	return result, ok
}
