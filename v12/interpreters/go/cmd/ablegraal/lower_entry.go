package main

const entryTaskClass = "able/prog/Entry"

// The application entry is virtual without being a spawn task: blocking
// operations can unmount, while spawn-only helpers still reject main context.
func emitEntryTaskClass() ([]byte, error) {
	pool := newConstPool()
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: entryTaskClass})
	a.aload(0)
	a.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
	a.retV()
	init, err := a.finish(0x0001, "<init>", "()V")
	if err != nil {
		return nil, err
	}
	a = newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: entryTaskClass})
	a.invoke(0xb8, programClass, "$initialize", "()V", false)
	a.invoke(0xb8, programClass, "able_main", "()V", false)
	a.retV()
	run, err := a.finish(0x0001, "run", "()V")
	if err != nil {
		return nil, err
	}
	return (&classImage{name: entryTaskClass, super: "java/lang/Object", interfaces: []string{"java/lang/Runnable"},
		pool: pool, methods: []methodInfo{init, run}}).bytes(), nil
}
