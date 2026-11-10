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

// Explicit compatible return types follow §11.2.2: propagation returns the
// original Error value. Unannotated/top-level legacy handling remains separate.
func (i *Interpreter) acceptsPropagationError(returnType ast.TypeExpression, value runtime.Value, env *runtime.Environment) bool {
	if returnType == nil {
		return false
	}
	canonical := i.canonicalizeTypeExpressionCached(returnType, env, i.typeExpressionReferencesAliasCached(returnType))
	return !isVoidTypeExpr(canonical) && i.matchesType(canonical, value)
}
