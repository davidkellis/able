package graal

import "able/interpreter-go/pkg/ast"

// awaitableOutput is R when typ is the kernel's `Awaitable R`.
func awaitableOutput(typ valType) (valType, bool) {
	if typ.kind != kindInterface || kernelHashScope == nil {
		return valType{}, false
	}
	template, layout := kernelHashScope.ifaces["Awaitable"], allIfaces[typ.class]
	if template == nil || layout == nil || layout.template != template || len(layout.args) != 1 {
		return valType{}, false
	}
	return layout.args[0], true
}

// keepsFutureHandle reports contexts that take a task handle itself rather
// than the task's value: `Future T`, and `Awaitable T`, which every handle
// implements (§12.3.2, §12.6).
func keepsFutureHandle(want valType) bool {
	if want.kind == kindFuture {
		return true
	}
	_, awaitable := awaitableOutput(want)
	return awaitable
}

func futureIsAwaitable(got, want valType) bool {
	if got.kind != kindFuture {
		return false
	}
	output, awaitable := awaitableOutput(want)
	return awaitable && valueType(got.futureResult()).same(valueType(output))
}

// emitFutureAwaitable wraps the handle on the stack as an await arm.
func (g *gen) emitFutureAwaitable(got, want valType, at ast.Node) error {
	output, _ := awaitableOutput(want)
	iface, result, err := kernelAwaitInterface(g.file, output, g.structs, g.ifaces)
	if err != nil {
		return err
	}
	if !result.same(want) {
		return g.fail(at, "Future does not implement this Awaitable")
	}
	class, err := g.nativeAwaitClass(iface)
	if err != nil {
		return err
	}
	handle := g.storeAwaitObject(got.class)
	g.emitNativeAwaitFromSlot(handle, got)
	arm := g.storeAwaitObject(awaitProtocolArmClass)
	g.a.newObject(class)
	g.a.dup()
	g.a.aload(arm)
	g.a.invoke(0xb7, class, "<init>", "(L"+awaitProtocolArmClass+";)V", true)
	return nil
}
