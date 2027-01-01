package clr

import (
	"strconv"
	"strings"
)

// A function that can pause is a runtime async method, which its callers await.
// The program is closed, so which functions those are is known: the pausing ones
// of the C# runtime, and whatever calls one. There is one form of each function
// (v12/design/clr-backend.md, "Tasks"). Pausing methods have a name of their own,
// and adapters stand where both kinds meet:
//
//   - a method that does not pause, called where another that does may be meant,
//   - a method that pauses, called from C# that cannot wait for it,
//   - a method that does not pause, which C# would wait for.

// pausedName is the name of a method in its pausing form.
func pausedName(name string) string { return name + "$p" }

type pauses struct {
	methods map[*Method]bool
	lifted  map[*Method]bool // plain ones, and ones without code, that are called in the pausing form
	keys    map[string]bool  // names and types of those
	calm    map[*Insn]bool   // calls of callbacks that are known not to pause (copies.go)
	plain   map[string]bool  // names and types that are called through an object in the plain form
}

// findPauses says which of the methods that the program reaches can pause, and
// returns the methods to translate.
func (l *linker) findPauses(methods []*Method) []*Method {
	ps := &pauses{calm: map[*Insn]bool{}, lifted: map[*Method]bool{}, keys: map[string]bool{}, plain: map[string]bool{}}
	l.pauses = ps
	l.pausing(methods)
	if len(ps.methods) > 0 {
		methods = l.copyPlain(methods)
	}
	for _, m := range methods {
		b := l.program.Bodies[m]
		for k := range m.Code {
			in := &m.Code[k]
			if in.Op != opInvokeVirtual && in.Op != opInvokeInterface || !l.emitted(in.Ref.Class) || b.Flow.Blocks[b.Flow.Of[k]].order < 0 {
				continue
			}
			if !l.callPauses(b, in) {
				if t := l.program.Find(in.Ref); t != nil {
					ps.plain[t.Name+t.Desc] = true
				}
				continue
			}
			targets, _ := l.program.Targets(b, in)
			if declared := l.program.Find(in.Ref); declared != nil {
				targets = append([]*Method{declared}, targets...)
			}
			for _, t := range targets {
				if !ps.methods[t] {
					ps.lifted[t], ps.keys[t.Name+t.Desc] = true, true
				}
			}
		}
		if ps.methods[m] && b.Effect.Syncs == "" {
			b.Effect.Syncs = "it may pause"
		}
	}
	if len(ps.methods) == 0 {
		return methods
	}
	l.program.pausing = l.callPauses
	l.program.never = func(in *Insn, t *Method) bool { return ps.calm[in] && ps.methods[t] }
	return methods
}

// pausing finds them, from nothing.
func (l *linker) pausing(methods []*Method) {
	ps := l.pauses
	ps.methods = map[*Method]bool{}
	for changed := true; changed; {
		changed = false
		for _, m := range methods {
			if ps.methods[m] || m.Name[0] == '<' {
				continue
			}
			b := l.program.Bodies[m]
			for k := range m.Code {
				if b.Flow.Blocks[b.Flow.Of[k]].order >= 0 && l.callPauses(b, &m.Code[k]) {
					ps.methods[m], changed = true, true
					break
				}
			}
		}
	}
}

// callPauses reports an instruction at which its method may pause.
func (l *linker) callPauses(b *Body, in *Insn) bool {
	switch in.Op {
	case opInvokeStatic, opInvokeSpecial, opInvokeVirtual, opInvokeInterface:
	default:
		return false
	}
	class, name := in.Ref.Class, in.Ref.Name
	if host := l.table.hosts[class+"."+name]; host != "" {
		class, name = hostName(host)
		return l.runtimePauses("C:"+class, name)
	}
	if class == netArray || name == "<init>" {
		return false
	}
	if !l.emitted(class) {
		return l.runtimePauses(l.table.class(class), name)
	}
	if in.Op == opInvokeStatic || in.Op == opInvokeSpecial {
		return l.pauses.methods[l.program.Find(in.Ref)]
	}
	if l.pauses.calm[in] {
		return false
	}
	targets, _ := l.program.Targets(b, in)
	for _, t := range targets {
		if l.pauses.methods[t] && l.reached[t] {
			return true
		}
	}
	return false
}

func (l *linker) runtimePauses(typ, name string) bool {
	g, _ := generic(typ)
	for _, m := range l.manifest.methods[g+" "+name] {
		if m.Pauses {
			return true
		}
	}
	return false
}

