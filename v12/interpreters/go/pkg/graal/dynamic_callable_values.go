package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) openCallableValue(call *ast.FunctionCall) bool {
	if g.memberFallbacks[call] {
		return false
	}
	if _, imported := g.dynFunctionBinding(call.Callee); imported {
		return false
	}
	if member, ok := call.Callee.(*ast.MemberAccessExpression); ok {
		if member.Safe {
			return false // The safe-member plan owns the receiver's nil check.
		}
		if _, native := g.localDynamicReceiver(member.Object); native {
			return false // The selected primitive method checks its native receiver.
		}
		if g.inDynamicRealm() && g.directDynamicResult(member.Object) {
			return true
		}
		receiver, err := g.memberObjectType(member)
		return err == nil && (g.openFieldReceiver(receiver) || g.foreignStruct(receiver) && !g.declaredMember(receiver, member, call))
	}
	if id, named := call.Callee.(*ast.Identifier); named {
		value, exists := g.lookupBinding(id.Name)
		return exists && g.openFieldReceiver(value.typ)
	}
	if g.inDynamicRealm() && g.directDynamicResult(call.Callee) {
		return true
	}
	value, err := g.inferType(call.Callee)
	return err == nil && g.openFieldReceiver(value)
}

func (g *gen) emitOpenCallable(call *ast.FunctionCall) (valType, error) {
	if plan, err := g.openMemberCall(call); plan != nil || err != nil {
		if err != nil {
			return valType{}, err
		}
		return g.emitOpenMemberCall(plan)
	}
	// Keep the callee snapshot on the JVM stack. Checks/observation follow all
	// argument effects; no body-only temporary locals leak across loop joins.
	g.calledMember, _ = call.Callee.(*ast.MemberAccessExpression)
	value, err := g.emitExpectedRaw(call.Callee, fieldValueType())
	if err != nil {
		return valType{}, err
	}
	if err := g.emitSemanticValue(value); err != nil {
		return valType{}, err
	}
	g.refreshNativeMemberOrigin(call.Callee)
	return g.emitOpenCallableArguments(call)
}

func (g *gen) emitOpenCallableArguments(call *ast.FunctionCall) (valType, error) {
	params := []valType{fieldValueType()}
	var arguments []valType
	for _, arg := range call.Arguments {
		leave := g.withoutValueContext()
		carrier, typ, err := g.emitDynamicArgumentShape(arg, fieldValueType())
		if err == nil {
			err = g.emitSemanticValue(carrier)
		}
		leave()
		if err != nil {
			return valType{}, err
		}
		arguments = append(arguments, typ)
		params = append(params, fieldValueType())
	}
	request, err := g.openCallableRequest(call, arguments, false)
	if err != nil {
		return valType{}, err
	}
	return g.emitKernelOperation(func() (valType, error) {
		desc := methodDesc(params, fieldValueType())
		g.a.invokeDynamicIndex(g.a.pool.openCallIndex(desc, openCallableContext{request, len(call.TypeArguments) != 0}), desc)
		return dynamicValueType(), nil
	})
}
