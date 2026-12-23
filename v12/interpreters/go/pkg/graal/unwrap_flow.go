package graal

import "able/interpreter-go/pkg/ast"

// emitUnwrap lowers postfix `!!` (spec §11.2.3): the success value, or a
// raised exception — the failure itself when it is an Error, UnwrapError when
// it is nil. Unlike `!`, it never returns from the enclosing function.
func (g *gen) emitUnwrap(expr *ast.UnwrapExpression) (valType, error) {
	inner, err := g.emitOutcomeOperand(expr.Expression, true)
	if err != nil {
		return valType{}, err
	}
	if inner.kind == kindNever {
		return inner, nil
	}
	result, err := g.outcomeSuccessType(inner)
	if err != nil {
		return valType{}, err
	}
	prefix := append([]vinfo(nil), g.a.stack[:len(g.a.stack)-1]...)
	done := g.fresh("unwrapped_success")
	err = g.dispatchOutcome(inner, func(value valType) error {
		if err := g.coerce(value, result, expr); err != nil {
			return err
		}
		g.a.gotoLabel(done)
		return nil
	}, func(failed valType) error {
		if failed.kind == kindNil {
			g.discard(failed)
			g.raiseEmpty("UnwrapError")
			return nil
		}
		g.wrapRaised()
		return nil
	})
	if err == nil && result.kind != kindNever {
		g.a.setStack(append(prefix, result.vinfo()))
		g.a.label(done)
	}
	return result, err
}

// outcomeOperandSuccessType is the static type of `x!` or `x!!`.
func (g *gen) outcomeOperandSuccessType(operand ast.Expression) (valType, error) {
	if g.directDynamicResult(operand) {
		return dynamicValueType(), nil
	}
	if typ, ok := g.nativeIndexPayload(operand); ok {
		return g.outcomeSuccessType(typ)
	}
	inner, err := g.inferHandleType(operand)
	if err != nil {
		return valType{}, err
	}
	for inner.kind == kindFuture {
		inner = inner.futureResult()
	}
	return g.outcomeSuccessType(inner)
}