// await takes the result of a call that may pause: the method pauses, or the
// thread waits where it cannot.
func (e *emitter) await(how string, m Member) {
	pausing := e.l.pauses.methods[e.m]
	if !pausing {
		e.put("call", "C:able/net/Fiber enter static void")
	}
	e.putCall(how, m)
	if pausing {
		e.put("await", m.Result)
	} else {
		e.put("wait", m.Result)
	}
}

// halves is a call of an operation of the runtime that may pause and has a half
// that never does: the way through that is a plain call.
func (e *emitter) halves(m Member, args []item, risky bool) bool {
	params := m.Params
	if m.Result != "void" {
		params = append(append([]string(nil), params...), "&"+m.Result)
	}
	now, ok := e.l.manifest.Method(m.Type, m.Name+"_now", m.Static, params)
	if !ok {
		return false
	}
	// The values are made once, for both ways.
	values := make([]item, len(args))
	for i, a := range args {
		if i == 0 && !m.Static {
			values[i] = a
			if a.form != inSlot && a.form != inTemp {
				e.push(a, "")
				values[i] = e.temp(a.typ)
			}
			continue
		}
		p := m.Params[i+len(m.Params)-len(args)]
		e.pushStored(a, p)
		values[i] = e.temp(stackType(p))
	}
	push := func() {
		for _, v := range values {
			e.push(v, "")
		}
	}
	done := e.label()
	key := "r" + done
	push()
	if m.Result != "void" {
		e.putLocal("ldloca", key, m.Result)
	}
	if risky {
		e.mark("*" + now.Name)
	}
	e.putCall("call", now)
	e.put("brtrue", done)
	push()
	if risky {
		e.mark("*" + m.Name)
	}
	e.await("call", m)
	if m.Result != "void" {
		e.putLocal("stloc", key, m.Result)
	}
	e.put(":", done)
	if m.Result != "void" {
		e.l.mention(m.Result)
		e.have(item{typ: m.Result, form: inTemp, key: key})
	}
	return true
}

// adapters writes the other forms of a method that something asks for.
func (l *linker) adapters(out *strings.Builder, m *Method, params []string, result string) {
	pausing := l.pauses.methods[m]
	types := strings.Join(append([]string{result}, params...), " ")
	form := func(name, kind, to, take string, enter bool) {
		if m.Static() {
			kind = "static" + kind
		} else {
			kind = "virtual" + kind
		}
		out.WriteString("method " + name + " " + kind + " " + types + "\n")
		n := len(params)
		how, where := "call", " static "
		if !m.Static() {
			n++
			how, where = "callvirt", " instance "
		}
		for i := range n {
			out.WriteString("ldarg " + strconv.Itoa(i) + "\n")
		}
		if enter {
			out.WriteString("call C:able/net/Fiber enter static void\n")
		}
		out.WriteString(how + " C:" + m.Class.Name + " " + to + where + types + "\n")
		if take != "" {
			out.WriteString(take + " " + result + "\n")
		}
		out.WriteString("ret\nend\n")
	}
	if pausing && !m.Static() && l.pauses.plain[m.Name+m.Desc] {
		if _, ok := l.asked(m); !ok {
			form(m.Name, "", pausedName(m.Name), "wait", true)
		}
	}
	if l.pauses.lifted[m] && !pausing && len(m.Code) > 0 {
		form(pausedName(m.Name), "-pausing", m.Name, "", false)
	}
	switch asked, ok := l.asked(m); {
	case !ok:
		if pausing && m.Static() && l.roots[m] {
			form(m.Name, "", pausedName(m.Name), "wait", true)
		}
	// .NET gives a pausing method a twin that returns the value itself. It may
	// not have the name of ours, so the slot is filled by a method of another.
	case asked.Pauses && pausing:
		form(m.Name+"$slot", "-pausing-slot", pausedName(m.Name), "await", false)
	case asked.Pauses:
		form(m.Name+"$slot", "-pausing-slot", m.Name, "", false)
	case pausing:
		form(m.Name, "", pausedName(m.Name), "wait", true)
	}
}

// asked is what an interface of the runtime says of a method.
func (l *linker) asked(m *Method) (Member, bool) {
	if m.Static() || m.Name[0] == '<' || l.program.Classes[m.Class.Name] == nil {
		return Member{}, false
	}
	n, _ := splitDesc(m.Desc)
	for _, face := range l.faces(m.Class.Name) {
		for _, c := range l.manifest.methods["C:"+face+" "+m.Name] {
			if len(c.Params) == len(n) {
				return c, true
			}
		}
	}
	return Member{}, false
}
