package graal

import "able/interpreter-go/pkg/ast"

// Declarations, including kernel exports, resolve through the ordinary pool.
// Only carriers lacking an in-scope declaration need the intrinsic adapter.
func (g *gen) spawnedKernelCall(call *ast.FunctionCall) (*fnSig, error) {
	member, ok := call.Callee.(*ast.MemberAccessExpression)
	if !ok || member.Safe {
		return nil, nil
	}
	name, ok := member.Member.(*ast.Identifier)
	if !ok {
		return nil, nil
	}
	value, err := g.inferMemberReceiver(member, call)
	if err != nil {
		return nil, nil
	}
	if _, found, err := g.memberCallable(value, name.Name, call.Arguments, call.TypeArguments, member); found || err != nil {
		return nil, nil // Preserve ordinary field, overload and partial selection.
	}
	if plan, err := g.partialValue(call); plan != nil || err != nil {
		if err != nil {
			return nil, err
		}
		if !plan.invoke && plan.typ.kind == kindFunc {
			return capturedSpawnResult(call, plan.typ), nil
		}
	}
	return g.spawnedCarrierCall(call, value, name.Name)
}
