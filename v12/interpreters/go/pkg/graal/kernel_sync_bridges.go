package graal

import "able/interpreter-go/pkg/ast"

// Canonical Channel/Mutex methods can also be imported as receiver-first
// functions. They share the same kernel carriers and lowering as member calls.
var syncKernelNames = []string{"send", "receive", "receive_into", "try_send", "try_receive", "await_receive", "await_send", "close", "is_closed", "lock", "unlock", "await_lock"}

func (g *gen) syncKernelCall(call *ast.FunctionCall, qualified bool) (*ast.FunctionCall, valType, bool, error) {
	id, ok := call.Callee.(*ast.Identifier)
	if !ok {
		return nil, valType{}, false, nil
	}
	name := id.Name
	if !qualified {
		if activeGlobals == nil || activeGlobals.functionNames[name] || activeGlobals.bridgeNames[name] == "" {
			return nil, valType{}, false, nil
		}
		if _, bound := g.lookupBinding(name); bound {
			return nil, valType{}, false, nil
		}
		name = activeGlobals.bridgeNames[name]
	}
	known := false
	for _, candidate := range syncKernelNames {
		known = known || name == candidate
	}
	if !known {
		return nil, valType{}, false, nil
	}
	arity := 1
	switch name {
	case "send", "try_send", "receive_into", "await_receive", "await_lock":
		arity = 2
	case "await_send":
		arity = 3
	}
	if len(call.Arguments) != arity || len(call.TypeArguments) != 0 {
		return nil, valType{}, true, g.fail(call, "%s expects %d arguments and no type arguments", name, arity)
	}
	obj, err := g.inferHandleType(call.Arguments[0])
	if err != nil {
		return nil, valType{}, true, err
	}
	if obj.kind != kindChannel && obj.kind != kindMutex {
		return nil, valType{}, true, g.fail(call, "%s needs a kernel Channel or Mutex receiver", name)
	}
	member := ast.NewMemberAccessExpression(call.Arguments[0], ast.NewIdentifier(name))
	return ast.NewFunctionCall(member, call.Arguments[1:], nil, call.IsTrailingLambda), obj, true, nil
}

func (g *gen) syncKernelType(call *ast.FunctionCall, qualified bool) (valType, bool, error) {
	memberCall, obj, found, err := g.syncKernelCall(call, qualified)
	if !found || err != nil {
		return valType{}, found, err
	}
	name := memberCall.Callee.(*ast.MemberAccessExpression).Member.(*ast.Identifier).Name
	typ, err := g.syncMethodType(obj, name, memberCall)
	return typ, true, err
}

func (g *gen) emitSyncKernel(call *ast.FunctionCall, qualified bool) (valType, bool, error) {
	memberCall, obj, found, err := g.syncKernelCall(call, qualified)
	if !found || err != nil {
		return valType{}, found, err
	}
	got, err := g.emitHandle(call.Arguments[0])
	if err != nil {
		return valType{}, true, err
	}
	if err := g.coerce(got, obj, call.Arguments[0]); err != nil {
		return valType{}, true, err
	}
	name := memberCall.Callee.(*ast.MemberAccessExpression).Member.(*ast.Identifier).Name
	typ, err := g.emitSyncMethod(obj, name, memberCall.Arguments, memberCall)
	return typ, true, err
}
