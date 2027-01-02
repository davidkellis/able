package graal

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Class reach: which classes, methods and metadata of a program its main
// method can reach. It reads the class files, those of the runtime included,
// so it knows nothing of how the lowering made them:
//
//   - A method is reached when reached code names it, or when reached code
//     calls a method of its name and type and its class can have instances.
//     Methods that Java itself may call (overrides of a Java type's methods)
//     are reached with their class.
//   - The runtime also finds classes, methods and metadata by name. A string
//     in reached code that is the name of a method, the name or the beginning
//     of the name of a class, or the name of a jar entry reaches what it
//     names; a reached jar entry reaches the classes it lists. A string in
//     code made from Able source can be any text, and names methods of such
//     code only.
//   - A class that is only named where the verifier or the linker may look at
//     it stays in the jar with its supertypes, and its code is not reached.
//
// Code loaded at run time may name anything, so a program that reaches a class
// loader reaches everything.

const runtimePackage = "able/prog/"

type reachMethod struct {
	name, desc string
	access     uint16
	code       []int // the constants its code names
	at         []int // where, for each
	lines      []sourcePosition
	casts      []int // the classes its code only tests for, or makes arrays of
	reached    bool
	source     *byte // the bytes it was read from
}

type reachField struct {
	name   string
	access uint16
}

type reachClass struct {
	name     string
	access   uint16
	fields   []reachField
	file     string // where Java code was written
	metadata string // hostMetadataField
	super    string
	supers   []string // superclass and interfaces
	methods  []*reachMethod
	pool     *reachPool
	mentions []string // classes that its constants and descriptors name
	native   bool
	fromJava bool
	javaWide bool            // any of its methods may override one of a Java type
	java     map[string]bool // names of the methods that its Java types declare
	inUse    bool            // its static members are used, or it has instances
	made     bool            // it can have instances
	kept     bool
	examined int // reachAnalysis.calls when its methods were last matched
}

type reachedMethod struct {
	class  *reachClass
	method *reachMethod
}

type reachAnalysis struct {
	// load gives the class file of a class of the program, nil without one.
	load func(name string) ([]byte, error)
	// names are the names of all classes that load knows, sorted.
	names func() []string
	// entry gives a jar entry other than a class; false without one. An empty
	// reason says what the analysis can handle.
	entry func(name string) (body []byte, reason string, found bool)
	// java reports a class that was compiled from Java source.
	java func(name string) bool

	classes    map[string]*reachClass
	entries    map[string][]byte // reached jar entries
	byName     map[string]bool   // classes that strings name
	called     map[string]bool   // name and type of virtual calls
	named      map[string]bool   // strings, true if they can name any method
	calls      int               // grows with called, named and Program
	pending    []reachedMethod
	inUse      []*reachClass
	missing    map[string]string    // methods of Program that reached code names and Program lacks, with their types
	absent     map[string][3]string // owner, name and type of methods of classes that load does not know, and host functions not compiled yet
	everything string               // why the program can reach everything
	err        error
	current    reachCause
	why        map[string]reachCause // by what each thing was reached, when asked for
}

// reachCause is a thing that reaches another: a method, at an instruction, or
// something found by its name.
type reachCause struct {
	name   string
	class  *reachClass
	method *reachMethod
	pc     int
}

func newReachAnalysis() *reachAnalysis {
	r := &reachAnalysis{classes: map[string]*reachClass{}, entries: map[string][]byte{}, byName: map[string]bool{}, called: map[string]bool{},
		named: map[string]bool{}, missing: map[string]string{}, absent: map[string][3]string{}, calls: 1}
	if deadCodeDebug() || nativeImage {
		r.why = map[string]reachCause{}
	}
	return r
}

func (r *reachAnalysis) note(name string) {
	if r.why != nil && r.why[name].name == "" {
		r.why[name] = r.current
	}
}

func (r *reachAnalysis) everythingFrom(reason string) {
	if r.everything == "" {
		r.everything = reason
		r.note(reason)
	}
}

