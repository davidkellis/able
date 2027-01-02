package clr

import (
	"sort"
	"strings"
)

// Program is a whole program: nothing outside it but Java's own classes.
type Program struct {
	Classes  map[string]*Class
	Bodies   map[*Method]*Body
	byName   map[string][]*Method // instance methods by name and type
	targets  map[Ref][]*Method    // what calls through classes and interfaces may run
	subtypes map[string][]string
	Sites    *siteTable
	host     func(Ref) (Effect, bool)  // what functions say that have one body for each platform
	foreign  func(class string) bool   // classes that the .NET runtime has
	pausing  func(*Body, *Insn) bool   // calls that may pause (pauses.go)
	never    func(*Insn, *Method) bool // targets that a call does not have, though its type does (copies.go)
	longer   map[*Method]bool          // whose loops take longer functions (exact.go)
}

// Body is a method with its flow, its values and what it does to others.
type Body struct {
	Method *Method
	Flow   *Flow
	Values *Values
	Effect Effect
}

// Effect is what a call of a method may do to objects that its caller knows.
// The texts say why.
type Effect struct {
	Resizes map[string]string // classes of arrays whose size or storage it may change
	Grows   map[int]string    // the same, of a parameter
	Stores  map[string]string // classes of arrays whose elements it may replace
	Beyond  map[string]string // classes of arrays that a write behind the end may have grown
	Writes  map[string]string // fields, as Class.name
	Keeps   map[int]bool      // parameters it may store somewhere or return
	Touches map[int]bool      // array parameters whose elements it uses, outside loops
	Syncs   string            // it may wait for or receive from another task
	Unknown string            // it may run code that nobody knows
	Fresh   bool              // its result is a new object
	Small   bool              // without loops, and short
	Raises  bool              // it may raise an error
	Natural bool              // its result is a number and not negative
}

const (
	arrayPrefix = "able/prog/Array_"
	netPackage  = "able/net/" // neutral operations (pkg/graal/neutral_results.go)
	netArray    = netPackage + "Array"
)

func arrayClass(name string) bool { return strings.HasPrefix(name, arrayPrefix) }

// syncClasses are where tasks meet: what one wrote before, another sees after
// (spec 12.1.1). Futures.poll lets others run but orders nothing.
var syncClasses = []string{"Chan", "ChannelState", "ChannelBuffer", "BufferedChannel", "ChannelAwait", "Mutex", "RawSync", "Await", "Futures$Task", "NativeTasks"}

func syncMethod(ref Ref) bool {
	name, ok := strings.CutPrefix(ref.Class, "able/prog/")
	if !ok {
		return ref.Class == "java/lang/Thread" && ref.Name == "join" || ref.Class == "java/util/concurrent/locks/LockSupport"
	}
	for _, c := range syncClasses {
		if name == c || c == "Await" && strings.HasPrefix(name, c) {
			return ref.Name != "<init>" && ref.Name != "<clinit>"
		}
	}
	return name == "Futures" && (strings.Contains(ref.Name, "await") || strings.Contains(ref.Name, "value") || strings.Contains(ref.Name, "status") || ref.Name == "flush" || ref.Name == "yield")
}

// outside reports parts of the runtime that touch no object of the program:
// they print, and let other tasks run.
func outside(ref Ref) bool {
	name := strings.SplitN(strings.TrimPrefix(ref.Class, "able/prog/"), "$", 2)[0]
	return name == "Console" || name == "Diagnostics" || name == "DeepStacks" || name == "Futures" && ref.Name == "poll"
}

