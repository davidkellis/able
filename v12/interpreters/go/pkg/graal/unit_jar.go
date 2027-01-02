package graal

import (
	"regexp"
	"slices"
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// The jar of code that a running program loads has what that code is, and not
// what the library is. Every library package of such a unit must be in a
// program that is loaded already (linked_library.go). Then
//
//   - Program has the unit's own functions, and an entry for a library
//     function only where the code of the jar calls it;
//   - a generated class is in the jar when that code names it, when a table
//     of the jar does, or when it belongs to a type of the unit;
//   - the tables describe these classes. A value of another library type has
//     the class of the program that has the library, and its tables.
//
// The runtime finds classes that a jar leaves out in those programs
// (dynruntime/DynLoader.java). Library classes that two jars have are checked
// to be equal (checkLinkedClasses).
//
// A unit with a library package that no loaded program has is built whole, and
// later ones find the package in it.
type unitBuild struct {
	*closedBuild
	lowered []*fnSig
	late    map[string]*fnSig                 // functions that nothing has called so far
	entries map[string]bool                   // late functions that got one
	tables  map[string][]byte                 // files that name classes
	common  map[string]func() ([]byte, error) // generated classes that every program has

	names   map[string][]*reachMethod // methods of Program
	kept    map[string]bool           // classes that the jar needs
	called  map[string]bool           // methods of Program that the jar needs
	classes []string                  // of kept, not read so far
	methods []string                  // of called, not read so far
	seen    int                       // methods of Program in names
	tests   bool                      // the class that is read only compares a value with types
}

// leavesOutLibrary says that the jar of this compilation leaves the library to
// the linked programs.
func (p *deadCodePlan) leavesOutLibrary() bool { return p.keepsEntries() && p.inLibraries }

// inLinkedPrograms reports whether loaded programs have all library packages
// of this one, and the first of them, whose loader the others share, is of
// this compiler too.
func inLinkedPrograms(libraries []*linkedLibrary, packages []deadCodeModule) bool {
	if !slices.ContainsFunc(libraries, func(library *linkedLibrary) bool { return !library.unit }) {
		return false
	}
	used := false
	for _, module := range packages {
		if !libraryPackage(module.full) {
			continue
		}
		used = true
		hash := libraryHashes[module.full]
		if hash == "" || !slices.ContainsFunc(libraries, func(library *linkedLibrary) bool { return library.whole[module.full] == hash }) {
			return false
		}
	}
	return used
}

// useLibraries finds the linked programs of a unit, and whether it can leave
// the library to them.
func (p *deadCodePlan) useLibraries(modules []deadCodeModule, dynamic bool) {
	p.unit = dynamic && (compilingDynamicRuntimeCode() || slices.ContainsFunc(modules, func(module deadCodeModule) bool { return module.dynamicEntry }))
	if !p.unit {
		return
	}
	p.libraries, p.wanted = activeLinkedLibraries(), map[string]bool{}
	p.inLibraries = inLinkedPrograms(p.libraries, modules)
	if plainEvaluation && p.inLibraries {
		if p.evaluated = evaluatedProgram; p.evaluated != nil {
			p.whole = map[string]bool{}
		}
	}
	for _, module := range modules {
		p.implements = p.implements || !libraryPackage(module.full) && slices.ContainsFunc(module.ast.Body, func(statement ast.Statement) bool {
			_, ok := statement.(*ast.ImplementationDefinition)
			return ok
		})
	}
}

// entersLibrary reports a function whose body the jar leaves to a linked
// program, or to the first call. The main function is pruned only for a request
// for other functions.
func (p *deadCodePlan) entersLibrary(fn *fnSig) bool {
	return fn.onDemand || p.links(fn) || fn.jvm == "able_main" || deadCodeMode() == "late" && fn.home != nil && libraryPackage(fn.home.full)
}

// linkedImage is the digest of a library class in the linked programs.
func (p *deadCodePlan) linkedImage(class string) string {
	if p != nil {
		for _, library := range p.libraries {
			if digest := library.nominals[class]; digest != "" {
				return digest
			}
		}
		if p.evaluates() {
			return p.evaluated.nominals[class]
		}
	}
	return ""
}

// evaluates says that the unit is an evaluation and declares nothing. Its
// package stays what it is, and the jar has only what the expression reaches.
func (p *deadCodePlan) evaluates() bool {
	return p != nil && p.evaluated != nil && p.leavesOutLibrary()
}

func newUnitBuild(build *programBuild, lowered []*fnSig, tables map[string][]byte) *unitBuild {
	build.closed = true
	u := &unitBuild{closedBuild: &closedBuild{programBuild: build, pool: &reachPool{}}, lowered: lowered, tables: tables,
		late: map[string]*fnSig{}, entries: map[string]bool{}, common: fixedClasses(build.main)}
	delete(u.common, entryTaskClass)
	u.exits = func() ([]byte, error) { return emitExitStatusTable(u.exitStatusViews()) }
	return u
}

// jar completes the program and writes it.
func (u *unitBuild) jar(name string) ([]byte, error) {
	if err := u.compileUnitHosts(); err != nil {
		return nil, err
	}
	for range 8 {
		before := u.bodies
		u.bodies, u.index = nil, nil
		if err := u.reach(); err != nil {
			return nil, err
		}
		// A later class can have changed an earlier one.
		same := len(before) == len(u.bodies)
		for name, body := range u.bodies {
			same = same && string(before[name]) == string(body)
		}
		if same {
			return u.write(name)
		}
	}
	return nil, &linkedClassError{"its classes change each other"}
}

// outside reports a class that every program of this compiler has.
func (u *unitBuild) outside(name string) bool {
	runtime, _ := ensureDynClasses()
	return runtime[name+".class"] != nil || u.common[name] != nil
}

// reach finds what the jar needs, and lowers and emits it.
func (u *unitBuild) reach() error {
	u.names, u.kept, u.called, u.classes, u.methods, u.seen = map[string][]*reachMethod{}, map[string]bool{}, map[string]bool{}, nil, nil, 0
	u.class(entryTaskClass)
	for _, path := range sortedKeys(u.tables) {
		u.text(string(u.tables[path]))
	}
	for {
		for _, fn := range activeDeadCode.late.functions {
			if !u.entries[fn.jvm] && !activeDeadCode.wanted[fn.jvm] && u.late[fn.jvm] == nil {
				u.late[fn.jvm] = fn
			}
		}
		u.readProgram()
		for _, field := range u.fields {
			u.descriptor(field.desc)
		}
		u.ownClasses()
		if err := u.follow(); err != nil {
			return err
		}
		if u.pending() || u.seen != len(u.programBuild.methods) {
			if err := u.collect(); err != nil {
				return err
			}
			continue
		}
		// Last, since it lists what there is.
		delete(u.bodies, exitStatusTableClass)
		delete(u.kept, exitStatusTableClass)
		before := len(u.kept)
		if u.ownClasses(); len(u.kept) != before {
			continue
		}
		u.class(exitStatusTableClass)
		if err := u.follow(); err != nil {
			return err
		}
		if len(u.kept) == before+1 && u.seen == len(u.programBuild.methods) && !u.pending() {
			return nil
		}
	}
}

// readProgram reads the methods that Program gained. All are needed except
// entries of library functions, which are there because something called them.
func (u *unitBuild) readProgram() {
	u.read = u.closedBuild.pool.extend(u.programBuild.pool, u.read)
	for _, method := range u.programBuild.methods[u.seen:] {
		next := &reachMethod{name: method.name, desc: method.desc}
		if len(method.attribute) > 6 {
			next.readCode(u.closedBuild.pool, method.attribute[6:], 6, method.wide)
		}
		u.names[method.name] = append(u.names[method.name], next)
		if u.called[method.name] {
			u.methods = append(u.methods, method.name)
		} else if !u.entries[method.name] {
			u.call(method.name)
		}
	}
	u.seen = len(u.programBuild.methods)
}

func (u *unitBuild) class(name string) {
	if name = componentClass(name); strings.HasPrefix(name, runtimePackage) && !u.kept[name] && name != programClass && !u.outside(name) {
		if u.tests && activeDeadCode.linkedImage(name) != "" {
			return // no such value has a class of this jar
		}
		u.kept[name] = true
		u.classes = append(u.classes, name)
	}
}

func (u *unitBuild) call(name string) {
	if !u.called[name] {
		u.called[name] = true
		u.methods = append(u.methods, name)
	}
}

func (u *unitBuild) descriptor(text string) {
	for {
		at := strings.Index(text, "L"+runtimePackage)
		if at < 0 {
			return
		}
		name, rest, found := strings.Cut(text[at+1:], ";")
		if !found {
			return
		}
		u.class(name)
		text = rest
	}
}

var classNameInText = regexp.MustCompile(`able[./]prog[./][\w$]+`)

// text finds the names of classes that the runtime looks up, in a string
// constant or a table.
func (u *unitBuild) text(text string) {
	if !strings.Contains(text, "able") {
		return
	}
	for _, name := range classNameInText.FindAllString(text, -1) {
		if name = strings.ReplaceAll(name, ".", "/"); u.exists(name) {
			u.class(name)
		}
	}
}

func (u *unitBuild) exists(name string) bool {
	u.refresh()
	return u.index[name] != nil
}

// follow reads what was found, and finds more.
func (u *unitBuild) follow() error {
	for {
		if n := len(u.methods); n != 0 {
			name := u.methods[n-1]
			u.methods = u.methods[:n-1]
			if fn := u.late[name]; fn != nil && len(u.names[name]) == 0 {
				delete(u.late, name)
				if !activeDeadCode.entersLibrary(fn) {
					activeDeadCode.wanted[name] = true
					blanketPending = append(blanketPending, fn)
					if fn.extern != nil {
						u.lowered = append(u.lowered, fn)
						if err := u.compileUnitHosts(); err != nil {
							return err
						}
					}
					continue // read when it is lowered
				}
				if err := u.emitEntry(fn); err != nil {
					return err
				}
				u.readProgram()
				continue
			}
			for _, method := range u.names[name] {
				u.descriptor(method.desc)
				for _, index := range append(slices.Clone(method.code), method.casts...) {
					u.constant(u.closedBuild.pool, index)
				}
			}
			continue
		}
		n := len(u.classes)
		if n == 0 {
			return nil
		}
		name := u.classes[n-1]
		u.classes = u.classes[:n-1]
		body, err := u.closedBuild.class(name)
		if err != nil {
			return err
		}
		if body == nil {
			continue // checked at the end
		}
		class, err := readReachClass(body)
		if err != nil {
			return err
		}
		u.tests = strings.HasPrefix(name, interfaceMissClass)
		for index, tag := range class.pool.tags {
			if tag != 0 {
				u.constant(class.pool, index)
			}
		}
		u.tests = false
	}
}

// constant follows one constant of a class file.
func (u *unitBuild) constant(pool *reachPool, index int) {
	switch pool.tags[index] {
	case 1:
		u.descriptor(pool.text(index))
	case 7:
		name := pool.text(pool.first(index))
		u.class(name)
	case 8:
		text := pool.text(pool.first(index))
		u.text(text)
		if u.late[text] != nil {
			u.call(text)
		}
	case 9, 10, 11:
		u.constant(pool, pool.first(index))
		u.constant(pool, pool.second(index))
		if pool.tags[index] != 9 && pool.text(pool.first(pool.first(index))) == programClass {
			u.call(pool.text(pool.first(pool.second(index))))
		}
	case 12:
		u.descriptor(pool.text(pool.second(index)))
	case 15:
		u.constant(pool, pool.second(index))
	case 16:
		u.descriptor(pool.text(pool.first(index)))
	case 17, 18:
		u.constant(pool, pool.second(index))
		for _, argument := range pool.boot(pool.first(index)) {
			u.constant(pool, argument)
		}
	}
}

// emitEntry adds the entry of a library function.
func (u *unitBuild) emitEntry(fn *fnSig) error {
	if _, err := u.functionReturn(fn); err != nil {
		return err
	}
	for _, typ := range append([]valType{fn.ret}, fn.params...) {
		noteArrayType(u.arrays, typ)
	}
	method, err := emitLateEntry(u.a.pool, fn)
	if err != nil {
		return err
	}
	u.programBuild.methods = append(u.programBuild.methods, method)
	u.entries[fn.jvm] = true
	scopedCallsNeeded = true
	return nil
}

// ownClasses adds the classes of the unit's types, and the views of the
// implementations that it tells the runtime of.
func (u *unitBuild) ownClasses() {
	if !activeDeadCode.evaluates() {
		u.declaredClasses()
	}
	for _, layout := range allImplementationLayouts(u.structs) {
		for _, iface := range u.described(layout) {
			if iface.implementation.target.same(layoutSelfType(layout)) {
				if view, _ := implementationView(layout, iface); view != "" {
					u.class(view)
				}
			}
		}
	}
}

func (u *unitBuild) declaredClasses() {
	for _, layout := range append(slices.Clone(u.structOrder), pendingStructs...) {
		if layout.primitiveType == nil && !libraryType(layoutSelfType(layout), map[string]bool{}) {
			u.class(layout.className)
		}
	}
	for _, class := range sortedKeys(allUnions) {
		if !libraryType(unionType(allUnions[class]), map[string]bool{}) {
			u.class(class)
		}
	}
	for _, class := range sortedKeys(allIfaces) {
		if iface := allIfaces[class]; iface.className != "" && !libraryType(valType{kind: kindInterface, class: iface.className, arguments: iface.args}, map[string]bool{}) {
			u.class(iface.className)
		}
	}
}

// describes reports a type whose implementations the jar lists, with the
// classes for its values: it is the unit's, or no linked program has its class.
func (u *unitBuild) describes(layout *structLayout) bool {
	return layout.primitiveType == nil &&
		(!activeDeadCode.evaluates() && !libraryType(layoutSelfType(layout), map[string]bool{}) || u.kept[layout.className] && activeDeadCode.linkedImage(layout.className) == "")
}

// described are the implementations for a type that the jar lists: all when it
// describes the type, or those that are the unit's.
func (u *unitBuild) described(layout *structLayout) []*ifaceLayout {
	if layout.primitiveType != nil {
		return nil
	}
	whole := u.describes(layout)
	if !whole && (!activeDeadCode.implements || activeDeadCode.evaluates()) {
		return nil
	}
	seen := layoutImplementations(layout)
	if !whole {
		for iface := range seen {
			if iface == nil || iface.implementation == nil || iface.implementation.site == nil || iface.implementation.site.home == nil ||
				libraryPackage(iface.implementation.site.home.full) {
				delete(seen, iface)
			}
		}
	}
	return distinctImplementations(seen)
}

// exitStatusViews are the views of the errors that the jar describes as an
// ExitStatus.
func (u *unitBuild) exitStatusViews() map[string]interfaceView {
	views := map[string]interfaceView{}
	for _, layout := range allImplementationLayouts(u.structs) {
		for _, iface := range u.described(layout) {
			if exitStatusInterface(iface) && iface.implementation.target.same(layoutSelfType(layout)) {
				if name, _ := implementationView(layout, iface); name != "" {
					views[name] = interfaceViews[name]
				}
			}
		}
	}
	return views
}

// runtimeClasses is the inventory of the runtime's classes, which the jar
// leaves out.
func (u *unitBuild) runtimeClasses() []byte {
	for _, library := range activeDeadCode.libraries {
		if !library.unit {
			return []byte(library.runtime)
		}
	}
	return nil
}

// compileUnitHosts compiles the host functions of the unit's packages.
func (u *unitBuild) compileUnitHosts() error {
	var externs []*javaExtern
	for _, fn := range u.lowered {
		if fn.extern != nil {
			externs = append(externs, fn.extern)
		}
	}
	if len(externs) == 0 {
		return nil
	}
	sort.Slice(externs, func(i, j int) bool { return externs[i].sig.jvm < externs[j].sig.jvm })
	if err := u.compileHostClasses(externs); err != nil {
		return err
	}
	for name := range u.hosts {
		delete(u.bodies, strings.TrimSuffix(name, ".class"))
	}
	return nil
}

// write gives the jar its classes and tables.
func (u *unitBuild) write(name string) ([]byte, error) {
	classes := map[string][]byte{}
	for class := range u.kept {
		if body := u.bodies[class]; body != nil {
			classes[class+".class"] = body
		}
	}
	for file, body := range u.hosts {
		classes[file] = body
	}
	var missing []string
	for method := range u.called {
		if len(u.names[method]) == 0 {
			missing = append(missing, method)
		}
	}
	if len(missing) != 0 {
		sort.Strings(missing)
		return nil, &linkedClassError{"no library function " + strings.Join(missing, ", ")}
	}
	if activeDeadCode.evaluates() {
		if err := u.checkShapes(); err != nil {
			return nil, err
		}
	}
	if err := unusedFailure(u.programBuild.pool); err != nil {
		return nil, err
	}
	images, err := programClassImages(&classImage{name: programClass, super: "java/lang/Object", methods: u.programBuild.methods, fields: u.fields, pool: u.programBuild.pool})
	if err != nil {
		return nil, err
	}
	for file, body := range images {
		classes[file] = body
	}
	for file, body := range u.tables {
		classes[file] = body
	}
	activeDeadCode.late.entries = u.entries
	classes[dynamicABIPath] = dynamicABIMetadata(u.lowered, name)
	if activeDeadCode.evaluates() {
		classes[evaluationPath] = []byte{}
	} else {
		classes[dynamicLocalABIPath] = dynamicLocalABIMetadata(u.lowered, name)
		classes[dynamicGenericExportsPath] = dynamicGenericExportMetadata(u.lowered, name)
	}
	classes["META-INF/able-entry-executor"] = []byte("virtual\n")
	classes[sourceSitesPath] = sourceMetadata()
	classes[interfaceProofsPath] = foreignInterfaceProofMetadata(classes, u.structs, u)
	classes[foreignDefaultsPath] = foreignDefaultMetadata(u)
	classes[foreignGenericSlotsPath] = foreignGenericSlotMetadata(u)
	classes[interfaceDemandsPath] = interfaceDemandMetadata()
	return classTables(classes, u.arrays, u.structs, u)
}
