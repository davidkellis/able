package clr

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

// linker makes the text of a program for the writer: what main reaches, class
// by class.
type linker struct {
	program    *Program
	table      *Table
	manifest   *Manifest
	globals    map[string]Field // package variables by package and name
	reached    map[*Method]bool
	made       map[string]bool // classes with objects
	virtual    map[string]bool // names and types called through an object
	mentioned  map[string]bool
	classes    []string // mentioned, in order, for work that is still to do
	work       []*Method
	places     map[int]int // sites that the program uses, numbered
	placed     []string
	pauses     *pauses
	generates  bool                   // there are generators
	roots      map[*Method]bool       // static methods that the C# runtime calls
	early      map[*Method]bool       // what may run before the packages have their values (variables.go)
	late       map[*Method]bool       // what does not
	signatures map[*Method]*signature // what direct calls pass and get (between.go)
	given      map[variable]bool      // have their value when main begins
	constants  map[variable]Insn      // and never another
}

// typesEntry is the table of types in the jar (pkg/graal/net_target.go).
const typesEntry = "META-INF/able-net-types"

// sitesEntry names the places of errors (pkg/graal/source_sites.go).
const sitesEntry = "META-INF/able-source-sites"

// Translate makes the writer's input from a program that was lowered for .NET.
// It refuses what the .NET target cannot do yet.
func Translate(jar []byte, manifest *Manifest) ([]byte, error) {
	classes, text, sites, err := readJar(jar)
	if err != nil {
		return nil, err
	}
	table, err := ReadTable(text, unionsOf(classes))
	if err != nil {
		return nil, err
	}
	l := &linker{table: table, manifest: manifest, globals: map[string]Field{}, reached: map[*Method]bool{},
		made: map[string]bool{}, virtual: map[string]bool{}, mentioned: map[string]bool{}, places: map[int]int{}}
	manifest.rename(classes)
	program, err := NewProgram(classes, readSites(sites), l.hostEffect)
	if err != nil {
		return nil, err
	}
	l.program = program
	program.foreign = func(class string) bool { return !l.emitted(class) }
	return l.link()
}

func readJar(jar []byte) (classes []*Class, table, sites string, err error) {
	z, err := zip.NewReader(bytes.NewReader(jar), int64(len(jar)))
	if err != nil {
		return nil, "", "", err
	}
	for _, f := range z.File {
		isClass := strings.HasSuffix(f.Name, ".class")
		if !isClass && f.Name != typesEntry && f.Name != sitesEntry {
			continue
		}
		r, err := f.Open()
		if err != nil {
			return nil, "", "", err
		}
		data, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			return nil, "", "", err
		}
		if !isClass {
			if f.Name == sitesEntry {
				sites = string(data)
			} else {
				table = string(data)
			}
			continue
		}
		c, err := ReadClass(data)
		if err != nil {
			return nil, "", "", fmt.Errorf("%s: %w", f.Name, err)
		}
		classes = append(classes, c)
	}
	if table == "" {
		return nil, "", "", fmt.Errorf("the program was not lowered for .NET")
	}
	if strings.Contains(sites, "\n#") { // each part of the program numbers its own places
		return nil, "", "", fmt.Errorf("the .NET target cannot name the places of errors in a program of this size yet")
	}
	return classes, table, sites, nil
}

const (
	entryClass      = programName + "Entry"           // runs $initialize and main
	exitStatusClass = programName + "ExitStatusTable" // the exit code for an error
)

// emitted reports a class of the program itself: not one of the JVM's runtime,
// and not one that the .NET runtime has.
func (l *linker) emitted(class string) bool {
	c := l.program.Classes[class]
	return c != nil && c.Source == "" && class != outcome && !l.manifest.Has(l.table.class(class))
}