func NewProgram(classes []*Class, sites *siteTable, host func(Ref) (Effect, bool)) (*Program, error) {
	p := &Program{Classes: map[string]*Class{}, Bodies: map[*Method]*Body{}, byName: map[string][]*Method{}, targets: map[Ref][]*Method{}, longer: map[*Method]bool{}, subtypes: map[string][]string{}, Sites: sites, host: host}
	for _, c := range classes {
		p.Classes[c.Name] = c
		for _, s := range append([]string{c.Super}, c.Interfaces...) {
			p.subtypes[s] = append(p.subtypes[s], c.Name)
		}
		for _, m := range c.Methods {
			if !m.Static() {
				p.byName[m.Name+arguments(m.Desc)] = append(p.byName[m.Name+arguments(m.Desc)], m)
			}
			if len(m.Code) == 0 {
				continue
			}
			sites.mark(m)
			f := NewFlow(m)
			v, err := NewValues(f)
			if err != nil {
				return nil, err
			}
			p.Bodies[m] = &Body{Method: m, Flow: f, Values: v, Effect: Effect{Resizes: map[string]string{}, Grows: map[int]string{}, Stores: map[string]string{},
				Beyond: map[string]string{}, Writes: map[string]string{}, Keeps: map[int]bool{}, Touches: map[int]bool{}, Small: len(m.Code) <= 120 && len(f.Loops) == 0, Fresh: true}}
		}
	}
	p.solve()
	return p, nil
}

// arguments is a descriptor without its result. Calls are matched without it:
// lowered for .NET, a call of pop returns an able.net.Option, while the class
// in the jar is the JVM's and returns an Outcome.
func arguments(desc string) string { return desc[:strings.IndexByte(desc, ')')+1] }

// Find looks a method up in a class and those above it.
// Methods of an interface may differ in the result alone; otherwise the one with
// these arguments is meant, whatever it returns.
func (p *Program) Find(ref Ref) *Method {
	if m := p.find(ref, func(desc string) bool { return desc == ref.Desc }); m != nil {
		return m
	}
	return p.find(ref, func(desc string) bool { return arguments(desc) == arguments(ref.Desc) })
}

func (p *Program) find(ref Ref, fits func(desc string) bool) *Method {
	for name := ref.Class; name != ""; {
		c := p.Classes[name]
		if c == nil {
			return nil
		}
		for _, m := range c.Methods {
			if m.Name == ref.Name && fits(m.Desc) {
				return m
			}
		}
		for _, i := range c.Interfaces {
			if m := p.find(Ref{i, ref.Name, ref.Desc}, fits); m != nil {
				return m
			}
		}
		name = c.Super
	}
	return nil
}

func (p *Program) below(name string, seen map[string]bool) {
	if seen[name] {
		return
	}
	seen[name] = true
	for _, s := range p.subtypes[name] {
		p.below(s, seen)
	}
}

// Targets are the methods that a call may run. known is false when there may
// be others.
func (p *Program) Targets(b *Body, in *Insn) (targets []*Method, known bool) {
	if b.Method.Class.Name == "able/prog/StringStorage" && in.Ref.Class == "java/lang/invoke/MethodHandle" {
		return nil, true // methods of java.lang.String
	}
	switch in.Op {
	case opInvokeStatic, opInvokeSpecial:
		if m := p.Find(in.Ref); m != nil {
			return []*Method{m}, true
		}
		return nil, !strings.HasPrefix(in.Ref.Class, "able/prog/")
	case opInvokeVirtual, opInvokeInterface:
		if p.Classes[in.Ref.Class] == nil {
			return p.callbacks(in)
		}
		if found, ok := p.targets[in.Ref]; ok {
			return found, len(found) > 0
		}
		seen := map[string]bool{}
		p.below(in.Ref.Class, seen)
		for _, m := range p.byName[in.Ref.Name+arguments(in.Ref.Desc)] {
			if seen[m.Class.Name] && len(m.Code) > 0 {
				targets = append(targets, m)
			}
		}
		if m := p.Find(in.Ref); m != nil && !seen[m.Class.Name] && len(m.Code) > 0 {
			targets = append(targets, m)
		}
		p.targets[in.Ref] = targets
		return targets, len(targets) > 0 // a call that finds nothing is not one that does nothing
	case opInvokeDynamic:
		switch {
		case in.Boot.Class == "java/lang/invoke/StringConcatFactory", in.Boot.Class == "java/lang/runtime/ObjectMethods", in.Boot.Class == "java/lang/invoke/LambdaMetafactory":
			return nil, true
		case in.Ref.Name == "pollingEnabled":
			return nil, true
		case strings.HasPrefix(in.Ref.Desc, "()"):
			return nil, true // a value of another package
		}
		return nil, false
	}
	return nil, true
}

