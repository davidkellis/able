// Arrayloops counts the loops of programs that use arrays, and those among them
// to which the rule "look at an array once" applies (pkg/clr/views.go).
//
//	arrayloops [-samples file] [-v] program.jar...
//
// A loop of the source counts once, however many versions and programs hold it,
// and qualifies if all of them do. Samples are lines of a profile of one
// program, "class method descriptor pc" for each frame, innermost first,
// separated by "|": each belongs to the innermost loop it is in.
package main

import (
	"archive/zip"
	"bufio"
	"encoding/base64"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"able/interpreter-go/pkg/clr"
)

type loop struct {
	site        string
	uses, free  int
	resizes     int
	why         map[string]int
	samples     int
	program     string
	innermost   bool
	unqualified bool
}

func main() {
	samples := flag.String("samples", "", "profile of the one program given")
	verbose := flag.Bool("v", false, "list the loops")
	flag.Parse()
	all := map[string]*loop{}
	var outside, total int
	for _, jar := range flag.Args() {
		found, where, err := read(jar)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", jar, err)
			os.Exit(1)
		}
		if *samples != "" {
			if outside, total, err = attribute(*samples, where); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		}
		for _, l := range found {
			have := all[l.site]
			if have == nil {
				all[l.site] = l
				continue
			}
			have.samples += l.samples
			have.resizes = max(have.resizes, l.resizes)
			if l.free*max(have.uses, 1) < have.free*max(l.uses, 1) || have.uses == 0 {
				have.uses, have.free, have.why = l.uses, l.free, l.why
			}
		}
	}
	report(all, *verbose, outside, total)
}

func read(jar string) ([]*loop, map[string][]*span, error) {
	z, err := zip.OpenReader(jar)
	if err != nil {
		return nil, nil, err
	}
	defer z.Close()
	var classes []*clr.Class
	var sites []string
	for _, f := range z.File {
		name := f.Name
		if !strings.HasSuffix(name, ".class") && name != "META-INF/able-source-sites" {
			continue
		}
		r, err := f.Open()
		if err != nil {
			return nil, nil, err
		}
		data, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			return nil, nil, err
		}
		if name == "META-INF/able-source-sites" {
			for _, line := range strings.Split(string(data), "\n")[1:] {
				text, _ := base64.StdEncoding.DecodeString(strings.TrimSpace(line))
				sites = append(sites, string(text))
			}
			continue
		}
		class, err := clr.ReadClass(data)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", name, err)
		}
		classes = append(classes, class)
	}
	p, err := clr.NewProgram(classes, nil, nil)
	if err != nil {
		return nil, nil, err
	}
	var loops []*loop
	where := map[string][]*span{}
	for m, b := range p.Bodies {
		if m.Class.Source != "" || m.Class.Name == "able/prog/Str" || strings.HasPrefix(m.Class.Name, "able/prog/Array_") {
			continue
		}
		for _, l := range b.Flow.Loops {
			uses, resizes := p.LoopUses(b, l)
			at := &loop{site: site(m, b.Flow, l, sites), uses: len(uses), resizes: resizes, why: map[string]int{}, program: jar, innermost: true}
			for _, other := range b.Flow.Loops {
				at.innermost = at.innermost && other.Parent != l
			}
			for _, u := range uses {
				if u.Why == "" {
					at.free++
				} else {
					at.why[u.Why]++
				}
			}
			loops = append(loops, at)
			s := &span{loop: at, in: map[int]bool{}, size: len(l.Blocks)}
			for i := range l.Blocks {
				for k := b.Flow.Blocks[i].Start; k < b.Flow.Blocks[i].End; k++ {
					s.in[m.Code[k].PC] = true
				}
			}
			where[key(m.Class.Name, m.Name, m.Desc)] = append(where[key(m.Class.Name, m.Name, m.Desc)], s)
		}
	}
	return loops, where, nil
}

// span is a loop by the places of its instructions.
type span struct {
	loop *loop
	in   map[int]bool
	size int
}

func key(class, method, desc string) string {
	return strings.ReplaceAll(class, ".", "/") + " " + method + " " + desc
}

// site is the source position of a loop: of the first instruction of it that
// has one.
func site(m *clr.Method, f *clr.Flow, l *clr.Loop, sites []string) string {
	at := f.Blocks[l.Header].Start
	id := 0
	for _, line := range m.Lines {
		if line.Insn <= at {
			id = line.Site
		}
	}
	for _, line := range m.Lines {
		if id == 0 && line.Insn < len(f.Of) && f.Has(l, line.Insn) {
			id = line.Site
		}
	}
	if id == 0 || id > len(sites) {
		return m.Key()
	}
	return strings.SplitN(sites[id-1], "\n", 2)[0]
}

func attribute(file string, where map[string][]*span) (outside, total int, err error) {
	f, err := os.Open(file)
	if err != nil {
		return 0, 0, err
	}
	defer f.Close()
	lines := bufio.NewScanner(f)
	lines.Buffer(nil, 1<<20)
	for lines.Scan() {
		total++
		var in *span
		for _, frame := range strings.Split(lines.Text(), "|") {
			parts := strings.Fields(frame)
			if len(parts) != 4 {
				continue
			}
			pc := 0
			fmt.Sscan(parts[3], &pc)
			for _, s := range where[key(parts[0], parts[1], parts[2])] {
				if s.in[pc] && (in == nil || s.size < in.size) {
					in = s
				}
			}
			if in != nil {
				break
			}
		}
		if in == nil {
			outside++
			continue
		}
		in.loop.samples++
	}
	return outside, total, lines.Err()
}

func report(all map[string]*loop, verbose bool, outside, total int) {
	var loops []*loop
	for _, l := range all {
		loops = append(loops, l)
	}
	sort.Slice(loops, func(i, j int) bool {
		if loops[i].samples != loops[j].samples {
			return loops[i].samples > loops[j].samples
		}
		return loops[i].site < loops[j].site
	})
	type tally struct{ loops, samples int }
	kinds, reasons := map[string]*tally{}, map[string]*tally{}
	add := func(to map[string]*tally, name string, l *loop) {
		if to[name] == nil {
			to[name] = &tally{}
		}
		to[name].loops++
		to[name].samples += l.samples
	}
	for _, l := range loops {
		kind := "no arrays"
		switch {
		case l.uses > 0 && l.free == l.uses:
			kind = "all arrays once"
		case l.free > 0:
			kind = "some arrays once"
		case l.uses > 0:
			kind = "no array once"
		case l.resizes > 0:
			kind = "only makes arrays longer or shorter"
		}
		add(kinds, kind, l)
		seen := map[string]bool{}
		for why := range l.why {
			name := strings.SplitN(why, ":", 2)[0]
			if !seen[name] {
				seen[name] = true
				add(reasons, name, l)
			}
		}
		if verbose && (l.uses > 0 || l.samples > 0) {
			fmt.Printf("%6d %-16s %d/%d +-%d %s\n", l.samples, kind, l.free, l.uses, l.resizes, l.site)
			for why, n := range l.why {
				fmt.Printf("         %d x %s\n", n, why)
			}
		}
	}
	print := func(title string, of map[string]*tally) {
		fmt.Println(title)
		var names []string
		for name := range of {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			fmt.Printf("  %-60s %5d loops %6d samples\n", name, of[name].loops, of[name].samples)
		}
	}
	print("loops", kinds)
	print("why not", reasons)
	if total > 0 {
		fmt.Printf("%d samples, %d of them in no loop\n", total, outside)
	}
}
