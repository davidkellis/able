package clr

import (
	"fmt"
	"strings"
)

// Manifest tells what the runtime for .NET (v12/clr/runtime) has. The writer
// prints it from the compiled runtime:
//
//	type TYPE class|interface|static
//	method TYPE static|instance NAME RESULT PARAMETER... ! EFFECT [pauses]
//	field TYPE static|instance NAME TYPE
//
// Constructors are methods called <init>. arr(T), res(T), opt(T) and may(T) stand for
// themselves with every T.
type Manifest struct {
	kinds   map[string]string
	methods map[string][]Member // by type and name
	fields  map[string]Member
	dollars map[string]bool // names.go
}

type Member struct {
	Type, Name, Result string
	Params             []string
	Static             bool
	Pauses             bool   // it returns a Task, whose result is meant
	Effect             string // what it does to the objects it is given (Effects.cs)
}

func ReadManifest(text string) (*Manifest, error) {
	m := &Manifest{kinds: map[string]string{}, methods: map[string][]Member{}, fields: map[string]Member{}, dollars: map[string]bool{}}
	for _, row := range strings.Split(text, "\n") {
		row, effect, _ := strings.Cut(row, " ! ")
		effect, pauses := strings.CutSuffix(effect, " pauses")
		w := strings.Fields(row)
		switch {
		case len(w) == 0:
		case w[0] == "type" && len(w) == 3:
			m.kinds[w[1]] = w[2]
		case w[0] == "method" && len(w) >= 5:
			if name, ok := strings.CutPrefix(w[3], dollar); ok {
				m.dollars[name] = true
			}
			m.methods[w[1]+" "+w[3]] = append(m.methods[w[1]+" "+w[3]], Member{Type: w[1], Name: w[3], Static: w[2] == "static", Result: w[4], Params: w[5:], Effect: effect, Pauses: pauses})
		case w[0] == "field" && len(w) == 5:
			m.fields[w[1]+" "+w[3]] = Member{Type: w[1], Name: w[3], Static: w[2] == "static", Result: w[4]}
		default:
			return nil, fmt.Errorf("damaged manifest of the runtime: %q", row)
		}
	}
	return m, nil
}

// generic is the type the manifest lists a type under, and its T.
func generic(t string) (string, string) {
	for _, k := range []string{"arr", "res", "opt", "may"} {
		if strings.HasPrefix(t, k+"(") {
			return k + "(T)", element(t)
		}
	}
	return t, ""
}

func (m *Manifest) Has(t string) bool {
	g, _ := generic(t)
	return m.kinds[g] != ""
}

func with(t, elem string) string {
	if t == "T" {
		return elem
	}
	return strings.ReplaceAll(t, "(T)", "("+elem+")")
}

// anyInteger is an argument of a host function: the library declares an integer
// of less than 64 bits as that, and a call says i64 for every one.
const anyInteger = "integer"

// Method finds a method of the runtime for a call. Instance methods may be
// static ones there that take the object first.
func (m *Manifest) Method(t, name string, static bool, args []string) (Member, bool) {
	g, elem := generic(t)
	found, best := Member{}, 0
	for _, c := range m.methods[g+" "+name] {
		have := args
		if !static && c.Static {
			have = append([]string{t}, args...)
		}
		if static && !c.Static || len(c.Params) != len(have) {
			continue
		}
		score := 1
		params := make([]string, len(have))
		for i, p := range c.Params {
			if strings.HasPrefix(p, "[]T") {
				p = "[]" + elem
			} else {
				p = with(p, elem)
			}
			params[i] = p
			s, h := stackType(p), stackType(have[i])
			switch {
			case have[i] == anyInteger && (s == "i4" || s == "i8"):
				score += 2
			case c.Params[i] != "T" && (p == "bool") != (have[i] == "bool") && number(s):
				score = -1000
			case s == h:
				score += 3
			case s == "i8" && h == "i4", c.Params[i] == "T" && s == "i4" && h == "i8": // an element fits
				score += 2
			case s == "obj":
				score++
			case number(s) != number(h), number(s):
				score = -1000
			case unionType(have[i]) && s == "C:"+unionView:
				score++
			case structType(s) != structType(have[i]) && have[i] != "null" && have[i] != "obj":
				score = -1000
			}
		}
		if score > best {
			best = score
			found = Member{Type: t, Name: name, Static: c.Static, Result: with(c.Result, elem), Params: params, Effect: c.Effect, Pauses: c.Pauses}
		}
	}
	if r := found.Result; strings.HasPrefix(r, "opt(") && optional(element(r)) != r {
		return m.Method(t, name+"_maybe", static, args) // an Array of T does not know which a ?T is
	}
	return found, best > 0
}

func (m *Manifest) Field(t, name string) (Member, bool) {
	g, elem := generic(t)
	f, ok := m.fields[g+" "+name]
	f.Type, f.Result = t, with(strings.Replace(f.Result, "[]T", "[]"+elem, 1), elem)
	return f, ok
}

// Methods are the names and types of an interface's methods.
func (m *Manifest) Methods(t string) []string {
	var names []string
	for key := range m.methods {
		if strings.HasPrefix(key, t+" ") {
			names = append(names, key[len(t)+1:])
		}
	}
	return names
}
