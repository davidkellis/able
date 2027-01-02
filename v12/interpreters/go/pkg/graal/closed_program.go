package graal

import (
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"
)

// A closed program is one that loads no code at run time, so that all code it
// can ever run is known. Its jar holds only what its main method reaches
// (class_reach.go), and a library function is lowered only when reached code
// calls it.
//
// The lowering of the program's own packages and the initializers comes first.
// Then the reach analysis runs, the functions it misses are lowered, and it
// goes on with their code until nothing is missing. Classes are emitted when
// the analysis asks for them. What they refer to can still grow while it runs,
// so a second analysis reads the final class files and must agree.
//
// A program that reaches a class loader, or metadata made for one, is open: it
// is built whole.
type closedBuild struct {
	*programBuild
	index    map[string]func() ([]byte, error)
	sorted   []string
	indexed  int // indexSize when index was built
	indexErr error
	bodies   map[string][]byte // emitted class files
	pool     *reachPool        // Program's constants as reach reads them
	read     int               // how many of them it has
	hosts    map[string][]byte // compiled host classes
	externs  map[string]*javaExtern
	compiled map[*javaExtern]bool
	refused  error                  // why the program is open, for a native executable
	exits    func() ([]byte, error) // makes the class that gives errors their exit status
}

// closedJar says that the jar of the last compilation is that of a closed
// program.
var closedJar bool

// closedProgram builds the jar of a closed program. It reports false, with
// everything lowered that the plan by names admits, when the program is open.
func closedProgram(build *programBuild, fns []*fnSig) ([]byte, bool, error) {
	closedJar = false
	if activeDeadCode == nil {
		return nil, false, notNative("the compiler could not work out what the program reaches.")
	}
	c := &closedBuild{programBuild: build, pool: &reachPool{},
		externs: map[string]*javaExtern{}, compiled: map[*javaExtern]bool{}}
	c.exits = func() ([]byte, error) {
		makeExitStatusViews(c.structs)
		return emitExitStatusTable(interfaceViews)
	}
	if !activeDeadCode.keepsEntries() && build.main != nil && deadCodeMode() != "open" {
		build.closed = true
		jar, reason, err := c.build(fns)
		if err != nil || jar != nil {
			return jar, true, err
		}
		if nativeImage {
			if c.refused != nil {
				return nil, false, c.refused
			}
			return nil, false, notNative("the compiler could not work out what the program reaches (" + reason + ").")
		}
		if deadCodeDebug() {
			fmt.Fprintf(os.Stderr, "ablegraal: open program: %s\n", reason)
		}
	}
	if nativeImage {
		return nil, false, notNative("the compiler could not work out what the program reaches.")
	}
	build.closed = false
	blanketPending = append(blanketPending, activeDeadCode.demand.takeAdmitted()...)
	return nil, false, c.lowerQueued()
}

func (c *closedBuild) build(fns []*fnSig) (jar []byte, open string, err error) {
	for _, fn := range fns {
		if fn.extern != nil {
			c.externs[fn.extern.owner+"."+hostInvokePrefix+fn.jvm] = fn.extern
		}
	}
	if err := c.start(); err != nil {
		return nil, "", err
	}
	if open, err := c.complete(c.analysis()); open != "" || err != nil {
		return nil, open, err
	}
	for range 8 {
		// Later classes and functions can have changed earlier classes.
		seen := c.bodies
		c.bodies, c.index = nil, nil
		confirm := c.analysis()
		if open, err := c.complete(confirm); open != "" || err != nil {
			return nil, open, err
		}
		same := len(seen) == len(c.bodies)
		for name, body := range c.bodies {
			same = same && string(seen[name]) == string(body)
		}
		for name, body := range confirm.entries {
			now, _, _ := c.entry(name)
			same = same && string(now) == string(body)
		}
		if same {
			return c.jar(confirm)
		}
	}
	return nil, "class files that keep changing", nil
}

func (c *closedBuild) analysis() *reachAnalysis {
	r := newReachAnalysis()
	r.load, r.names, r.entry, r.java = c.class, c.names, c.entry, c.fromJava
	program := &reachClass{name: programClass, super: "java/lang/Object", supers: []string{"java/lang/Object"}, pool: c.pool}
	r.define(program)
	c.update(r)
	r.main()
	return r
}

// complete runs the analysis and lowers what it misses until it has all.
func (c *closedBuild) complete(r *reachAnalysis) (open string, err error) {
	collected := false
	for {
		r.run()
		if r.err != nil || r.everything != "" {
			if deadCodeDebug() {
				fmt.Fprintf(os.Stderr, "ablegraal: %s\n", r.chain(r.everything))
			}
			if r.everything != "" {
				c.refused = r.refusal()
			}
			return r.everything, r.err
		}
		lowered := false
		for _, name := range sortedKeys(r.missing) {
			if fn := activeDeadCode.demand.take(name); fn != nil {
				blanketPending = append(blanketPending, fn)
				lowered = true
			}
		}
		if lowered || c.pending() || !collected {
			if err := c.collect(); err != nil {
				return "", err
			}
			collected = true
			c.update(r)
			continue
		}
		before := len(c.compiled)
		if err := c.compileHosts(r); err != nil {
			return "", err
		}
		if len(c.compiled) != before {
			r.retry()
			continue
		}
		if len(r.missing) != 0 {
			return "no body for " + strings.Join(sortedKeys(r.missing), ", "), nil
		}
		return "", nil
	}
}

