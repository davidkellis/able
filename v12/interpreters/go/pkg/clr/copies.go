package clr

import (
	"slices"
	"strconv"
	"strings"
)

// A function that takes a callback can pause as soon as one callback of that
// type can, anywhere in the program. Its other calls would pay for that. So a
// call that gives it only callbacks which cannot pause goes to a second, plain
// copy of the function, if that has nothing else to pause for.
//
// A callback is known by the class of its object: each lambda has one. It is
// followed from where it is made into parameters, and from there on.

// copied is a function with the parameters that hold known plain callbacks.
type copied struct {
	from  *Method
	plain string // one sign for each parameter: 1 if it is one
}

type copies struct {
	l     *linker
	made  map[copied]*Method // nil: it would pause all the same
	names map[*Method]string // what is known of the parameters of a copy
	waits map[string]bool    // classes with a method that can pause
}

// copyPlain makes the copies that help, and sends the calls there. Afterwards
// fewer functions may pause, and so more callbacks may be plain.
func (l *linker) copyPlain(methods []*Method) []*Method {
	c := &copies{l: l, names: map[*Method]string{}}
	for range 4 {
		made, changed := c.round(methods)
		if !changed {
			break
		}
		methods = append(methods, made...)
		l.pausing(methods)
	}
	if len(c.names) == 0 {
		return methods
	}
	return l.called(methods, c.names)
}

func (c *copies) round(methods []*Method) (made []*Method, changed bool) {
	l := c.l
	c.made, c.waits = map[copied]*Method{}, map[string]bool{}
	for m := range l.pauses.methods {
		if !m.Static() {
			c.waits[m.Class.Name] = true
			above(l.program, m.Class.Name, c.waits)
		}
	}
	// Which copies would not pause: all, until something says otherwise.
	pauses, asked := map[copied]bool{}, map[copied]bool{}
	var visit func(key copied)
	look := func(key copied) bool {
		b := l.program.Bodies[key.from]
		for k := range key.from.Code {
			if b.Flow.Blocks[b.Flow.Of[k]].order < 0 || !l.callPauses(b, &key.from.Code[k]) || c.plainCall(b, k, key.plain) {
				continue
			}
			to, ok := c.target(b, k, key.plain)
			if !ok {
				return true
			}
			visit(to)
			if pauses[to] {
				return true
			}
		}
		return false
	}
	visit = func(key copied) {
		if !asked[key] {
			asked[key] = true
			pauses[key] = look(key)
		}
	}
	calls := map[*Insn]copied{}
	var calm []*Insn
	for _, m := range methods {
		b := l.program.Bodies[m]
		for k := range m.Code {
			if in := &m.Code[k]; b.Flow.Blocks[b.Flow.Of[k]].order >= 0 && l.callPauses(b, in) {
				if c.plainCall(b, k, c.names[m]) {
					calm = append(calm, in)
				} else if to, ok := c.target(b, k, c.names[m]); ok {
					visit(to)
					calls[in] = to
				}
			}
		}
	}
	for again := true; again; {
		again = false
		for key := range asked {
			if !pauses[key] && look(key) {
				pauses[key], again = true, true
			}
		}
	}
	for _, in := range calm {
		l.pauses.calm[in] = true
	}
	var copyOf func(key copied) *Method
	copyOf = func(key copied) *Method {
		if m := c.made[key]; m != nil {
			return m
		}
		m := c.clone(key)
		c.made[key] = m
		made = append(made, m)
		b := l.program.Bodies[m]
		for k := range m.Code {
			if b.Flow.Blocks[b.Flow.Of[k]].order < 0 || !l.callPauses(b, &m.Code[k]) {
				continue
			}
			if c.plainCall(b, k, key.plain) {
				l.pauses.calm[&m.Code[k]] = true
			} else if to, ok := c.target(b, k, key.plain); ok {
				m.Code[k].Ref.Name = copyOf(to).Name
			}
		}
		return m
	}
	for _, m := range methods {
		for k := range m.Code {
			if to, ok := calls[&m.Code[k]]; ok && !pauses[to] {
				m.Code[k].Ref.Name = copyOf(to).Name
			}
		}
	}
	return made, len(made)+len(calm) > 0
}

