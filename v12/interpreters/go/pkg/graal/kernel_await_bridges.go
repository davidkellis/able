package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

var awaitKernelNames = []string{"__able_await_default", "__able_await_sleep_ms"}
var nativeAwaitClasses map[string]string

type awaitKernelBridge struct {
	operation string
	callback  ast.Expression
	iface     *ifaceLayout
	ret       valType
}

func awaitKernelName(call *ast.FunctionCall, qualified bool) (string, bool) {
	id, ok := call.Callee.(*ast.Identifier)
	if !ok {
		return "", false
	}
	name := id.Name
	if !qualified && activeGlobals != nil {
		if activeGlobals.functionNames[name] {
			return "", false
		}
		if canonical := activeGlobals.bridgeNames[name]; canonical != "" {
			name = canonical
		}
	}
	for _, candidate := range awaitKernelNames {
		if name == candidate {
			return name, true
		}
	}
	return "", false
}

func kernelAwaitInterface(file string, result valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) (*ifaceLayout, valType, error) {
	if kernelHashScope == nil || kernelHashScope.ifaces["Awaitable"] == nil {
		return nil, valType{}, fmt.Errorf("canonical kernel Awaitable is not loaded")
	}
	// A void callback's arm is `Awaitable void`, the type its declared
	// `Awaitable R` result names when R is void.
	if result = valueType(result); result.kind == kindUnit {
		result = valType{kind: kindVoid}
	}
	iface, err := instantiateInterface(file, kernelHashScope.ifaces["Awaitable"], []valType{result}, structs, ifaces)
	if err != nil {
		return nil, valType{}, err
	}
	typ := valType{kind: kindInterface, class: iface.className, arguments: []valType{result}}
	return iface, typ, nil
}

func (g *gen) awaitKernelBridge(call *ast.FunctionCall, qualified bool) (awaitKernelBridge, bool, error) {
	name, known := awaitKernelName(call, qualified)
	if !known {
		return awaitKernelBridge{}, false, nil
	}
	if id, ok := call.Callee.(*ast.Identifier); ok && !qualified {
		if _, local := g.lookupBinding(id.Name); local {
			return awaitKernelBridge{}, false, nil
		}
	}
	arity, operation := 1, "defaultArm"
	if name == "__able_await_sleep_ms" {
		arity, operation = 2, "sleep"
	}
	if len(call.Arguments) != arity || len(call.TypeArguments) != 0 {
		return awaitKernelBridge{}, true, g.fail(call, "%s expects %d arguments and no type arguments", name, arity)
	}
	callback := call.Arguments[arity-1]
	typ, err := g.awaitCallbackType(awaitArmSpec{kind: 1, callback: callback})
	if err != nil {
		return awaitKernelBridge{}, true, err
	}
	iface, ret, err := kernelAwaitInterface(g.file, functionShape(typ).ret, g.structs, g.ifaces)
	return awaitKernelBridge{operation: operation, callback: callback, iface: iface, ret: ret}, true, err
}

func (g *gen) emitAwaitKernelBridge(call *ast.FunctionCall, qualified bool) (valType, bool, error) {
	bridge, found, err := g.awaitKernelBridge(call, qualified)
	if !found || err != nil {
		return valType{}, found, err
	}
	duration := -1
	if bridge.operation == "sleep" {
		got, err := g.emitExpected(call.Arguments[0], longType())
		if err != nil {
			return valType{}, true, err
		}
		if err := g.coerce(got, longType(), call.Arguments[0]); err != nil {
			return valType{}, true, err
		}
		duration = g.totalSlots
		g.totalSlots += 2
		g.a.growLocals(g.totalSlots)
		g.a.lstore(duration)
	}
	if err := g.emitAwaitCallback(awaitArmSpec{kind: 1, callback: bridge.callback}); err != nil {
		return valType{}, true, err
	}
	callback := g.storeAwaitObject(awaitFunctionClass)
	desc := "(Ljava/util/function/Function;)L" + awaitProtocolArmClass + ";"
	if duration >= 0 {
		g.a.lload(duration)
		desc = "(JLjava/util/function/Function;)L" + awaitProtocolArmClass + ";"
	}
	g.a.aload(callback)
	g.a.invoke(0xb8, "able/prog/AwaitBuiltins", bridge.operation, desc, false)
	arm := g.storeAwaitObject(awaitProtocolArmClass)
	class, err := g.nativeAwaitClass(bridge.iface)
	if err != nil {
		return valType{}, true, err
	}
	g.a.newObject(class)
	g.a.dup()
	g.a.aload(arm)
	g.a.invoke(0xb7, class, "<init>", "(L"+awaitProtocolArmClass+";)V", true)
	return bridge.ret, true, nil
}
