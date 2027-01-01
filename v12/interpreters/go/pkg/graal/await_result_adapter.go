package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// emitAwaitResultAdapter makes an arm on the stack give `to`. An arm of a task
// gives what `value()` gives: a failure is a value, not raised.
// Runtime arms transport boxed values, but joins still use the shared Able
// coercion rules (including option/result tags and interface evidence).
func (g *gen) emitAwaitResultAdapter(from, to valType, at ast.Node) error {
	if from.same(to) {
		return nil
	}
	class := fmt.Sprintf("able/prog/AwaitResult_%d", len(lambdaClasses))
	body, err := g.awaitResultClass(class, from, to, at)
	if err != nil {
		return err
	}
	lambdaClasses = append(lambdaClasses, namedBytes{name: class, body: body})
	g.a.newObject(class)
	g.a.dupX1()
	g.a.swap()
	g.a.invoke(0xb7, class, "<init>", "(L"+awaitProtocolArmClass+";)V", true)
	return nil
}

func (g *gen) awaitResultClass(class string, from, to valType, at ast.Node) ([]byte, error) {
	pool := newConstPool()
	init := newAssembler(pool)
	init.noteLocal(0, vinfo{kind: vtObject, class: class})
	init.noteLocal(1, vinfo{kind: vtObject, class: awaitProtocolArmClass})
	init.aload(0)
	init.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
	init.aload(0)
	init.aload(1)
	init.putfield(class, "arm", "L"+awaitProtocolArmClass+";")
	init.retV()
	constructor, err := init.finish(0x0001, "<init>", "(L"+awaitProtocolArmClass+";)V")
	if err != nil {
		return nil, err
	}
	methods := []methodInfo{constructor}
	for _, entry := range []struct{ name, desc string }{
		{"isReady", "()Z"}, {"isDefault", "()Z"},
		{"register", "(Ljava/lang/Runnable;)Ljava/lang/Runnable;"}, {"commit", "()Ljava/lang/Object;"},
	} {
		a := newAssembler(pool)
		a.noteLocal(0, vinfo{kind: vtObject, class: class})
		if entry.name == "register" {
			a.noteLocal(1, vinfo{kind: vtObject, class: javaRunnableClass})
		}
		a.aload(0)
		a.getfield(class, "arm", "L"+awaitProtocolArmClass+";")
		if entry.name == "register" {
			a.aload(1)
		}
		if entry.name != "commit" {
			a.invokeInterface(awaitProtocolArmClass, entry.name, entry.desc)
		} else {
			if from.kind == kindFuture {
				if err := g.taskArmResult(a, from, to, at); err != nil {
					return nil, err
				}
				method, err := a.finish(0x0001, entry.name, entry.desc)
				if err != nil {
					return nil, err
				}
				methods = append(methods, method)
				continue
			}
			a.invokeInterface(awaitProtocolArmClass, entry.name, entry.desc)
			a.dup()
			a.invoke(0xb8, futuresClass, "awaitRetry", "(Ljava/lang/Object;)Z", false)
			a.ifBranch(0x99, "convert")
			a.areturn()
			a.setStack([]vinfo{{kind: vtObject, class: "java/lang/Object"}})
			a.label("convert")
			context := g.awaitAdapterContext(a)
			context.unbox(from)
			if err := context.convertBoundaryValue(from, to, at); err != nil {
				return nil, err
			}
			context.box(to)
		}
		if entry.desc == "()Z" {
			a.ireturn()
		} else {
			a.areturn()
		}
		method, err := a.finish(0x0001, entry.name, entry.desc)
		if err != nil {
			return nil, err
		}
		methods = append(methods, method)
	}
	return (&classImage{name: class, super: "java/lang/Object", access: 0x0031, pool: pool,
		interfaces: []string{awaitProtocolArmClass}, fields: []fieldInfo{{access: 0x0012, name: "arm", desc: "L" + awaitProtocolArmClass + ";"}}, methods: methods}).bytes(), nil
}

// taskArmResult finishes `commit` for the arm of a task, which is on the stack.
func (g *gen) taskArmResult(a *assembler, task, to valType, at ast.Node) error {
	a.checkcast(armClass)
	a.getfield(armClass, "carrier", "Ljava/lang/Object;")
	a.checkcast(futureClass)
	context := g.awaitAdapterContext(a)
	from, err := context.emitFutureValue(task.futureResult())
	if err != nil {
		return err
	}
	if err := context.convertBoundaryValue(from, to, at); err != nil {
		return err
	}
	context.box(to)
	a.areturn()
	return nil
}