// update shows the analysis the methods that Program gained or that changed.
func (c *closedBuild) update(r *reachAnalysis) {
	program := r.classes[programClass]
	c.read = c.pool.extend(c.programBuild.pool, c.read)
	for i, method := range c.methods {
		if i < len(program.methods) && program.methods[i].source == &method.attribute[0] {
			continue
		}
		next := &reachMethod{name: method.name, desc: method.desc, access: method.access, source: &method.attribute[0]}
		next.readCode(c.pool, method.attribute[6:], 6, method.wide)
		if i == len(program.methods) {
			program.methods = append(program.methods, next)
			continue
		}
		reached := program.methods[i].reached
		program.methods[i] = next
		if reached {
			r.reach(program, next)
		}
	}
	r.retry()
}

// hostInvokePrefix begins the names of the methods through which compiled code
// calls host functions.
const hostInvokePrefix = "$invoke_"

// compileHosts compiles the host functions that reached code calls.
func (c *closedBuild) compileHosts(r *reachAnalysis) error {
	var externs []*javaExtern
	fresh := false
	for name, external := range c.externs {
		if _, called := r.absent[name]; called || c.compiled[external] {
			externs = append(externs, external)
			fresh = fresh || !c.compiled[external]
			c.compiled[external] = true
		}
	}
	if !fresh {
		return nil
	}
	sort.Slice(externs, func(i, j int) bool { return externs[i].sig.jvm < externs[j].sig.jvm })
	if err := c.compileHostClasses(externs); err != nil {
		return err
	}
	for name := range c.hosts {
		class := strings.TrimSuffix(name, ".class")
		delete(c.bodies, class)
		if old := r.classes[class]; old != nil {
			// What was reached of it is reached again, in its new code.
			for _, method := range old.methods {
				if method.reached {
					r.absent[class+"."+method.name+method.desc] = [3]string{class, method.name, method.desc}
				}
			}
		}
		delete(r.classes, class)
	}
	return nil
}

func (c *closedBuild) compileHostClasses(externs []*javaExtern) error {
	files := slices.Clone(c.names())
	for i := range files {
		files[i] += ".class"
	}
	hosts, err := javaExternClasses(hostClasspath{files, func(file string) ([]byte, error) {
		name := strings.TrimSuffix(file, ".class")
		if name == programClass {
			classes, err := programClassImages(&classImage{name: programClass, super: "java/lang/Object",
				methods: slices.Clone(c.methods), fields: c.fields, pool: c.programBuild.pool})
			return classes[file], err
		}
		return c.class(name)
	}}, externs)
	if err != nil {
		return err
	}
	c.hosts, c.index = hosts, nil
	return nil
}

func (c *closedBuild) names() []string {
	c.refresh()
	return c.sorted
}

func (c *closedBuild) refresh() {
	if size := c.indexSize(); c.index == nil || size != c.indexed {
		c.index, c.indexErr = c.classIndex()
		c.indexed = c.indexSize()
		c.sorted = append(sortedKeys(c.index), programClass)
		sort.Strings(c.sorted)
	}
}

func (c *closedBuild) class(name string) ([]byte, error) {
	if body := c.bodies[name]; body != nil {
		return body, nil
	}
	c.refresh()
	emit := c.index[name]
	if emit == nil || c.indexErr != nil {
		return nil, c.indexErr
	}
	body, err := emit()
	if err != nil {
		return nil, err
	}
	if c.bodies == nil {
		c.bodies = map[string][]byte{}
	}
	c.bodies[name] = body
	return body, nil
}

// jar writes what the analysis reached.
func (c *closedBuild) jar(r *reachAnalysis) ([]byte, string, error) {
	program := &classImage{name: programClass, super: "java/lang/Object", fields: c.fields, pool: c.programBuild.pool}
	for i, method := range r.classes[programClass].methods {
		if method.reached {
			program.methods = append(program.methods, c.methods[i])
		}
	}
	parts, err := splitProgramClass(program, classPoolLimit, forcedPartMethods())
	if err != nil {
		return nil, "", &programTooLargeError{class: javaClassName(program.name), cause: err}
	}
	files := map[string][]byte{}
	for _, part := range parts {
		body := part.bytes()
		files[part.name+".class"] = body
		class, err := readReachClass(body)
		if err != nil {
			return nil, "", err
		}
		for _, name := range class.mentions {
			r.keep(name)
		}
	}
	if r.err != nil {
		return nil, "", r.err
	}
	for name, class := range r.classes {
		if class != nil && class.kept && name != programClass {
			files[name+".class"] = c.bodies[name]
		}
	}
	for name, body := range r.entries {
		files[name] = body
	}
	if files[sourceSitesPath] != nil {
		files[sourceSitesPath] = sourceMetadata() // names the parts of this split
	}
	if nativeImage {
		if !r.reaches(futuresClass, "enablePolling") && files[nativeTasksClass+".class"] != nil {
			body, err := noTasksClass()
			if err != nil {
				return nil, "", err
			}
			files[nativeTasksClass+".class"] = body
		}
		if err := c.addNativeMetadata(r, files); err != nil {
			return nil, "", err
		}
	}
	if deadCodeDebug() {
		fmt.Fprintf(os.Stderr, "ablegraal: closed program: %d of %d classes, %d of %d methods of Program, %d library functions not lowered\n",
			len(files), len(c.sorted), len(program.methods), len(c.methods), len(activeDeadCode.demand.held))
	}
	closedJar = true
	jar, err := jarBytes(files)
	return jar, "", err
}
