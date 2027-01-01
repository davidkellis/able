package clr

import (
	"fmt"
	"sort"
)

// region is a range of blocks that a handler protects. .NET wants ranges that
// lie inside each other, are entered at their first block, and are left by
// instructions of their own.
type region struct {
	first, last int // blocks that control reaches
	handler     int
	catch       string
	parent      *region
	depth       int
}

type regions struct {
	f   *Flow
	all []*region
	of  []*region // the innermost of each block
}

// fatal exceptions cannot be caught on .NET.
// generatorClass is above every generator; when one is closed, no rescue in it
// may stop that.
const generatorClass = programName + "GeneratorRuntime"

const stackOverflow = "java/lang/StackOverflowError"

func newRegions(f *Flow) (*regions, error) {
	r := &regions{f: f, of: make([]*region, len(f.Blocks))}
	for i := len(f.Method.Handlers) - 1; i >= 0; i-- { // later ones are outside
		h := f.Method.Handlers[i]
		if h.Catch == stackOverflow {
			continue
		}
		one := &region{first: -1, handler: f.Of[h.At], catch: h.Catch}
		if one.catch == "" {
			one.catch = "java/lang/Throwable"
		}
		for _, b := range f.Blocks {
			if b.order >= 0 && b.Start >= h.Start && b.Start < h.End {
				if one.first < 0 {
					one.first = b.Index
				}
				one.last = b.Index
			}
		}
		if one.first >= 0 {
			r.all = append(r.all, one)
		}
	}
	sort.SliceStable(r.all, func(i, j int) bool {
		return r.all[i].last-r.all[i].first > r.all[j].last-r.all[j].first
	})
	for i, one := range r.all {
		if one.handler >= one.first && one.handler <= one.last {
			return nil, fmt.Errorf("a handler inside its own range")
		}
		for _, outer := range r.all[:i] {
			if one.first >= outer.first && one.last <= outer.last {
				one.parent, one.depth = outer, outer.depth+1
			} else if one.first <= outer.last && one.last >= outer.first {
				return nil, fmt.Errorf("protected ranges overlap")
			}
		}
		for b := one.first; b <= one.last; b++ {
			r.of[b] = one
		}
	}
	return r, nil
}

// caught is the type of what a handler gets.
func (r *regions) caught(handler int) string {
	t := ""
	for _, one := range r.all {
		if one.handler == handler {
			if c := "C:" + one.catch; t == "" || t == c {
				t = c
			} else {
				t = "C:java/lang/Throwable"
			}
		}
	}
	if t == "" {
		return "C:java/lang/Throwable"
	}
	return t
}

func label(block int, r *region) string {
	depth := 0
	if r != nil {
		depth = r.depth + 1
	}
	return fmt.Sprintf("b%d.%d", block, depth)
}

func inside(one, outer *region) bool {
	for ; one != nil; one = one.parent {
		if one == outer {
			return true
		}
	}
	return outer == nil
}

// way is the jump from one block to another.
func (r *regions) way(e *emitter, from, to int) (name, where string) {
	return r.leave(e, r.of[from], to)
}

func (r *regions) leave(e *emitter, in *region, to int) (name, where string) {
	common := in
	for !inside(r.of[to], common) {
		common = common.parent
	}
	for x := r.of[to]; x != common; x = x.parent {
		if x.first != to {
			e.refuse("a jump into a protected range")
		}
	}
	if common == in {
		return "br", label(to, common)
	}
	return "leave", label(to, common)
}

// open begins the ranges that start with a block.
func (r *regions) open(e *emitter, b int) {
	var path []*region
	for x := r.of[b]; x != nil && x.first == b; x = x.parent {
		path = append(path, x)
	}
	var out *region
	if len(path) > 0 {
		out = path[len(path)-1].parent
	} else {
		out = r.of[b]
	}
	e.put(":", label(b, out))
	for i := len(path) - 1; i >= 0; i-- {
		e.put("try", "")
		e.put(":", label(b, path[i]))
	}
}

// close ends the ranges that end with a block.
func (r *regions) close(e *emitter, b int) {
	for x := r.of[b]; x != nil && x.last == b; x = x.parent {
		t := "C:" + x.catch
		e.l.mention(t)
		e.put("catch", t)
		name, where := r.leave(e, x.parent, x.handler)
		if name == "br" {
			name = "leave"
		}
		s := e.frames[x.handler]
		e.putLocal("stloc", stackKey(0, s.stack[0]), s.stack[0])
		if x.catch != "java/lang/Throwable" && e.l.generates {
			e.putLocal("ldloc", stackKey(0, s.stack[0]), s.stack[0])
			e.putCall("call", Member{Type: "C:" + generatorClass, Name: "rescued", Static: true, Result: "void", Params: []string{"C:java/lang/Throwable"}})
		}
		e.put(name, where)
		e.put("endtry", "")
	}
}
