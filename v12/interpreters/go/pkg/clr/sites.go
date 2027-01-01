package clr

import (
	"encoding/base64"
	"strconv"
	"strings"
)

// Places in Able's source, for messages about errors. The JVM finds them from
// the numbers of lines in a stack trace. .NET's trace is less exact: RyuJIT
// notes one place for a statement, joins statements and the equal ends of two
// branches, throws every overflow of a method from one address, and a function
// that it expanded is missing. A variable that notes the place, with a filter
// around the method that reads it, would be exact, but made fib 1.7 times
// slower. So nothing is done where the program is fast:
//
//   - What the runtime raises in a place of its own gets that place as an
//     argument (able.net.Place), which only the raising path reads.
//   - Arithmetic does the same with a comparison, except one operation of a
//     method: an overflow without a place is that.
//   - Calls are told apart by what they call, and two calls of the same by the
//     statement. A barrier behind them, which is no instruction on x64, keeps
//     RyuJIT from joining them.
//   - A method with places is not expanded by RyuJIT; rewrite.go has expanded
//     the short ones.
//
// The writer notes where in a method the calls are, and Trace (Trace.cs) reads
// that when an error ends the program.

// siteTable holds positions: PATH:LINE:COLUMN, and behind a "\n" where the
// function was called from that the position was expanded in.
type siteTable struct {
	positions []string // 0 is no position
	ids       map[string]int
	lines     []int // the numbers of lines in the class files
}

func readSites(text string) *siteTable {
	t := &siteTable{positions: []string{""}, ids: map[string]int{"": 0}, lines: []int{0}}
	rows := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	for _, row := range rows[1:] {
		position, err := base64.StdEncoding.DecodeString(row)
		if err != nil {
			position = nil
		}
		t.lines = append(t.lines, t.id(string(position)))
	}
	return t
}

func (t *siteTable) id(position string) int {
	n, ok := t.ids[position]
	if !ok {
		n = len(t.positions)
		t.ids[position] = n
		t.positions = append(t.positions, position)
	}
	return n
}

// inside is a place of a function that stands in its caller.
func (t *siteTable) inside(place, caller int) int {
	if place == 0 || caller == 0 {
		return place + caller
	}
	return t.id(t.positions[place] + "\n" + t.positions[caller])
}

// programFrame reports a class whose frames the JVM's messages name.
func programFrame(class string) bool {
	return class == programClass || strings.HasPrefix(class, programClass+"$Part") || strings.HasPrefix(class, programClass+"$ArgumentProfile$")
}

func (t *siteTable) mark(m *Method) {
	if t == nil || !programFrame(m.Class.Name) {
		return
	}
	for i, line := range m.Lines {
		end := len(m.Code)
		if i+1 < len(m.Lines) {
			end = m.Lines[i+1].Insn
		}
		if line.Site < len(t.lines) {
			for k := line.Insn; k < end; k++ {
				m.Code[k].Site = t.lines[line.Site]
			}
		}
	}
}

// raises reports an instruction that may raise an error of Able.
func (p *Program) raises(b *Body, k int) bool {
	in := &b.Method.Code[k]
	switch op := in.Op; {
	case op == opAthrow:
		return true
	case op == 0x6c || op == 0x6d || op == 0x70 || op == 0x71: // division
		v := Real(b.Values.Takes[k][1])
		return v == nil || v.Insn < 0 || !nonZero(&b.Method.Code[v.Insn])
	case op >= opInvokeVirtual && op <= opInvokeDynamic:
		switch {
		case in.Ref.Class == numerics || in.Ref.Class == javaMath && strings.HasSuffix(in.Ref.Name, "Exact"):
			return true
		case strings.HasPrefix(in.Ref.Class, netPackage):
			return false
		}
		targets, known := p.Targets(b, in)
		if !known {
			return true
		}
		for _, t := range targets {
			if tb := p.Bodies[t]; tb == nil || tb.Effect.Raises {
				return true
			}
		}
	}
	return false
}