// class returns the class of a name, or nil for one of Java's.
func (r *reachAnalysis) class(name string) *reachClass {
	name = componentClass(name)
	if class, known := r.classes[name]; known || !strings.HasPrefix(name, runtimePackage) {
		return class
	}
	body, err := r.load(name)
	if err != nil && r.err == nil {
		r.err = err
	}
	if body == nil {
		r.classes[name] = nil
		return nil
	}
	class, err := readReachClass(body)
	if err != nil {
		if r.err == nil {
			r.err = fmt.Errorf("%s: %w", name, err)
		}
		r.classes[name] = nil
		return nil
	}
	r.define(class)
	return class
}

func (r *reachAnalysis) define(class *reachClass) {
	r.classes[class.name] = class
	class.java, class.fromJava = map[string]bool{}, r.java(class.name)
	r.javaTypes(class, class, map[string]bool{})
}

// componentClass is the class of an array class's elements.
func componentClass(name string) string {
	component := strings.TrimLeft(name, "[")
	if component == name {
		return name
	}
	return strings.TrimSuffix(strings.TrimPrefix(component, "L"), ";")
}

// javaMethods are the methods of the Java types that generated classes
// implement. Of a class with another Java supertype every method counts as one
// that Java may call.
var javaMethods = map[string][]string{
	"java/lang/Object":              nil,
	"java/lang/Record":              nil,
	"java/lang/AutoCloseable":       {"close"},
	"java/lang/Runnable":            {"run"},
	"java/util/concurrent/Callable": {"call"},
}

func (r *reachAnalysis) javaTypes(class, at *reachClass, seen map[string]bool) {
	for _, super := range at.supers {
		if seen[super] {
			continue
		}
		seen[super] = true
		if next := r.class(super); next != nil {
			r.javaTypes(class, next, seen)
			continue
		}
		methods, known := javaMethods[super]
		class.javaWide = class.javaWide || !known
		for _, method := range methods {
			class.java[method] = true
		}
	}
}

// main reaches the program's entry.
func (r *reachAnalysis) main() {
	r.current = reachCause{name: "(entry)"}
	r.member(programClass, "main", "([Ljava/lang/String;)V")
}

// run follows everything reached so far.
func (r *reachAnalysis) run() {
	for r.everything == "" && r.err == nil {
		if len(r.pending) != 0 {
			next := r.pending[len(r.pending)-1]
			r.pending = r.pending[:len(r.pending)-1]
			r.current = reachCause{next.class.name + "." + next.method.name + next.method.desc, next.class, next.method, 0}
			r.follow(next)
			continue
		}
		for i := 0; i < len(r.inUse); i++ {
			r.dispatch(r.inUse[i])
		}
		if len(r.pending) == 0 {
			return
		}
	}
}

// dispatch reaches the methods of a class in use that reached code may call.
func (r *reachAnalysis) dispatch(class *reachClass) {
	calls := 2 * r.calls
	if class.made {
		calls++
	}
	if class.examined == calls {
		return
	}
	class.examined = calls
	for _, method := range class.methods {
		if method.reached {
			continue
		}
		key := method.name + method.desc
		switch virtual := class.made && method.access&0x000a == 0 && method.name[0] != '<'; {
		case virtual && r.called[key]:
			r.current = reachCause{name: "call " + key}
		case r.nameable(class, method.name):
			r.current = reachCause{name: "name " + method.name}
		case virtual && (class.javaWide || class.java[method.name] || objectMethods[key]), method.name == "<clinit>",
			class.super == "java/lang/Enum" && method.name == "values": // Enum.valueOf and EnumMap call it
			r.current = reachCause{name: class.name}
		default:
			continue
		}
		r.reach(class, method)
	}
}

// nameable reports whether a reached string can stand for a method of class.
func (r *reachAnalysis) nameable(class *reachClass, name string) bool {
	any, named := r.named[name]
	return named && (any || !class.fromJava)
}

