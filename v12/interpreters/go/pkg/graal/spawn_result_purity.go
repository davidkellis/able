package graal

// The existing PureCallable proof guarantees a closed, bounded primitive body.
// A primitive result projection adds only bounded checks/conversions: it cannot
// invoke user methods or observe a Future returned by such a body. Other result
// contracts retain the ordinary task wrapper.
func primitiveSpawnResult(want valType) bool {
	return want.numeric() || want.character || want.kind == kindBool || want.kind == kindUnit
}

func (g *gen) emitSpawnResultWrapper(class string, want valType) error {
	construct := func(name string) {
		g.a.newObject(name)
		g.a.dupX1()
		g.a.swap()
		g.a.invoke(0xb7, name, "<init>", "(Ljava/util/concurrent/Callable;)V", true)
	}
	if !primitiveSpawnResult(want) {
		construct(class)
		return nil
	}
	pure := class + "Pure"
	pool := newConstPool()
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: pure})
	a.noteLocal(1, vinfo{kind: vtObject, class: "java/util/concurrent/Callable"})
	a.aload(0)
	a.aload(1)
	a.invoke(0xb7, class, "<init>", "(Ljava/util/concurrent/Callable;)V", true)
	a.retV()
	init, err := a.finish(0x0001, "<init>", "(Ljava/util/concurrent/Callable;)V")
	if err != nil {
		return err
	}
	lambdaClasses = append(lambdaClasses, namedBytes{name: pure, body: (&classImage{name: pure, super: class,
		interfaces: []string{"able/prog/OpenSpawn$PureCallable"}, methods: []methodInfo{init}, pool: pool}).bytes()})
	prefix := append([]vinfo(nil), g.a.stack[:len(g.a.stack)-1]...)
	ordinary, done := g.fresh("spawn_result_ordinary"), g.fresh("spawn_result_ready")
	g.a.dup()
	g.a.instanceof("able/prog/OpenSpawn$PureCallable")
	g.a.ifBranch(0x99, ordinary)
	construct(pure)
	g.a.gotoLabel(done)
	callable := vinfo{kind: vtObject, class: "java/util/concurrent/Callable"}
	g.a.setStack(append(append([]vinfo(nil), prefix...), callable))
	g.a.label(ordinary)
	construct(class)
	g.a.gotoLabel(done)
	g.a.setStack(append(prefix, callable))
	g.a.label(done)
	return nil
}