func (l *linker) link() ([]byte, error) {
	main := l.program.Classes[programClass]
	if main == nil {
		return nil, fmt.Errorf("the program has no main")
	}
	initialize := l.program.own(programClass, "$initialize", "()V")
	if initialize == nil || l.program.Classes[entryClass] == nil {
		return nil, fmt.Errorf("the program has no start")
	}
	l.globalsOf(initialize)
	l.inherited()
	status := l.program.own(exitStatusClass, "exitStatus", "(Ljava/lang/Object;)I")
	l.roots = map[*Method]bool{status: true}
	l.reach(status)
	if err := l.settleEarly(initialize); err != nil {
		return nil, err
	}
	// The writer's Main makes an Entry and runs it.
	l.reach(l.program.own(entryClass, "<init>", "()V"))
	l.reach(l.program.own(entryClass, "run", "()V"))
	l.made[entryClass] = true
	l.make(entryClass)
	if err := l.settle(); err != nil {
		return nil, err
	}
	state := map[*Method]int{}
	var methods []*Method
	for m := range l.reached {
		methods = append(methods, m)
	}
	sort.Slice(methods, func(i, j int) bool { return methods[i].Key() < methods[j].Key() })
	if _, err := l.decideBranches(methods); err != nil {
		return nil, err
	}
	l.callDirectly(methods)
	l.learnVariables(methods)
	if err := l.program.inlineAll(methods, state); err != nil {
		return nil, err
	}
	if err := l.lookAgain(methods, state); err != nil {
		return nil, err
	}
	if err := l.putConstants(methods); err != nil {
		return nil, err
	}
	for _, m := range methods { // when all functions are in each other, and have used what they know
		if m.flags() {
			if err := l.program.renew(m); err != nil {
				return nil, err
			}
		}
	}
	if err := l.unrollLoops(methods); err != nil {
		return nil, err
	}
	methods = l.findPauses(methods)
	l.relate(methods)
	code := map[string][]*emitter{}
	var refused []string
	for _, m := range methods {
		e, err := l.translate(m)
		if err != nil {
			var lacks *Unsupported
			if !errors.As(err, &lacks) {
				return nil, err
			}
			for _, what := range lacks.What {
				refused = append(refused, m.Key()+": "+what)
			}
			continue
		}
		code[m.Class.Name] = append(code[m.Class.Name], e)
	}
	if len(refused) > 0 {
		return nil, &Unsupported{refused}
	}
	return l.write(code)
}

// Unsupported says what a program needs that the .NET target does not have.
type Unsupported struct{ What []string }

func (u *Unsupported) Error() string {
	shown, more := u.What, ""
	if len(shown) > 5 && os.Getenv("ABLE_CLR_ALL") == "" {
		shown, more = shown[:5], fmt.Sprintf("\n  and %d more", len(u.What)-5)
	}
	return "the .NET target cannot build this program yet:\n  " + strings.Join(shown, "\n  ") + more
}

func (l *linker) translate(m *Method) (*emitter, error) {
	b := l.program.Bodies[m]
	if b == nil {
		return nil, fmt.Errorf("%s has no code", m.Key())
	}
	r, err := newRegions(b.Flow)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", m.Key(), err)
	}
	pl, sp := l.look(b)
	for pl.straighten(b) || pl.copyLoop(b, sp) {
		if err := l.program.renew(m); err != nil {
			return nil, err
		}
		b = l.program.Bodies[m]
		pl, sp = l.look(b)
	}
	pl.useRooms(b, sp)
	pl.probes(b)
	pl.deferTests(b)
	if r, err = newRegions(b.Flow); err != nil {
		return nil, err
	}
	e := &emitter{l: l, m: m, b: b, plan: pl, spans: sp, live: b.live(pl), regions: r, free: b.unplaced()}
	return e, e.emit()
}

// look finds what is known of the arrays and the numbers of a method.
func (l *linker) look(b *Body) (*plan, *spans) {
	pl := l.program.arrays(b)
	pl.learn(b)
	sp := l.spans(b)
	sp.decides(pl)
	return pl, sp
}

// globalsOf reads the package variables that an initializer names.
func (l *linker) globalsOf(m *Method) {
	b := l.program.Bodies[m]
	for k := range m.Code {
		if in := &m.Code[k]; in.Ref.Class != programName+"NativeModules" || in.Ref.Name != "initialize" {
			continue
		}
		takes := b.Values.Takes[k]
		module, _ := l.text(m, takes[1])
		fields, _ := l.text(m, takes[3])
		for _, row := range strings.Split(fields, "\n") {
			if words := strings.Split(row, "\t"); len(words) >= 2 {
				for _, f := range l.program.Classes[programClass].Fields {
					if f.Name == words[1] {
						l.globals[module+" "+words[0]] = f
					}
				}
			}
		}
	}
}

func (l *linker) text(m *Method, v *Value) (string, bool) {
	if v == nil || v.Insn < 0 {
		return "", false
	}
	s, ok := m.Code[v.Insn].Const.(string)
	return s, ok
}

func (l *linker) reach(m *Method) {
	if m != nil && !l.reached[m] && len(m.Code) > 0 {
		l.reached[m] = true
		l.work = append(l.work, m)
	}
}