var objectMethods = map[string]bool{"toString()Ljava/lang/String;": true, "hashCode()I": true, "equals(Ljava/lang/Object;)Z": true,
	"clone()Ljava/lang/Object;": true, "finalize()V": true}

func (r *reachAnalysis) reach(class *reachClass, method *reachMethod) {
	if !method.reached {
		method.reached = true
		r.note(class.name + "." + method.name + method.desc)
		r.pending = append(r.pending, reachedMethod{class, method})
	}
}

// use reaches a class whose static members code uses.
func (r *reachAnalysis) use(name string) *reachClass {
	class := r.class(name)
	if class == nil || class.inUse {
		return class
	}
	class.inUse = true
	r.note(class.name)
	r.inUse = append(r.inUse, class)
	r.keep(class.name)
	r.use(class.super)
	for _, name := range class.mentions {
		r.keep(name)
	}
	if class.native {
		// Native code finds the classes and constructors it needs by name.
		r.eachClass(class.name+"$", r.whole)
	}
	if class.super == "java/lang/ClassLoader" || class.super == "java/net/URLClassLoader" {
		r.everythingFrom("class loader " + class.name)
	}
	return class
}

// make reaches a class that can have instances.
func (r *reachAnalysis) make(name string) *reachClass {
	class := r.use(name)
	for at := class; at != nil && !at.made; at = r.class(at.super) {
		at.made = true
	}
	return class
}

// whole reaches a class that the runtime uses through reflection.
func (r *reachAnalysis) whole(name string) {
	r.byName[name] = true
	if class := r.make(name); class != nil && class.name != programClass {
		for _, method := range class.methods {
			r.reach(class, method)
		}
	}
}

// keep leaves a class in the jar.
func (r *reachAnalysis) keep(name string) {
	class := r.class(name)
	if class == nil || class.kept {
		return
	}
	class.kept = true
	for _, super := range class.supers {
		r.keep(super)
	}
}

// eachClass visits the classes whose names begin with prefix.
func (r *reachAnalysis) eachClass(prefix string, visit func(string)) {
	names := r.names()
	at, _ := slices.BinarySearch(names, prefix)
	for ; at < len(names) && strings.HasPrefix(names[at], prefix); at++ {
		visit(names[at])
	}
}

// member reaches a method that code names. The class may inherit it.
func (r *reachAnalysis) member(owner, name, desc string) {
	class := r.use(owner)
	for at := class; at != nil; at = r.class(at.super) {
		for _, method := range at.methods {
			if method.name == name && method.desc == desc {
				r.use(at.name)
				r.reach(at, method)
				return
			}
		}
	}
	if (class == nil || strings.HasPrefix(name, hostInvokePrefix)) && strings.HasPrefix(owner, runtimePackage) {
		r.absent[owner+"."+name] = [3]string{owner, name, desc}
	}
	if owner == programClass && r.missing[name] == "" {
		r.missing[name] = desc
		r.note("missing " + name)
	}
}

// retry looks again for what was not there: classes and methods were added.
func (r *reachAnalysis) retry() {
	for name, class := range r.classes {
		if class == nil {
			delete(r.classes, name)
		}
	}
	missing, absent := r.missing, r.absent
	r.missing, r.absent = map[string]string{}, map[string][3]string{}
	r.current = reachCause{name: "(late)"}
	for _, name := range sortedKeys(missing) {
		r.member(programClass, name, missing[name])
	}
	for _, key := range sortedKeys(absent) {
		r.member(absent[key][0], absent[key][1], absent[key][2])
	}
	r.calls++
}