// callbacks are the methods of the program that a method of Java may call:
// those of java.lang.Object, and those of a function it is given.
func (p *Program) callbacks(in *Insn) ([]*Method, bool) {
	switch in.Ref.Name {
	case "toString", "equals", "hashCode", "compareTo", "run", "call", "apply", "compare", "accept", "get", "test":
		var targets []*Method
		if p.Classes[in.Ref.Class] == nil && in.Ref.Class != "java/lang/Object" && !strings.HasPrefix(in.Ref.Class, "java/util/function/") &&
			in.Ref.Class != "java/lang/Runnable" && in.Ref.Class != "java/util/concurrent/Callable" && in.Ref.Class != "java/util/Comparator" && in.Ref.Class != "java/lang/Comparable" {
			return nil, true
		}
		for _, m := range p.byName[in.Ref.Name+arguments(in.Ref.Desc)] {
			if len(m.Code) > 0 && m.Class.Name != "able/prog/Entry" { // it starts the program
				targets = append(targets, m)
			}
		}
		return targets, true
	}
	if in.Ref.Class == "java/lang/invoke/MethodHandle" || in.Ref.Class == "java/lang/reflect/Method" {
		return nil, false
	}
	return nil, true
}

// Real follows choices that have only one thing to choose from.
func Real(v *Value) *Value {
	if v != nil && v.choice() && v.same != nil {
		return v.same
	}
	return v
}

// fresh reports a value that is an object made by this method since it began.
func (p *Program) fresh(b *Body, v *Value) bool {
	v = Real(v)
	if v == nil || v.Insn < 0 {
		return false
	}
	in := &b.Method.Code[v.Insn]
	switch in.Op {
	case opNew, opNewArray, opANewArray, opMultiNewArray:
		return true
	case opInvokeStatic, opInvokeVirtual, opInvokeSpecial, opInvokeInterface:
		targets, known := p.Targets(b, in)
		if !known || len(targets) == 0 {
			return false
		}
		for _, t := range targets {
			if tb := p.Bodies[t]; tb == nil || !tb.Effect.Fresh {
				return false
			}
		}
		return true
	}
	return false
}

// CallEffect tells what an instruction does, a call's targets included, and
// which values of this method it resizes.
type CallEffect struct {
	Effect
	Values map[*Value]string // arrays it may resize, by value
	Kept   []*Value
}