func nonZero(in *Insn) bool {
	switch c := in.Const.(type) {
	case int32:
		return c != 0
	case int64:
		return c != 0
	}
	return in.Op == 0x02 || in.Op >= 0x04 && in.Op <= 0x08 || (in.Op == 0x10 || in.Op == 0x11) && in.N != 0 || in.Op == 0x0a
}

// barriers keeps calls in statements of their own that only their place tells
// apart, and takes out the marks of the others. Two branches that end alike but
// for the number of barriers are not joined.
func (e *emitter) barriers() {
	calls := map[string]int{}
	for _, o := range e.code {
		if o.name == "barrier" {
			calls[o.arg]++
		}
	}
	nth := map[string]int{}
	var code []op
	for _, o := range e.code {
		if o.name != "barrier" {
			code = append(code, o)
			continue
		}
		if calls[o.arg] > 1 {
			for range 1 + nth[o.arg]%8 {
				code = append(code, op{"barrier", "", -1})
			}
			nth[o.arg]++
		}
	}
	e.code = code
}

// site is where the instruction that is being translated is in the source.
func (e *emitter) site() int { return e.m.Code[e.at].Site }

// mark notes the place of what comes next: a call of a function, or "!" for the
// operation of this method that overflows without a place.
func (e *emitter) mark(callee string) {
	if !e.quiet {
		e.code = append(e.code, op{"site", strconv.Itoa(e.l.place(e.site())) + " " + callee, -1})
		e.placed = e.placed || e.site() != 0
	}
}

// pushPlace is the last argument of a function of the runtime that raises.
func (e *emitter) pushPlace() {
	n := 0
	if !e.quiet {
		if n = e.l.place(e.site()); n == 0 {
			n = -1 // no place, which is not the same as an unknown one
		}
		e.placed = e.placed || n > 0
	}
	e.put("ldc.i4", strconv.Itoa(n))
}

// exactOperation is the kind and the operands of arithmetic that may overflow.
func exactOperation(in *Insn) (name, kind string, ok bool) {
	if in.Op != opInvokeStatic {
		return "", "", false
	}
	switch in.Ref.Class {
	case javaMath:
		name = map[string]string{"addExact": "add", "subtractExact": "sub", "multiplyExact": "mul"}[in.Ref.Name]
		kind = map[byte]string{'I': "i4", 'J': "i8"}[in.Ref.Desc[1]]
	case numerics:
		name = map[string]string{"add": "add", "subtract": "sub", "multiply": "mul"}[in.Ref.Name]
		kind = "i8"
	}
	return name, kind, name != ""
}

// unplaced is the place of a method whose arithmetic may overflow without
// telling where: that with the most of it in the innermost loop. An addition of
// a constant to an i32 does not count, its test costs nothing.
func (b *Body) unplaced() int {
	type weight struct{ depth, count int }
	weights := map[int]weight{}
	best := 0
	for k := range b.Method.Code {
		in := &b.Method.Code[k]
		name, kind, ok := exactOperation(in)
		block := b.Flow.Blocks[b.Flow.Of[k]]
		if !ok || block.order < 0 || in.Site == 0 || name != "mul" && kind == "i4" && b.constant(b.Values.Takes[k][1]) {
			continue
		}
		depth := 0
		for l := block.Loop; l != nil; l = l.Parent {
			depth++
		}
		w := weights[in.Site]
		if depth > w.depth {
			w = weight{depth, 0}
		}
		if depth == w.depth {
			w.count++
		}
		weights[in.Site] = w
		if have := weights[best]; best == 0 || w.depth > have.depth || w.depth == have.depth && w.count > have.count {
			best = in.Site
		}
	}
	return best
}

func (b *Body) constant(v *Value) bool {
	v = Real(v)
	if v == nil || v.Insn < 0 {
		return false
	}
	op := b.Method.Code[v.Insn].Op
	return op >= 0x02 && op <= 0x0a || op == 0x10 || op == 0x11 || op == opLdc
}

// place numbers the positions that the program uses.
func (l *linker) place(site int) int {
	if site == 0 {
		return 0
	}
	n, ok := l.places[site]
	if !ok {
		l.placed = append(l.placed, l.program.Sites.positions[site])
		n = len(l.placed)
		l.places[site] = n
	}
	return n
}
