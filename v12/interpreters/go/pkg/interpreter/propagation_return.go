package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func (i *Interpreter) evaluateCallableBody(body ast.Expression, returnType ast.TypeExpression, env *runtime.Environment) (runtime.Value, error) {
	state := i.stateFromEnv(env)
	state.returnTypes = append(state.returnTypes, returnType)
	defer func() { state.returnTypes = state.returnTypes[:len(state.returnTypes)-1] }()
	if block, ok := body.(*ast.BlockExpression); ok {
		return i.evaluateBlock(block, env)
	}
	return i.evaluateExpression(body, env)
}

// Propagation returns the original Error value (§11.2.2) when the enclosing
// return type accepts it. An omitted return type includes every propagated
// failure; package-level `!` and `!` in an omitted-return main are rejected
// before run time.
func (i *Interpreter) acceptsPropagationError(returnType ast.TypeExpression, value runtime.Value, env *runtime.Environment) bool {
	if returnType == nil {
		return true
	}
	canonical := i.canonicalizeTypeExpressionCached(returnType, env, i.typeExpressionReferencesAliasCached(returnType))
	return !isVoidTypeExpr(canonical) && i.matchesType(canonical, value)
}