// settle follows calls until nothing new is reached.
func (l *linker) settle() error {
	for len(l.work) > 0 {
		m := l.work[len(l.work)-1]
		l.work = l.work[:len(l.work)-1]
		b := l.program.Bodies[m]
		for k := range m.Code {
			if b.Flow.Blocks[b.Flow.Of[k]].order < 0 {
				continue
			}
			in := &m.Code[k]
			switch in.Op {
			case opNew:
				if l.emitted(in.Ref.Class) && !l.made[in.Ref.Class] {
					l.made[in.Ref.Class] = true
					l.make(in.Ref.Class)
				}
			case opGetstatic, opPutstatic:
				l.start(in.Ref.Class)
			case opInvokeStatic, opInvokeSpecial:
				if in.Ref.Class == programName+"NativeModules" && in.Ref.Name == "initialize" {
					if name, ok := l.text(m, b.Values.Takes[k][2]); ok {
						l.reach(l.program.Find(Ref{programClass, name, "()V"}))
					}
				}
				if l.emitted(in.Ref.Class) {
					l.start(in.Ref.Class)
					l.reach(l.program.Find(in.Ref))
				}
			case opInvokeVirtual, opInvokeInterface:
				if l.emitted(in.Ref.Class) {
					l.through(in.Ref.Name + in.Ref.Desc)
				}
			case opInvokeDynamic:
				if in.Boot.Class == programName+"NativeModules" {
					l.reach(l.program.Find(Ref{programClass, "$uninitialized", "(Ljava/lang/String;)V"}))
				}
			}
		}
	}
	return nil
}

// inherited makes calls of what a class of the program has from a class of the
// runtime calls of that one.
func (l *linker) inherited() {
	for _, c := range l.program.Classes {
		for _, m := range c.Methods {
			for k := range m.Code {
				in := &m.Code[k]
				if in.Op < opInvokeVirtual || in.Op > opInvokeInterface || !l.emitted(in.Ref.Class) {
					continue
				}
				if t := l.program.Find(in.Ref); t != nil && t.Class.Name != in.Ref.Class && l.manifest.Has("C:"+t.Class.Name) {
					in.Ref.Class = t.Class.Name
				}
			}
		}
	}
}

// start reaches what runs when a class is first used.
func (l *linker) start(class string) {
	if l.emitted(class) {
		l.reach(l.program.own(class, "<clinit>", "()V"))
	}
}

func (p *Program) own(class, name, desc string) *Method {
	for _, m := range p.Classes[class].Methods {
		if m.Name == name && m.Desc == desc {
			return m
		}
	}
	return nil
}

// make reaches what can be called of a class that now has objects.
func (l *linker) make(class string) {
	l.start(class)
	if l.program.Classes[class].Super == generatorClass {
		l.generates = true
	}
	for key := range l.virtual {
		l.implement(class, key)
	}
	for _, face := range l.faces(class) {
		for _, name := range l.manifest.Methods("C:" + face) {
			for c := class; l.emitted(c); c = l.program.Classes[c].Super {
				for _, m := range l.program.Classes[c].Methods {
					if m.Name == name && !m.Static() {
						l.reach(m)
					}
				}
			}
		}
	}
}

// faces are the interfaces and the class above of a class that the .NET runtime
// has.
func (l *linker) faces(class string) []string {
	var faces []string
	if super := l.program.Classes[class].Super; l.manifest.Has("C:" + super) {
		faces = append(faces, super)
	}
	for _, i := range l.program.Classes[class].Interfaces {
		if l.manifest.Has("C:" + i) {
			faces = append(faces, i)
		}
	}
	return faces
}

func (l *linker) through(key string) {
	if !l.virtual[key] {
		l.virtual[key] = true
		for class := range l.made {
			l.implement(class, key)
		}
	}
}

func (l *linker) implement(class, key string) {
	i := strings.IndexByte(key, '(')
	if m := l.program.Find(Ref{class, key[:i], key[i:]}); m != nil && !m.Static() && l.emitted(m.Class.Name) {
		l.reach(m)
	}
}

func classesOf(typ string) (classes []string) {
	for _, word := range strings.FieldsFunc(typ, func(r rune) bool { return strings.ContainsRune("()[]& ", r) }) {
		if strings.HasPrefix(word, "C:") || unionType(word) {
			classes = append(classes, word[2:])
		}
	}
	return classes
}

// mention notes the classes of a type, so that they are declared.
func (l *linker) mention(typ string) {
	for _, class := range classesOf(typ) {
		if !l.mentioned[class] && l.emitted(class) {
			l.mentioned[class] = true
			l.classes = append(l.classes, class)
		}
	}
}

func (l *linker) write(code map[string][]*emitter) ([]byte, error) {
	for _, class := range sortedKeys(code) {
		l.mention(l.owner(class))
	}
	var body bytes.Buffer
	for i := 0; i < len(l.classes); i++ { // it grows
		if err := l.class(&body, l.classes[i], code[l.classes[i]]); err != nil {
			return nil, err
		}
	}
	var out bytes.Buffer
	fmt.Fprintln(&out, "able-clr 1")
	out.Write(body.Bytes())
	for _, position := range l.placed {
		fmt.Fprintf(&out, "place %x\n", position)
	}
	fmt.Fprintln(&out, "end")
	return out.Bytes(), nil
}