func (p *Program) effectOf(b *Body, k int, each func(e *CallEffect)) {
	in := &b.Method.Code[k]
	switch in.Op {
	case opPutfield, opPutstatic, 0x53, 0xb0, opAthrow, opInvokeStatic, opInvokeVirtual, opInvokeSpecial, opInvokeInterface, opInvokeDynamic:
	default:
		return
	}
	takes := b.Values.Takes[k]
	e := &CallEffect{Values: map[*Value]string{}}
	e.Resizes, e.Stores, e.Writes, e.Beyond = map[string]string{}, map[string]string{}, map[string]string{}, map[string]string{}
	where := b.Method.Name
	switch in.Op {
	case opPutfield:
		obj := Real(takes[0])
		if arrayClass(in.Ref.Class) && (in.Ref.Name == "size" || in.Ref.Name == "data") {
			e.Values[obj] = in.Ref.Name + " is set"
		}
		if !p.fresh(b, obj) && !(b.Method.Name == "<init>" && obj == b.Values.Params[0]) {
			e.Writes[in.Ref.Class+"."+in.Ref.Name] = where
		}
		e.Kept = append(e.Kept, takes[1])
	case opPutstatic:
		e.Writes[in.Ref.Class+"."+in.Ref.Name] = where
		e.Kept = append(e.Kept, takes[0])
	case 0x53: // aastore
		e.Kept = append(e.Kept, takes[2])
		if c := p.storageOf(b, takes[0]); c != "" {
			e.Stores[c] = where
		}
	case 0xb0, opAthrow:
		e.Kept = append(e.Kept, takes[0])
	case opInvokeStatic, opInvokeVirtual, opInvokeSpecial, opInvokeInterface, opInvokeDynamic:
		if outside(in.Ref) {
			break
		}
		if in.Ref.Class == netArray && in.Ref.Name == "put" {
			e.Stores[classOf(takes[0].Desc)] = where
		}
		if syncMethod(in.Ref) {
			e.Syncs = short(in.Ref.Class) + "." + in.Ref.Name
		}
		if p.pausing != nil && e.Syncs == "" && p.pausing(b, in) {
			e.Syncs = "a pause in " + in.Ref.Name
		}
		targets, known := p.Targets(b, in)
		if says, ok := p.hosted(in.Ref); ok {
			known = true
			e.Unknown = says.Unknown
			if says.Syncs != "" {
				e.Syncs = says.Syncs
			}
			for i, v := range takes {
				if says.Grows[i] != "" {
					e.Values[Real(v)] = in.Ref.Name
				}
				if says.Touches[i] {
					e.Stores[classOf(v.Desc)] = where
				}
				if says.Keeps[i] {
					e.Kept = append(e.Kept, v)
				}
			}
		}
		if !known {
			e.Unknown = short(in.Ref.Class) + "." + in.Ref.Name
			e.Kept = append(e.Kept, takes...)
		}
		if name := in.Ref.Name; strings.HasPrefix(in.Ref.Class, netPackage) && (name == "success" || name == "failure" || name == "put") {
			e.Kept = append(e.Kept, takes...)
		}
		if in.Op == opInvokeDynamic || len(targets) == 0 && !strings.HasPrefix(in.Ref.Class, "able/") && in.Ref.Name != "arraycopy" {
			e.Kept = append(e.Kept, takes...)
		}
		for _, t := range targets {
			if p.never != nil && p.never(in, t) {
				continue
			}
			if t.Name == "$write_beyond" {
				e.Beyond[t.Class.Name] = where
				continue // Rare: whoever holds a view looks again behind it.
			}
			tb := p.Bodies[t]
			if tb == nil {
				continue
			}
			te := &tb.Effect
			for c, why := range te.Resizes {
				e.Resizes[c] = via(t, why)
			}
			for i, why := range te.Grows {
				if i < len(takes) {
					e.Values[Real(takes[i])] = via(t, why)
				}
			}
			for c, why := range te.Stores {
				e.Stores[c] = via(t, why)
			}
			for c, why := range te.Beyond {
				e.Beyond[c] = via(t, why)
			}
			for f, why := range te.Writes {
				e.Writes[f] = via(t, why)
			}
			for i := range te.Keeps {
				if i < len(takes) {
					e.Kept = append(e.Kept, takes[i])
				}
			}
			if te.Syncs != "" && e.Syncs == "" {
				e.Syncs = via(t, te.Syncs)
			}
			if te.Unknown != "" && e.Unknown == "" {
				e.Unknown = via(t, te.Unknown)
			}
		}
	}
	each(e)
}

func (p *Program) hosted(ref Ref) (Effect, bool) {
	if p.host == nil || p.Classes[ref.Class] != nil {
		return Effect{}, false
	}
	return p.host(ref)
}

// storageOf is the class of the Able array that a Java array belongs to.
func (p *Program) storageOf(b *Body, v *Value) string {
	v = Real(v)
	if v != nil && v.Insn >= 0 {
		if in := &b.Method.Code[v.Insn]; in.Op == opGetfield && arrayClass(in.Ref.Class) {
			return in.Ref.Class
		}
	}
	return ""
}

func short(class string) string { return strings.TrimPrefix(class, "able/prog/") }

func via(m *Method, why string) string {
	name := short(m.Class.Name) + "." + m.Name
	if m.Class.Name == "able/prog/Program" {
		name = m.Name
	}
	if strings.Count(why, " < ") >= 4 {
		return why
	}
	return why + " < " + name
}

