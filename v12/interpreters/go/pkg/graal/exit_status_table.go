package graal

import (
	"sort"
	"strings"
)

const exitStatusTableClass = "able/prog/ExitStatusTable"

func exitStatusInterface(iface *ifaceLayout) bool {
	return iface.name == "ExitStatus" || strings.HasSuffix(iface.className, "_ExitStatus")
}

// makeExitStatusViews makes the views that ExitStatusTable needs.
func makeExitStatusViews(structs map[string]*structLayout) {
	for _, layout := range allImplementationLayouts(structs) {
		if layout.primitiveType != nil {
			continue
		}
		for _, iface := range distinctImplementations(layoutImplementations(layout)) {
			if exitStatusInterface(iface) && iface.implementation.target.same(layoutSelfType(layout)) {
				implementationView(layout, iface)
			}
		}
	}
}

// emitExitStatusTable builds ExitStatusTable.exitStatus(Object): the
// exit_code() of an error that ends the program when its type implements
// ExitStatus, otherwise 1 (spec §15.3). Diagnostics calls it at exit.
func emitExitStatusTable(views map[string]interfaceView) ([]byte, error) {
	var names []string
	for name, view := range views {
		if view.iface == nil || view.value.kind != kindStruct || view.value.class == "" {
			continue
		}
		if exitStatusInterface(view.iface) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	pool := newConstPool()
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: "java/lang/Object"})
	for i, name := range names {
		view := views[name]
		next := "next" + string(rune('a'+i%26)) + strings.Repeat("_", i/26)
		a.aload(0)
		a.instanceof(view.value.class)
		a.ifBranch(0x99, next)
		a.newObject(name)
		a.dup()
		a.aload(0)
		a.checkcast(view.value.class)
		a.invoke(0xb7, name, "<init>", "(L"+view.value.class+";)V", true)
		a.invokeInterface(view.iface.className, "exit_code", "()J")
		a.l2i()
		a.ireturn()
		a.setStack(nil)
		a.label(next)
	}
	a.iconst(1)
	a.ireturn()
	method, err := a.finish(0x0009, "exitStatus", "(Ljava/lang/Object;)I")
	if err != nil {
		return nil, err
	}
	return (&classImage{name: exitStatusTableClass, super: "java/lang/Object", pool: pool, methods: []methodInfo{method}}).bytes(), nil
}
