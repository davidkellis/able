package graal

import "able/interpreter-go/pkg/ast"

// receiveArm is the kind of an await arm that receives from a channel.
const receiveArm = 2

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

func futureIsAwaitable(got, want valType) bool {
	if got.kind != kindFuture {
		return false
	}
	output, awaitable := awaitableOutput(want)
	return awaitable && futureValueType(got.futureResult()).same(output)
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
	g.emitNativeAwaitFromSlot(0, handle, got)
	if err := g.emitAwaitResultAdapter(got, output, at); err != nil {
		return err
	}
	arm := g.storeAwaitObject(awaitProtocolArmClass)
	g.a.newObject(class)
	g.a.dup()
	g.a.aload(arm)
	g.a.invoke(0xb7, class, "<init>", "(L"+awaitProtocolArmClass+";)V", true)
	return nil
}

// taskHint ends a message about operands of these types with how to get the
// result of a task among them.
func taskHint(types ...valType) string {
	for _, typ := range types {
		if typ.kind == kindFuture {
			return ": `task.value()` waits for the result of a task"
		}
	}
	return ""
}
