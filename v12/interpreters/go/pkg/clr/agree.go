package clr

import (
	"fmt"
	"slices"
	"strings"
)

// The analysis of what calls do to arrays reads the JVM's runtime. What runs is
// the C# one. So every function there says what it does (Effects.cs), and a
// program is refused when that is not what its JVM counterpart does.

// stated reads a statement.
func stated(effect string) (Effect, error) {
	e := Effect{Grows: map[int]string{}, Keeps: map[int]bool{}, Touches: map[int]bool{}}
	words := strings.Fields(effect)
	for i := 0; i < len(words); i++ {
		n := -1
		if i+1 < len(words) {
			if _, err := fmt.Sscanf(words[i+1], "%d", &n); err != nil {
				n = -1
			}
		}
		switch w := words[i]; {
		case w == "none" && (len(words) == 1 || len(words) == 2 && words[1] == "natural"):
		case w == "natural":
			e.Natural = true
		case w == "calls":
			e.Unknown = w
		case w == "waits":
			e.Syncs = w
		case n >= 0 && (w == "resizes" || w == "stores" || w == "keeps"):
			i++
			switch w {
			case "resizes":
				e.Grows[n] = w
			case "stores":
				e.Touches[n] = true
			case "keeps":
				e.Keeps[n] = true
			}
		default:
			return e, fmt.Errorf("it says %q", effect)
		}
	}
	if len(words) == 0 {
		return e, fmt.Errorf("it makes no statement")
	}
	return e, nil
}

// hostEffect is the statement of a function of the library that has one body for
// each platform: what the JVM's does is not in the program.
func (l *linker) hostEffect(ref Ref) (Effect, bool) {
	host := l.table.hosts[ref.Class+"."+ref.Name]
	if host == "" {
		return Effect{}, false
	}
	class, name := hostName(host)
	for _, m := range l.manifest.methods["C:"+class+" "+name] {
		if e, err := stated(m.Effect); err == nil {
			return e, true
		}
	}
	return Effect{}, false
}

// hostName is the C# function that stands for a host function.
func hostName(host string) (class, name string) {
	i := strings.LastIndexByte(host, '/')
	return "able/host/" + strings.ReplaceAll(host[:i], ".", "_"), host[i+1:]
}

// agree compares what the function that instruction k calls says with what the
// analysis found in the JVM's.
func (e *emitter) agree(k int, m Member) {
	if e.quiet {
		return
	}
	says, err := stated(m.Effect)
	if err != nil {
		e.lacks = append(e.lacks, fmt.Sprintf("the effect of the .NET runtime's %s.%s is not known: %v", plainName(m.Type), m.Name, err))
		return
	}
	in, takes := &e.m.Code[k], e.b.Values.Takes[k]
	e.l.program.effectOf(e.b, k, func(c *CallEffect) {
		var differ []string
		for i, v := range takes {
			if v == nil || v.Desc == "" || v.Desc[0] != 'L' || v.Desc == "Ljava/lang/String;" {
				continue
			}
			v = Real(v)
			_, resizes := c.Values[v]
			if class := classOf(v.Desc); arrayClass(class) {
				resizes = resizes || c.Beyond[class] != ""
				if resizes != (says.Grows[i] != "") {
					differ = append(differ, fmt.Sprintf("resizes %d: %v", i, resizes))
				}
				if stores := c.Stores[class] != ""; stores != says.Touches[i] && !number(stackType(element(e.l.table.class(class)))) { // of numbers the analysis says nothing
					differ = append(differ, fmt.Sprintf("stores %d: %v", i, stores))
				}
				if keeps := slices.ContainsFunc(c.Kept, func(k *Value) bool { return Real(k) == v }); !keeps && says.Keeps[i] && !strings.HasPrefix(in.Ref.Class, netPackage) { // the analysis knows that able.net's results are their values
					differ = append(differ, fmt.Sprintf("keeps %d: %v", i, keeps))
				}
			}
		}
		calls := c.Unknown != "" || len(c.Resizes) > 0 || len(c.Writes) > 0 && e.l.writesProgram(c.Writes)
		// Which code of the program it calls, and that this does nothing to
		// arrays, is what the analysis is for.
		if calls && says.Unknown == "" {
			differ = append(differ, "calls: true "+c.Unknown+fmt.Sprint(c.Resizes))
		}
		if c.Syncs != "" && says.Syncs == "" && !m.Pauses {
			differ = append(differ, "waits: "+c.Syncs)
		}
		if differ != nil {
			e.lacks = append(e.lacks, fmt.Sprintf("the .NET runtime's %s.%s says %q, the JVM's %s%s does not: %s", plainName(m.Type), m.Name, m.Effect, in.Ref.Name, in.Ref.Desc, strings.Join(differ, ", ")))
		}
	})
}

// writesProgram reports writes to fields of the program's own classes.
func (l *linker) writesProgram(writes map[string]string) bool {
	for field := range writes {
		if class := field[:strings.LastIndexByte(field, '.')]; l.emitted(class) {
			return true
		}
	}
	return false
}
