package graal

import (
	"encoding/json"

	"able/interpreter-go/pkg/ast"
)

// Binding saves the receiver without invoking the method or fixing its method
// type arguments. The existing producer request determines those at invocation.
func (g *gen) emitBoundDynamicMember(plan *openMemberCallPlan) (valType, error) {
	callee, err := g.emitHandle(ast.ID(plan.boundDynamic))
	if err != nil {
		return valType{}, err
	}
	if err := g.emitSemanticValue(callee); err != nil {
		return valType{}, err
	}
	g.load(plan.receiver.slot, fieldValueType())
	wire, err := json.Marshal(describeDynamicGlobalType(fieldValueType()))
	if err != nil {
		return valType{}, err
	}
	g.a.ldcString(string(wire))
	return g.emitKernelOperation(func() (valType, error) {
		g.a.invoke(0xb8, "able/prog/DynReferences", "bind", "("+fieldValueType().descriptor()+fieldValueType().descriptor()+"Ljava/lang/String;)"+fieldValueType().descriptor(), false)
		return dynamicValueType(), nil
	})
}
