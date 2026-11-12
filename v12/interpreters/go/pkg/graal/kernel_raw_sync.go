package graal

import "able/interpreter-go/pkg/ast"

const rawSyncClass = "able/prog/RawSync"

var rawSyncNames = map[string]string{
	"__able_channel_new": "channelNew", "__able_channel_send": "channelSend",
	"__able_channel_receive": "channelReceive", "__able_channel_try_send": "channelTrySend",
	"__able_channel_try_receive": "channelTryReceive", "__able_channel_close": "channelClose",
	"__able_channel_is_closed": "channelIsClosed", "__able_mutex_new": "mutexNew",
	"__able_mutex_lock": "mutexLock", "__able_mutex_unlock": "mutexUnlock",
	"__able_channel_await_try_recv": "channelAwaitReceive",
	"__able_channel_await_try_send": "channelAwaitSend", "__able_mutex_await_lock": "mutexAwaitLock",
}

type rawSyncBridge struct {
	method    string
	params    []valType
	ret       valType
	awaitKind int
	callback  valType
	iface     *ifaceLayout
}

func (g *gen) rawSyncMethod(call *ast.FunctionCall, qualified bool) (string, string) {
	id, ok := call.Callee.(*ast.Identifier)
	if !ok {
		return "", ""
	}
	name := id.Name
	if !qualified {
		if _, bound := g.lookupBinding(name); bound {
			return "", ""
		}
		if activeGlobals != nil {
			if activeGlobals.functionNames[name] {
				return "", ""
			}
			if canonical := activeGlobals.bridgeNames[name]; canonical != "" {
				name = canonical
			}
		}
	}
	return name, rawSyncNames[name]
}

func (g *gen) rawSyncBridge(call *ast.FunctionCall, qualified bool) (rawSyncBridge, bool, error) {
	name, method := g.rawSyncMethod(call, qualified)
	if method == "" {
		return rawSyncBridge{}, false, nil
	}
	if method == "channelAwaitReceive" || method == "channelAwaitSend" || method == "mutexAwaitLock" {
		bridge, err := g.rawAwaitBridge(call, method)
		return bridge, true, err
	}
	bridge := rawSyncBridge{method: method, params: []valType{longType()}, ret: valType{kind: kindVoid}}
	switch method {
	case "channelNew":
		bridge.ret = longType()
	case "mutexNew":
		bridge.params, bridge.ret = nil, longType()
	case "channelSend", "channelTrySend":
		bridge.params = append(bridge.params, fieldValueType())
		if method == "channelTrySend" {
			bridge.ret = boolType()
		}
	case "channelReceive", "channelTryReceive":
		bridge.ret = fieldValueType()
	case "channelIsClosed":
		bridge.ret = boolType()
	}
	if len(call.TypeArguments) != 0 || len(call.Arguments) != len(bridge.params) {
		return bridge, true, g.fail(call, "%s expects %d arguments and no type arguments", name, len(bridge.params))
	}
	return bridge, true, nil
}

func (g *gen) emitRawSync(call *ast.FunctionCall, bridge rawSyncBridge) (valType, error) {
	method := bridge.method
	owner := rawSyncClass
	if bridge.awaitKind != 0 {
		var err error
		owner, err = g.rawAwaitFactory(bridge)
		if err != nil {
			return valType{}, err
		}
		method = "make"
	}
	return g.emitKernelOperation(func() (valType, error) {
		for index, arg := range call.Arguments {
			parameter := bridge.params[index]
			if parameter.kind == kindFieldValue {
				got, err := g.emitExpr(arg)
				if err != nil {
					return valType{}, err
				}
				if err := g.emitSemanticValue(got); err != nil {
					return valType{}, err
				}
				continue
			}
			got, err := g.emitExpected(arg, parameter)
			if err != nil {
				return valType{}, err
			}
			if err := g.coerce(got, parameter, arg); err != nil {
				return valType{}, err
			}
		}
		g.a.invoke(0xb8, owner, method, methodDesc(bridge.params, bridge.ret), false)
		if bridge.ret.kind == kindFieldValue {
			g.emitSemanticNilFallback()
		}
		return bridge.ret, nil
	})
}