func (l *linker) class(out *bytes.Buffer, name string, code []*emitter) error {
	c := l.program.Classes[name]
	face := c.Access&0x0200 != 0
	kind := "class"
	switch {
	case face:
		kind = "interface"
	case l.table.unions[name] != nil:
		kind = "struct"
	case name != programClass && !l.made[name]:
		kind = "abstract" // only its type is used
	}
	super := "obj"
	if c.Super != "java/lang/Object" {
		if !l.emitted(c.Super) && !l.manifest.Has("C:"+c.Super) {
			return &Unsupported{[]string{"a class above " + name}}
		}
		super = "C:" + c.Super
		l.mention(super)
	}
	fmt.Fprintf(out, "%s %s %s", kind, name, super)
	for _, i := range c.Interfaces {
		if kind == "struct" && !l.made[name] {
			continue // its methods are not reached
		}
		if l.emitted(i) || l.manifest.Has("C:"+i) {
			l.mention("C:" + i)
			fmt.Fprintf(out, " C:%s", i)
		}
	}
	fmt.Fprintln(out)
	if kind == "struct" {
		l.unionStruct(out, name)
	}
	for _, f := range c.Fields {
		if kind == "struct" {
			break
		}
		where := "instance"
		if f.Access&0x0008 != 0 {
			where = "static"
		}
		t := l.table.field(name, f.Name, f.Desc)
		if !l.declared(t) {
			if name == programClass {
				continue // a variable that nothing uses: its type was not kept
			}
			t = "obj"
		}
		l.mention(t)
		fmt.Fprintf(out, "field %s %s %s\n", f.Name, where, t)
	}
	done := map[string]bool{}
	for _, e := range code {
		done[e.m.Name+e.m.Desc] = true
		if kind == "struct" && e.m.Name == "<init>" {
			continue
		}
		l.method(out, e)
	}
	if face || kind == "abstract" {
		for _, m := range c.Methods {
			if key := m.Name + m.Desc; !done[key] && l.virtual[key] && !m.Static() {
				params, result := l.table.signature(name, m.Name, m.Desc)
				for _, p := range append([]string{result}, params...) {
					l.mention(p)
				}
				types := strings.Join(append([]string{result}, params...), " ")
				if l.pauses.plain[key] {
					fmt.Fprintf(out, "method %s abstract %s\nend\n", m.Name, types)
				}
				if face && l.pauses.lifted[m] || !face && l.pauses.keys[key] {
					fmt.Fprintf(out, "method %s abstract-pausing %s\nend\n", pausedName(m.Name), types)
				}
			}
		}
	}
	fmt.Fprintln(out, "end")
	return nil
}

// declared reports a type whose classes the result has.
func (l *linker) declared(typ string) bool {
	for _, class := range classesOf(typ) {
		if !l.emitted(class) && !l.manifest.Has("C:"+class) && !strings.HasPrefix(class, "java/lang/") {
			return false
		}
	}
	return true
}

func (l *linker) method(out *bytes.Buffer, e *emitter) {
	m := e.m
	params, result := l.declaration(m)
	kind := "instance"
	switch {
	case m.Static():
		kind = "static"
	case m.Name[0] != '<' && (l.virtual[m.Name+m.Desc] || l.ofRuntime(m)):
		kind = "virtual"
	}
	for _, p := range append([]string{result}, params...) {
		l.mention(p)
	}
	name := m.Name
	if l.pauses.methods[m] {
		kind += "-pausing"
		name = pausedName(name)
	}
	if e.placed {
		kind += "-whole" // RyuJIT must not expand it
	}
	fmt.Fprintf(out, "method %s %s %s\n", name, kind, strings.Join(append([]string{result}, params...), " "))
	for _, t := range e.locals {
		fmt.Fprintf(out, "local %s\n", t)
	}
	for _, o := range e.code {
		if o.arg == "" {
			fmt.Fprintln(out, o.name)
		} else {
			fmt.Fprintln(out, o.name, o.arg)
		}
	}
	fmt.Fprintln(out, "end")
	var more strings.Builder
	l.adapters(&more, m, params, result)
	out.WriteString(more.String())
}

// declaration is what the result's method takes and returns: what an interface
// of the runtime says, if it has the method.
func (l *linker) declaration(m *Method) (params []string, result string) {
	if c, ok := l.asked(m); ok {
		return c.Params, c.Result
	}
	return l.table.signature(m.Class.Name, m.written(), m.Desc)
}

// ofRuntime reports a method that an interface of the runtime asks for.
func (l *linker) ofRuntime(m *Method) bool {
	_, ok := l.asked(m)
	return ok
}
