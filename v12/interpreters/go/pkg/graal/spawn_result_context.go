package graal

import "able/interpreter-go/pkg/ast"

// A required Future payload constrains an open or non-returning block result. This is
// the new task body's return contract, not a conversion of an existing handle.
// Known payloads keep their inferred types and ordinary Future invariance.
func (g *gen) contextualSpawnBlockResult(expr *ast.SpawnExpression, sig *fnSig) {
	if _, block := expr.Expression.(*ast.BlockExpression); !block || !g.hinted || g.hint.kind != kindFuture || g.hint.elem == nil {
		return
	}
	open := sig.ret.kind == kindFieldValue && sig.ret.openValue
	abrupt := sig.ret.kind == kindVoid && sig.inferredAbrupt
	if (!open && !abrupt) || g.hint.elem.kind == kindFieldValue {
		return
	}
	sig.ret = valueType(*g.hint.elem)
	sig.desc = methodDesc(sig.params, sig.ret)
	if len(sig.captureTypes) != 0 {
		captures := make([]captured, len(sig.captureTypes))
		for index, typ := range sig.captureTypes {
			captures[index].typ = typ
		}
		sig.desc = closureDesc(captures, sig.params, sig.ret)
	}
}