func (r *reachAnalysis) follow(next reachedMethod) {
	pool := next.class.pool
	seen := map[int]bool{}
	linked := false // an argument of a bootstrap method
	var visit func(int)
	visit = func(index int) {
		if index <= 0 || index >= len(pool.tags) || seen[index] {
			return
		}
		seen[index] = true
		switch pool.tags[index] {
		case 7:
			r.make(pool.text(pool.first(index)))
		case 8:
			r.string(pool.text(pool.first(index)), linked || next.class.fromJava)
		case 9:
			r.use(pool.text(pool.first(pool.first(index))))
		case 10, 11:
			pair := pool.second(index)
			owner, name, desc := pool.text(pool.first(pool.first(index))), pool.text(pool.first(pair)), pool.text(pool.second(pair))
			if name == "defineClass" || name == "<init>" && owner == "java/net/URLClassLoader" {
				r.everythingFrom("class loader " + owner)
			}
			if name[0] != '<' && !r.called[name+desc] {
				r.called[name+desc] = true
				r.calls++
				r.note("call " + name + desc)
			}
			r.member(owner, name, desc)
		case 15:
			visit(pool.second(index))
		case 17, 18:
			boot := pool.boot(pool.first(index))
			for _, constant := range boot {
				outer := linked
				linked = true
				visit(constant)
				linked = outer
			}
			// A bootstrap method of the runtime may look the name up.
			if len(boot) == 0 || !strings.HasPrefix(pool.owner(boot[0]), "java/") {
				r.string(pool.text(pool.first(pool.second(index))), true)
			}
		}
	}
	for i, index := range next.method.code {
		r.current.pc = next.method.at[i]
		visit(index)
	}
	for _, index := range next.method.casts {
		r.keep(pool.text(pool.first(index)))
	}
}

var listedClass = regexp.MustCompile(`able[./]prog[./][\w$]*`)

// loadedClass is a class name as Class.forName takes it. Metadata writes the
// names it only compares with slashes.
var loadedClass = regexp.MustCompile(`able\.prog\.[\w$]+`)

// string follows a string as the name of a method, class or jar entry, or as a
// list of such names. any says that it can name any method.
func (r *reachAnalysis) string(text string, any bool) {
	before, known := r.named[text]
	if known && (before || !any) {
		return
	}
	r.named[text] = any
	r.calls++
	r.note("name " + text)
	if strings.ContainsAny(text, "\n\t") {
		for _, part := range strings.FieldsFunc(text, func(c rune) bool { return c == '\n' || c == '\t' }) {
			r.string(part, any)
		}
	}
	if at := strings.Index(text, "META-INF/"); at >= 0 {
		r.jarEntry(text[at:])
	}
	if !strings.Contains(text, "able") {
		return
	}
	for _, match := range listedClass.FindAllString(text, -1) {
		name := strings.ReplaceAll(match, ".", "/")
		switch {
		case name == runtimePackage:
			r.everythingFrom("a class name made at run time")
		case r.class(name) != nil:
			r.whole(name)
		default:
			r.eachClass(name, r.whole)
		}
	}
}

func (r *reachAnalysis) jarEntry(name string) {
	if r.entries[name] != nil {
		return
	}
	body, reason, found := r.entry(name)
	if !found {
		return
	}
	if reason != "" {
		r.everythingFrom(reason)
		return
	}
	r.entries[name] = body
	r.note(name)
	for _, match := range loadedClass.FindAll(body, -1) {
		r.whole(strings.ReplaceAll(string(match), ".", "/"))
	}
}

// causes are the steps by which the analysis came to name, the last one first.
func (r *reachAnalysis) causes(name string) []reachCause {
	var steps []reachCause
	for seen := map[string]bool{name: true}; ; {
		cause := r.why[name]
		if cause.name == "" || seen[cause.name] || len(steps) == 60 {
			return steps
		}
		steps = append(steps, cause)
		name, seen[cause.name] = cause.name, true
	}
}

// chain says how the analysis came to name.
func (r *reachAnalysis) chain(name string) string {
	parts := []string{name}
	for _, cause := range r.causes(name) {
		parts = append(parts, cause.name)
	}
	return strings.Join(parts, "\n    <- ")
}

// reaches reports whether reached code can call a method of a class.
func (r *reachAnalysis) reaches(class, method string) bool {
	if known := r.classes[class]; known != nil {
		for _, m := range known.methods {
			if m.name == method && m.reached {
				return true
			}
		}
	}
	return false
}