// above adds the classes and interfaces that a class has above it.
func above(p *Program, class string, all map[string]bool) {
	c := p.Classes[class]
	if c == nil {
		return
	}
	for _, name := range append([]string{c.Super}, c.Interfaces...) {
		if !all[name] {
			all[name] = true
			above(p, name, all)
		}
	}
}

// clone makes the copy, without its calls.
func (c *copies) clone(key copied) *Method {
	l, m := c.l, *key.from
	m.table = key.from.written()
	m.Name = m.table + "$plain"
	for n := 2; l.program.own(m.Class.Name, m.Name, m.Desc) != nil; n++ {
		m.Name = m.table + "$plain" + strconv.Itoa(n)
	}
	m.Code = slices.Clone(m.Code)
	b := *l.program.Bodies[key.from]
	b.Method = &m
	flow, values := *b.Flow, *b.Values
	flow.Method, values.Flow = &m, &flow
	b.Flow, b.Values = &flow, &values
	l.program.Bodies[&m] = &b
	m.Class.Methods = append(m.Class.Methods, &m)
	l.reached[&m] = true
	l.late[&m] = l.late[key.from]
	c.names[&m] = key.plain
	return &m
}

// target is the function that a call goes to, with what is known of its
// arguments; false if nothing is that matters.
func (c *copies) target(b *Body, k int, plain string) (copied, bool) {
	in := &b.Method.Code[k]
	if in.Op != opInvokeStatic && in.Op != opInvokeSpecial {
		return copied{}, false
	}
	t := c.l.program.Find(in.Ref)
	if t == nil || !t.Static() || c.l.program.Bodies[t] == nil {
		return copied{}, false
	}
	signs := []byte(strings.Repeat("0", len(b.Values.Takes[k])))
	known := false
	for i, v := range b.Values.Takes[k] {
		if to := c.l.program.Bodies[t].Values.Params[i]; c.waits[classOf(to.Desc)] && c.plain(v, b, plain, map[*Value]bool{}) {
			signs[i], known = '1', true
		}
	}
	return copied{t, string(signs)}, known
}

// plainCall reports a call through a callback that cannot pause.
func (c *copies) plainCall(b *Body, k int, plain string) bool {
	in := &b.Method.Code[k]
	return (in.Op == opInvokeVirtual || in.Op == opInvokeInterface) && c.l.emitted(in.Ref.Class) && c.plain(b.Values.Takes[k][0], b, plain, map[*Value]bool{})
}

// plain reports a value whose methods cannot pause.
func (c *copies) plain(v *Value, b *Body, params string, seen map[*Value]bool) bool {
	switch v = Real(v); {
	case seen[v]:
		return true
	case v.Param >= 0:
		return params != "" && params[v.Param] == '1'
	case v.choice():
		seen[v] = true
		for _, in := range v.In {
			if !c.plain(in, b, params, seen) {
				return false
			}
		}
		return len(v.In) > 0
	}
	in := &b.Method.Code[v.Insn]
	return in.Op == opNew && c.l.emitted(in.Ref.Class) && !c.waits[in.Ref.Class]
}

// called leaves out the functions whose calls all go to copies now.
func (l *linker) called(methods []*Method, plain map[*Method]string) []*Method {
	had := map[string]bool{}
	for m := range plain {
		had[m.Class.Name+"."+m.table+m.Desc] = true
	}
	for {
		calls := map[*Method]bool{}
		for _, m := range methods {
			for k := range m.Code {
				in := &m.Code[k]
				if t := l.program.Find(in.Ref); t != nil && t != m {
					calls[t] = true
				}
				for _, a := range in.BootArg {
					if ref, ok := a.(Ref); ok {
						calls[l.program.Find(ref)] = true
					}
				}
			}
		}
		left := slices.DeleteFunc(slices.Clone(methods), func(m *Method) bool {
			return !calls[m] && !l.roots[m] && m.Static() && (had[m.Key()] || plain[m] != "")
		})
		if len(left) == len(methods) {
			return methods
		}
		for _, m := range methods {
			if !slices.Contains(left, m) {
				delete(l.reached, m)
				delete(l.pauses.methods, m)
			}
		}
		methods = left
	}
}
