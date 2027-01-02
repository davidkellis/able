package graal

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
)

// Late bodies: where other code may call into a program at run time, a pruned
// function keeps its entry in Program. The entry's first call compiles the
// body from the program's retained source, in a helper that uses the program's
// own classes, package variables and host code (dynruntime/LateBodies.java).

const lateBodiesClass = "able/prog/LateBodies"
const lateBodiesPath = "META-INF/able-jvm-late-bodies"

// lateRequestPath holds the request a program was compiled for. A body it
// leaves out can belong to a type only that request creates, so the helper
// that compiles the body repeats the request.
const lateRequestPath = "META-INF/able-jvm-late-request"
const lateRequest = "$late" // the name of a request for late bodies alone

type lateBodies struct {
	functions []*fnSig
	entries   map[string]bool // emitted entries by JVM name
	seen      map[string]bool
	lowered   []*fnSig // functions whose bodies Program has
}

func (l *lateBodies) add(fn *fnSig) {
	if l == nil || l.seen[fn.jvm] {
		return
	}
	if l.seen == nil {
		l.seen = map[string]bool{}
	}
	l.seen[fn.jvm] = true
	l.functions = append(l.functions, fn)
}

func (l *lateBodies) has(name string) bool { return l != nil && l.entries[name] }

// keepsEntries reports a program other code can call into at run time. Its
// classes must then be complete: every class one of them names is emitted.
func (p *deadCodePlan) keepsEntries() bool { return p != nil && p.late != nil }

// lateTarget reports the function whose body this compilation was asked for.
func lateTarget(fn *fnSig) bool {
	return incomingDynamicGeneric != nil && slices.Contains(incomingDynamicGeneric.Late, fn.jvm)
}

// narrowRequest reports a request for functions of a program that is already
// compiled: it lowers only what they reach. A request for late bodies repeats
// the compilation that left them out, whose code may be what instantiates
// them.
func narrowRequest() bool {
	request := incomingDynamicGeneric
	return request != nil && request.Name != lateRequest && request.Captured == nil && request.Polymorphic == nil
}

// requestedNames are the functions and types a run-time request names.
func requestedNames() []string {
	var names []string
	for _, demand := range incomingInterfaceDemands {
		names = append(names, demand.Method)
	}
	if request := incomingDynamicGeneric; request != nil {
		names = append(names, request.Name)
		names = append(names, request.LateNames...)
		for _, nominal := range request.Nominals {
			names = append(names, nominal.Name)
		}
	}
	return names
}

// emitLateEntries adds the entries of the functions pruned so far.
func (g *gen) emitLateEntries(methods *[]methodInfo) error {
	if activeDeadCode == nil || activeDeadCode.late == nil {
		return nil
	}
	late := activeDeadCode.late
	late.entries = map[string]bool{}
	for i := 0; i < len(late.functions); i++ {
		fn := late.functions[i]
		if _, err := g.functionReturn(fn); err != nil {
			return err
		}
		// Reflection on Program loads every class its descriptors name.
		for _, typ := range append([]valType{fn.ret}, fn.params...) {
			noteArrayType(g.arrays, typ)
		}
		method, err := emitLateEntry(g.a.pool, fn)
		if err != nil {
			return err
		}
		*methods = append(*methods, method)
		late.entries[fn.jvm] = true
		scopedCallsNeeded = true
	}
	return nil
}

func emitLateEntry(pool *constPool, fn *fnSig) (methodInfo, error) {
	a := newAssembler(pool)
	g := &gen{a: a}
	slot := 0
	for _, typ := range fn.params {
		a.noteLocal(slot, typ.vinfo())
		g.load(slot, typ)
		slot += typ.slots()
	}
	a.invokeDynamicIndex(pool.lateBodyIndex(fn.jvm, fn.desc), fn.desc)
	switch fn.ret.kind {
	case kindVoid:
		a.retV()
	case kindLong:
		a.lreturn()
	case kindBool:
		a.ireturn()
	case kindFloat, kindDouble:
		a.floatReturn(fn.ret.vinfo())
	default:
		a.areturn()
	}
	return a.finish(0x0009, fn.jvm, fn.desc)
}

// lateBodyIndex names the wanted body by the call's own name and type, so all
// entries share one bootstrap.
func (p *constPool) lateBodyIndex(name, desc string) int {
	if p.lateBootstrap == 0 {
		ref := p.methodRef(lateBodiesClass, "bootstrap",
			"(Ljava/lang/invoke/MethodHandles$Lookup;Ljava/lang/String;Ljava/lang/invoke/MethodType;)Ljava/lang/invoke/CallSite;")
		var handle [3]byte
		handle[0] = 6
		binary.BigEndian.PutUint16(handle[1:], uint16(ref))
		p.bootstraps = append(p.bootstraps, bootstrapMethod{handle: p.addRefs(15, handle[:], 1, ref)})
		p.lateBootstrap = len(p.bootstraps)
	}
	var body [4]byte
	binary.BigEndian.PutUint16(body[:2], uint16(p.lateBootstrap-1))
	natIndex := p.nameAndType(name, desc)
	binary.BigEndian.PutUint16(body[2:], uint16(natIndex))
	return p.addRefs(18, body[:], 1, natIndex)
}

// lateBodiesMetadata tells the runtime how to ask for each body: its source
// name, the type that owns it, and whether a loaded program has it already.
func lateBodiesMetadata(classes map[string][]byte) error {
	if !activeDeadCode.keepsEntries() || len(activeDeadCode.late.entries) == 0 {
		return nil
	}
	if incomingDynamicGeneric != nil {
		request, err := json.Marshal(incomingDynamicGeneric)
		if err != nil {
			return err
		}
		classes[lateRequestPath] = request
	}
	var rows []string
	for _, fn := range activeDeadCode.late.functions {
		if !activeDeadCode.late.entries[fn.jvm] {
			continue
		}
		owner := ""
		if fn.self.kind == kindStruct {
			if layout := allStructs[fn.self.class]; layout != nil {
				owner = deadCodeStructName(layout)
			}
		}
		linked := ""
		if activeDeadCode.links(fn) {
			linked = "linked"
		}
		rows = append(rows, fmt.Sprintf("%s\t%s\t%s\t%s", fn.jvm, fn.fn.ID.Name, owner, linked))
	}
	sort.Strings(rows)
	classes[lateBodiesPath] = []byte("ABLE-JVM-LATE-BODIES-1\n" + strings.Join(rows, "\n") + "\n")
	return nil
}
