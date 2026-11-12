package graal

func emitIteratorViewClose(pool *constPool, name string, view interfaceView) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: name})
	a.aload(0)
	a.getfield(name, "value", view.value.descriptor())
	if view.iteratorClose != nil {
		g := &gen{a: a}
		typ, _, err := g.invokeMemberCandidate(view.iteratorClose, view.value, nil)
		if err != nil {
			return methodInfo{}, err
		}
		g.discard(typ)
	} else {
		(&gen{a: a}).box(view.value)
		a.invoke(0xb8, generatorRuntimeClass, "closeObject", "(Ljava/lang/Object;)V", false)
	}
	a.retV()
	return a.finish(0x0001, "close", "()V")
}
