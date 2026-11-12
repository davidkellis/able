package graal

import "able/interpreter-go/pkg/ast"

func nativeAwaitMethod(obj valType, name string) bool {
	return (obj.kind == kindChannel && (name == "await_receive" || name == "await_send")) ||
		(obj.kind == kindMutex && name == "await_lock")
}

func (g *gen) nativeAwaitMethodType(obj valType, name string, at ast.Node) (valType, bool, error) {
	if !nativeAwaitMethod(obj, name) {
		return valType{}, false, nil
	}
	call, ok := at.(*ast.FunctionCall)
	if !ok {
		return valType{}, true, g.fail(at, "native await method needs a call")
	}
	spec, err := g.awaitArm(call)
	if err != nil {
		return valType{}, true, err
	}
	callback, err := g.awaitCallbackType(spec)
	if err != nil {
		return valType{}, true, err
	}
	_, result, err := kernelAwaitInterface(g.file, functionShape(callback).ret, g.structs, g.ifaces)
	return result, true, err
}

// Channel/Mutex are kernel carriers. Their await constructors use the same
// nominal Awaitable interface as source-defined arms and preserve receiver order.
func (g *gen) emitNativeAwaitMethod(obj valType, name string, args []ast.Expression, at ast.Node) (valType, error) {
	receiver := g.storeAwaitObject(obj.class)
	call, ok := at.(*ast.FunctionCall)
	if !ok {
		return valType{}, g.fail(at, "native await method needs a call")
	}
	spec, err := g.awaitArm(call)
	if err != nil {
		return valType{}, err
	}
	callbackType, err := g.awaitCallbackType(spec)
	if err != nil {
		return valType{}, err
	}
	iface, result, err := kernelAwaitInterface(g.file, functionShape(callbackType).ret, g.structs, g.ifaces)
	if err != nil {
		return valType{}, err
	}
	if spec.kind == 3 {
		got, err := g.emitExpected(args[0], *obj.elem)
		if err != nil {
			return valType{}, err
		}
		if err := g.coerce(got, *obj.elem, args[0]); err != nil {
			return valType{}, err
		}
		g.box(*obj.elem)
	} else {
		g.a.aconstNull()
		g.a.checkcast("java/lang/Object")
	}
	payload := g.storeAwaitObject("java/lang/Object")
	if err := g.emitAwaitCallback(spec); err != nil {
		return valType{}, err
	}
	callback := g.storeAwaitObject(awaitFunctionClass)
	g.a.newObject(armClass)
	g.a.dup()
	g.a.iconst(spec.kind)
	g.a.aload(receiver)
	g.a.aload(payload)
	g.a.aload(callback)
	g.a.invoke(0xb7, armClass, "<init>", "(ILjava/lang/Object;Ljava/lang/Object;Ljava/util/function/Function;)V", true)
	arm := g.storeAwaitObject(awaitProtocolArmClass)
	class, err := g.nativeAwaitClass(iface)
	if err != nil {
		return valType{}, err
	}
	g.a.newObject(class)
	g.a.dup()
	g.a.aload(arm)
	g.a.invoke(0xb7, class, "<init>", "(L"+awaitProtocolArmClass+";)V", true)
	return result, nil
}