// solve finds the effects of all methods, which depend on each other.
func (p *Program) solve() {
	var bodies []*Body
	for _, b := range p.Bodies {
		bodies = append(bodies, b)
	}
	sort.Slice(bodies, func(i, j int) bool { return bodies[i].Method.Key() < bodies[j].Method.Key() })
	// What is new is assumed first and refuted; the rest is found from nothing.
	for changed := true; changed; {
		changed = false
		for _, b := range bodies {
			if b.Effect.Fresh && !p.returnsFresh(b) {
				b.Effect.Fresh, changed = false, true
			}
		}
	}
	for changed := true; changed; {
		changed = false
		for _, b := range bodies {
			changed = p.update(b) || changed
		}
	}
}

func (p *Program) returnsFresh(b *Body) bool {
	returns := false
	for k := range b.Method.Code {
		if b.Method.Code[k].Op == 0xb0 && b.Flow.Blocks[b.Flow.Of[k]].order >= 0 {
			returns = true
			if !p.fresh(b, b.Values.Takes[k][0]) {
				return false
			}
		}
	}
	return returns
}

func (p *Program) update(b *Body) bool {
	e, changed := &b.Effect, false
	note := func(to map[string]string, key, why string) {
		if _, ok := to[key]; !ok {
			to[key], changed = why, true
		}
	}
	for k := range b.Method.Code {
		if b.Flow.Blocks[b.Flow.Of[k]].order < 0 {
			continue
		}
		if !e.Raises && p.raises(b, k) {
			e.Raises, changed = true, true
		}
		p.effectOf(b, k, func(c *CallEffect) {
			for v, why := range c.Values {
				p.sources(v, map[*Value]bool{}, func(s *Value) {
					switch {
					case s.Param >= 0:
						if _, ok := e.Grows[s.Param]; !ok {
							e.Grows[s.Param], changed = why, true
						}
					case p.fresh(b, s):
					default:
						note(e.Resizes, classOf(s.Desc), why)
					}
				})
			}
			for c, why := range c.Resizes {
				note(e.Resizes, c, why)
			}
			for c, why := range c.Stores {
				note(e.Stores, c, why)
			}
			for c, why := range c.Beyond {
				note(e.Beyond, c, why)
			}
			for f, why := range c.Writes {
				note(e.Writes, f, why)
			}
			if c.Syncs != "" && e.Syncs == "" {
				e.Syncs, changed = c.Syncs, true
			}
			if c.Unknown != "" && e.Unknown == "" {
				e.Unknown, changed = c.Unknown, true
			}
			for _, v := range c.Kept {
				p.sources(v, map[*Value]bool{}, func(s *Value) {
					if s.Param >= 0 && !e.Keeps[s.Param] {
						e.Keeps[s.Param], changed = true, true
					}
				})
			}
		})
		if b.Effect.Small {
			if v := p.Access(b, k); v != nil {
				if v := Real(v); v.Param >= 0 && !e.Touches[v.Param] {
					e.Touches[v.Param], changed = true, true
				}
			}
		}
	}
	return changed
}

// sources visits what a value may be, choices followed.
func (p *Program) sources(v *Value, seen map[*Value]bool, visit func(*Value)) {
	if v == nil || seen[v] {
		return
	}
	seen[v] = true
	if v.choice() && v.Slot != -1000 {
		for _, in := range v.In {
			p.sources(in, seen, visit)
		}
		return
	}
	visit(v)
}

// Access is the array whose elements an instruction uses: it takes the array's
// storage, or calls a short function that does.
func (p *Program) Access(b *Body, k int) *Value {
	in, takes := &b.Method.Code[k], b.Values.Takes[k]
	switch in.Op {
	case opGetfield:
		if arrayClass(in.Ref.Class) && in.Ref.Name == "data" {
			return takes[0]
		}
	case opInvokeStatic, opInvokeVirtual, opInvokeSpecial:
		if in.Ref.Class == netArray {
			return takes[0]
		}
		targets, known := p.Targets(b, in)
		if !known || len(targets) != 1 {
			return nil
		}
		if tb := p.Bodies[targets[0]]; tb != nil {
			for i := range takes {
				if tb.Effect.Touches[i] && tb.Effect.Grows[i] == "" {
					return takes[i]
				}
			}
		}
	}
	return nil
}
