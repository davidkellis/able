package graal

import (
	"fmt"
	"strings"
)

const entryTaskClass = "able/prog/Entry"

// The application entry is virtual without being a spawn task: blocking
// operations can unmount, while spawn-only helpers still reject main context.
func emitEntryTaskClass(main *fnSig) ([]byte, error) {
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
	// main's result decides the exit code (spec §15.3): an i32 is the code; a
	// returned Error prints its message and uses its ExitStatus.
	desc, ret := "()V", "V"
	if main != nil && main.desc != "" {
		desc = main.desc
		ret = desc[len("()"):]
	}
	a.invoke(0xb8, programClass, "able_main", desc, false)
	switch {
	case ret == "V":
	case ret == "J":
		a.invoke(0xb8, "able/prog/Diagnostics", "mainReturned", "(J)V", false)
	case strings.HasPrefix(ret, "L") || strings.HasPrefix(ret, "["):
		a.invoke(0xb8, "able/prog/Diagnostics", "mainReturned", "(Ljava/lang/Object;)V", false)
	default:
		return nil, fmt.Errorf("main has an unsupported JVM result %s", ret)
	}
	a.retV()
	run, err := a.finish(0x0001, "run", "()V")
	if err != nil {
		return nil, err
	}
	return (&classImage{name: entryTaskClass, super: "java/lang/Object", interfaces: []string{"java/lang/Runnable"},
		pool: pool, methods: []methodInfo{init, run}}).bytes(), nil
}

// mainResultType is the outcome main returns when its type is a declared union
// of Error and the exit value, such as an imported `Result i32`.
func mainResultType(ret valType) valType {
	layout := allUnions[ret.class]
	if ret.kind != kindUnion || layout == nil || len(layout.variants) != 2 {
		return ret
	}
	for i, variant := range layout.variants {
		if variant.kind == kindInterface && variant.class == errorClass {
			return outcomeType(kindResult, layout.variants[1-i])
		}
	}
	return ret
}

// mainReturnTypeAllowed reports whether main's declared result is permitted by
// spec §15.2: omitted, void, i32, !void or !i32.
func mainReturnTypeAllowed(ret valType) bool {
	if ret.kind == kindResult && ret.elem != nil {
		ret = *ret.elem
	}
	return ret.kind == kindVoid || ret.kind == kindUnit || ret.same(integerType(32, false))
}
