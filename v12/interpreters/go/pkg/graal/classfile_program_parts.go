package graal

import (
	"encoding/binary"
	"fmt"
	"os"
	"slices"
	"strconv"
)

// Program class parts.
//
// The compiler emits every function into able.prog.Program. A program that
// uses a large share of the stdlib can need more constant pool entries (or
// methods) than one class file allows. Its methods are then distributed over
// a chain of superclasses, Program -> Program$Part1 -> ... -> Object. Every
// call site keeps naming Program: JVM method resolution also finds static
// methods a superclass declares (JVMS 5.4.3.3), so no other class changes and
// the JIT sees the same direct static calls. Each class gets a constant pool
// rebuilt from the original one with only the entries its own methods use.
// A program that fits one class is emitted exactly as before.
//
// Lines stand for source sites. Past 65535 sites each part numbers its own.

const (
	programPartPrefix = programClass + "$Part"
	classPoolLimit    = 0xffff
	classMethodLimit  = 0xffff
	classLineLimit    = 0xffff
	// Class-level constants a part adds besides its methods' references:
	// its own and its superclass name, attribute names, slack.
	programPartOverhead = 64
)

// forcedPartMethods is a testing knob: ABLE_GRAAL_PROGRAM_PART_METHODS=n
// splits every program, at most n movable methods per part. The JVM loads a
// superclass chain recursively, so keep n large enough for a short chain
// (64 suits programs that use the stdlib).
//
// The other lowering knob is ABLE_GRAAL_PRUNE (dead_code.go): a program lowers
// only the functions its entry points reach; =off lowers everything (to
// compare sizes or rule pruning out), =strict fails the compile where the
// analysis dropped a body the program references instead of falling back to a
// full lowering, and ABLE_GRAAL_PRUNE_DEBUG=1 reports what was pruned.
func forcedPartMethods() int {
	if n, err := strconv.Atoi(os.Getenv("ABLE_GRAAL_PROGRAM_PART_METHODS")); err == nil && n > 0 {
		return n
	}
	return 0
}

// programClassImages returns the class files that hold Program's methods.
func programClassImages(program *classImage) (map[string][]byte, error) {
	program.reserveConstants()
	forced := forcedPartMethods()
	if forced == 0 && program.pool.count() <= classPoolLimit && len(sourceSites) <= classLineLimit && len(program.methods) <= classMethodLimit {
		return map[string][]byte{program.name + ".class": program.bytes()}, nil
	}
	parts, err := splitProgramClass(program, classPoolLimit, forced)
	if err != nil {
		return nil, &programTooLargeError{class: javaClassName(program.name), cause: err}
	}
	classes := make(map[string][]byte, len(parts))
	for _, part := range parts {
		classes[part.name+".class"] = part.bytes()
	}
	return classes, nil
}

func javaClassName(internal string) string {
	out := []byte(internal)
	for i, c := range out {
		if c == '/' {
			out[i] = '.'
		}
	}
	return string(out)
}

// reserveConstants adds the class-level constants bytes() writes, so the pool
// count is final before the size decision.
func (c *classImage) reserveConstants() {
	c.pool.classIndex(c.name)
	c.pool.classIndex(c.super)
	for _, iface := range c.interfaces {
		c.pool.classIndex(iface)
	}
	for _, field := range c.fields {
		c.pool.utf8Index(field.name)
		c.pool.utf8Index(field.desc)
	}
	for _, method := range c.methods {
		c.pool.utf8Index(method.name)
		c.pool.utf8Index(method.desc)
	}
	if len(c.pool.bootstraps) != 0 {
		c.pool.utf8Index("BootstrapMethods")
	}
}

type programPart struct {
	methods []methodInfo
	have    map[int]bool
	size    int
	lines   map[int]int // the line of a source site, when parts number their own
}

// addSites numbers the sites of a method.
func (p *programPart) addSites(sites []int) {
	for _, site := range sites {
		if site != 0 && p.lines[site] == 0 {
			if p.lines == nil {
				p.lines = map[int]int{}
			}
			p.lines[site] = len(p.lines) + 1
		}
	}
}

// splitProgramClass keeps in Program the methods whose behavior depends on
// their declaring class, then fills Program and as many parts as needed with
// the remaining methods in emission order, so the output is deterministic.
func splitProgramClass(program *classImage, limit, forced int) ([]*classImage, error) {
	if program.super != "java/lang/Object" || len(program.interfaces) != 0 {
		return nil, fmt.Errorf("unexpected class shape")
	}
	src := readSourcePool(program.pool)
	if err := src.checkRefs(); err != nil {
		return nil, err
	}
	anchored := src.handleTargets(program.name)
	budget := limit - programPartOverhead
	type planned struct {
		method methodInfo
		refs   []int
	}
	// Bound methods run only in Program. Linking methods have call sites that are
	// linked for Program: those that don't fit there are linked through
	// PartLinks.
	var bound, linking, movable []planned
	for _, method := range program.methods {
		refs, direct, err := src.methodReferences(method)
		if err != nil {
			return nil, fmt.Errorf("method %s: %w", method.name, err)
		}
		entry := planned{method: method, refs: refs}
		switch {
		case src.classBound(method, direct) || anchored[method.name+method.desc]:
			bound = append(bound, entry)
		case src.linksForProgram(direct):
			linking = append(linking, entry)
		default:
			movable = append(movable, entry)
		}
	}
	ownLines := len(sourceSites) > classLineLimit
	partSites = nil
	newPart := func() *programPart { return &programPart{have: map[int]bool{}} }
	add := func(part *programPart, entry planned) {
		for _, ref := range entry.refs {
			if !part.have[ref] {
				part.have[ref] = true
				part.size += src.width(ref)
			}
		}
		part.size += 2 // the method's name and descriptor
		if ownLines {
			part.addSites(src.methodSites(entry.method))
		}
		part.methods = append(part.methods, entry.method)
	}
	cost := func(part *programPart, entry planned) int {
		size := 2
		for _, ref := range entry.refs {
			if !part.have[ref] {
				size += src.width(ref)
			}
		}
		return size
	}
	head := newPart()
	head.size = 2 * len(program.fields)
	for _, entry := range bound {
		add(head, entry)
	}
	full := func(part *programPart, entry planned) bool {
		return part.size+cost(part, entry) > budget || ownLines && len(part.lines)+len(src.methodSites(entry.method)) > classLineLimit
	}
	if len(head.lines) > classLineLimit {
		return nil, fmt.Errorf("its class-bound methods alone have %d source sites", len(head.lines))
	}
	if head.size > budget || len(head.methods) > classMethodLimit {
		return nil, fmt.Errorf("its class-bound methods alone need %d constants", head.size)
	}
	for forced == 0 && len(linking) != 0 && !full(head, linking[0]) && len(head.methods) < classMethodLimit {
		add(head, linking[0])
		linking = linking[1:]
	}
	movable = append(linking, movable...)
	parts := []*programPart{head}
	current := head
	methodCap := classMethodLimit
	if forced > 0 {
		methodCap = forced
		current = newPart()
		parts = append(parts, current)
	}
	for _, entry := range movable {
		if full(current, entry) || len(current.methods) >= methodCap {
			current = newPart()
			parts = append(parts, current)
			if cost(current, entry) > budget {
				return nil, fmt.Errorf("method %s alone needs %d constants", entry.method.name, cost(current, entry))
			}
		}
		add(current, entry)
	}
	images := make([]*classImage, len(parts))
	for i, part := range parts {
		name, super := program.name, "java/lang/Object"
		if i > 0 {
			name = programPartPrefix + strconv.Itoa(i)
		}
		if i+1 < len(parts) {
			super = programPartPrefix + strconv.Itoa(i+1)
		}
		image := &classImage{name: name, super: super, access: 0x0021, pool: newConstPool()}
		if i == 0 {
			image.access = program.access
			image.fields = program.fields
		}
		imp := newPoolImporter(src, image.pool)
		imp.part = i > 0
		for _, method := range part.methods {
			attr, err := remapCodeAttribute(method.attribute, method.wide, src.text, imp.index)
			if err != nil {
				return nil, fmt.Errorf("method %s: %w", method.name, err)
			}
			if ownLines {
				table := src.lineTable(method)
				for i, site := range src.methodSites(method) {
					binary.BigEndian.PutUint16(attr[table+4*i+2:], uint16(part.lines[site]))
				}
			}
			method.attribute, method.wide, method.sites = attr, nil, nil
			// Parts call each other's methods: none may stay private.
			method.access &^= 0x0002
			image.methods = append(image.methods, method)
		}
		if ownLines {
			sites := make([]int, len(part.lines))
			for site, line := range part.lines {
				sites[line-1] = site
			}
			if partSites == nil {
				partSites = map[string][]int{}
			}
			partSites[name] = sites
		}
		images[i] = image
	}
	return images, nil
}

// sourcePool is a read-only view of a finished constant pool by index.
type sourcePool struct {
	tags    []byte
	bodies  [][]byte
	refs    [][]int
	strings map[int]string
	boots   []bootstrapMethod
}

func readSourcePool(p *constPool) *sourcePool {
	n := p.count()
	src := &sourcePool{tags: make([]byte, n), bodies: make([][]byte, n), refs: make([][]int, n), strings: map[int]string{}, boots: p.bootstraps}
	index := 1
	for _, item := range p.items {
		src.tags[index] = item.tag
		src.bodies[index] = item.body
		src.refs[index] = item.refs
		if item.tag == 1 {
			if text, ok := decodeModifiedUTF8(item.body[2:]); ok {
				src.strings[index] = text
			}
		}
		index += item.width
	}
	return src
}

func (s *sourcePool) text(index int) string {
	return s.strings[index]
}

func (s *sourcePool) width(index int) int {
	if s.tags[index] == 5 || s.tags[index] == 6 {
		return 2
	}
	return 1
}

func (s *sourcePool) valid(index int) bool {
	return index > 0 && index < len(s.tags) && s.tags[index] != 0
}

// constRefOffsets lists where an entry's body stores constant indices.
func constRefOffsets(tag byte) []int {
	switch tag {
	case 7, 8, 16:
		return []int{0}
	case 9, 10, 11, 12:
		return []int{0, 2}
	case 15:
		return []int{1}
	case 17, 18:
		return []int{2}
	}
	return nil
}

// ref is the i-th constant an entry names, at full width.
func (s *sourcePool) ref(index, i int) int {
	if refs := s.refs[index]; i < len(refs) {
		return refs[i]
	}
	return int(binary.BigEndian.Uint16(s.bodies[index][constRefOffsets(s.tags[index])[i]:]))
}

// bootstrapIndex is a dynamic constant's BootstrapMethods entry.
func (s *sourcePool) bootstrapIndex(index int) int {
	return int(binary.BigEndian.Uint16(s.bodies[index]))
}

// dependencies lists the constants an entry refers to, bootstrap arguments
// of a dynamic call site included.
func (s *sourcePool) dependencies(index int) []int {
	offsets := constRefOffsets(s.tags[index])
	deps := make([]int, 0, len(offsets))
	for i := range offsets {
		deps = append(deps, s.ref(index, i))
	}
	if tag := s.tags[index]; tag == 17 || tag == 18 {
		boot := s.boots[s.bootstrapIndex(index)]
		deps = append(append(deps, boot.handle), boot.args...)
	}
	return deps
}

// checkRefs fails for entries whose truncated body is all that is known.
func (s *sourcePool) checkRefs() error {
	if len(s.tags) <= 0x10000 {
		return nil
	}
	for index, tag := range s.tags {
		if want := len(constRefOffsets(tag)); want != 0 && len(s.refs[index]) != want {
			return fmt.Errorf("constant %d (tag %d) lacks full-width references", index, tag)
		}
	}
	return nil
}

// methodReferences returns every constant a method's code needs, closed over
// dependencies, in first-use order, and the constants its instructions name
// directly.
func (s *sourcePool) methodReferences(method methodInfo) ([]int, []int, error) {
	if method.abstract || len(method.attribute) == 0 {
		return nil, nil, fmt.Errorf("no code")
	}
	seen := map[int]bool{}
	var refs, direct []int
	var visit func(int) error
	visit = func(index int) error {
		if seen[index] {
			return nil
		}
		if !s.valid(index) {
			return fmt.Errorf("invalid constant index %d", index)
		}
		seen[index] = true
		refs = append(refs, index)
		for _, dep := range s.dependencies(index) {
			if err := visit(dep); err != nil {
				return err
			}
		}
		return nil
	}
	_, err := remapCodeAttribute(method.attribute, method.wide, s.text, func(index int) (int, error) {
		direct = append(direct, index)
		return 1, visit(index)
	})
	return refs, direct, err
}

// lineTable is the offset of the first line entry in a method's attribute, 0
// without a table.
func (s *sourcePool) lineTable(method methodInfo) int {
	attr := method.attribute
	at := 14 + int(binary.BigEndian.Uint32(attr[10:]))
	at += 4 + 8*int(binary.BigEndian.Uint16(attr[at:])) // handlers, attribute count
	for at < len(attr) {
		name, wide := method.wide[at]
		if !wide {
			name = int(binary.BigEndian.Uint16(attr[at:]))
		}
		if s.text(name) == "LineNumberTable" {
			return at + 8
		}
		at += 6 + int(binary.BigEndian.Uint32(attr[at+2:]))
	}
	return 0
}

// methodSites lists the source site of each line entry of a method.
func (s *sourcePool) methodSites(method methodInfo) []int {
	if method.sites != nil {
		return method.sites
	}
	table := s.lineTable(method)
	if table == 0 {
		return nil
	}
	sites := make([]int, binary.BigEndian.Uint16(method.attribute[table-2:]))
	for i := range sites {
		sites[i] = int(binary.BigEndian.Uint16(method.attribute[table+4*i+2:]))
	}
	return sites
}

// memberRef names the class, member name and descriptor of a field, method
// or interface method reference.
func (s *sourcePool) memberRef(index int) (class, name, desc string) {
	nat := s.ref(index, 1)
	return s.text(s.ref(s.ref(index, 0), 0)), s.text(s.ref(nat, 0)), s.text(s.ref(nat, 1))
}

// classBound reports methods that must stay declared by Program itself:
// instance, synchronized and entry methods, and methods that look up their
// own class.
func (s *sourcePool) classBound(method methodInfo, direct []int) bool {
	if method.access&0x0008 == 0 || method.access&0x0520 != 0 {
		return true
	}
	switch method.name {
	case "main", "<clinit>", "<init>", "$initialize", "$uninitialized", "$scopedOwner":
		return true
	}
	for _, index := range direct {
		switch s.tags[index] {
		case 17:
			return true
		case 10:
			if class, name, _ := s.memberRef(index); class == "java/lang/invoke/MethodHandles" && name == "lookup" {
				return true
			}
		}
	}
	return false
}

// linksForProgram reports methods with a dynamic call site whose linker uses
// its caller class, to find the state of the program.
func (s *sourcePool) linksForProgram(direct []int) bool {
	return slices.ContainsFunc(direct, func(index int) bool {
		return s.tags[index] == 18 && s.usesCaller(s.boots[s.bootstrapIndex(index)])
	})
}

func (s *sourcePool) usesCaller(boot bootstrapMethod) bool {
	class, name, _ := s.memberRef(s.ref(boot.handle, 0))
	return class != "java/lang/invoke/StringConcatFactory" && (class != futuresClass || name != "bootstrapPoll")
}

// handleTargets lists the methods of class that method handle constants name
// (call-profile bodies, for one): their declaring class must stay the class
// the handle's user runs in.
func (s *sourcePool) handleTargets(class string) map[string]bool {
	targets := map[string]bool{}
	for index, tag := range s.tags {
		if tag != 15 {
			continue
		}
		if owner, name, desc := s.memberRef(s.ref(index, 0)); owner == class {
			targets[name+desc] = true
		}
	}
	return targets
}

// poolImporter copies constants of a source pool into another pool on first
// use, deduplicating equal entries.
type poolImporter struct {
	src    *sourcePool
	dst    *constPool
	mapped map[int]int
	raw    map[string]int
	boots  map[int]int
	part   bool // dst belongs to a part: its call sites are linked for Program
}

func newPoolImporter(src *sourcePool, dst *constPool) *poolImporter {
	return &poolImporter{src: src, dst: dst, mapped: map[int]int{}, raw: map[string]int{}, boots: map[int]int{}}
}

func (im *poolImporter) index(index int) (int, error) {
	if mapped, ok := im.mapped[index]; ok {
		return mapped, nil
	}
	src := im.src
	if !src.valid(index) {
		return 0, fmt.Errorf("invalid constant index %d", index)
	}
	tag := src.tags[index]
	var mapped int
	switch tag {
	case 1:
		if text, ok := src.strings[index]; ok {
			mapped = im.dst.utf8Index(text)
		} else {
			mapped = im.add(tag, src.bodies[index], nil)
		}
	case 3, 4, 5, 6:
		mapped = im.add(tag, src.bodies[index], nil)
	case 7, 8, 9, 10, 11, 12, 15, 16, 17, 18:
		if text, ok := src.strings[src.ref(index, 0)]; ok && tag == 7 {
			mapped = im.dst.classIndex(text)
			break
		}
		body := append([]byte(nil), src.bodies[index]...)
		offsets := constRefOffsets(tag)
		refs := make([]int, len(offsets))
		for i, at := range offsets {
			ref, err := im.index(src.ref(index, i))
			if err != nil {
				return 0, err
			}
			refs[i] = ref
			binary.BigEndian.PutUint16(body[at:], uint16(ref))
		}
		if tag == 17 || tag == 18 {
			boot, err := im.bootstrap(src.bootstrapIndex(index))
			if err != nil {
				return 0, err
			}
			binary.BigEndian.PutUint16(body, uint16(boot))
		}
		mapped = im.add(tag, body, refs)
	default:
		return 0, fmt.Errorf("unsupported constant tag %d", tag)
	}
	im.mapped[index] = mapped
	return mapped, nil
}

func (im *poolImporter) add(tag byte, body []byte, refs []int) int {
	key := string(append([]byte{tag}, body...))
	if index, ok := im.raw[key]; ok {
		return index
	}
	width := 1
	if tag == 5 || tag == 6 {
		width = 2
	}
	index := im.dst.addRefs(tag, body, width, refs...)
	im.raw[key] = index
	return index
}

func (im *poolImporter) bootstrap(index int) (int, error) {
	if mapped, ok := im.boots[index]; ok {
		return mapped, nil
	}
	boot := im.src.boots[index]
	handle, err := im.index(boot.handle)
	if err != nil {
		return 0, err
	}
	copied := bootstrapMethod{handle: handle}
	if im.part && im.src.usesCaller(boot) {
		ref := im.dst.methodRef("able/prog/PartLinks", "link", "(Ljava/lang/invoke/MethodHandles$Lookup;Ljava/lang/String;Ljava/lang/invoke/MethodType;[Ljava/lang/Object;)Ljava/lang/invoke/CallSite;")
		linker := [3]byte{6, byte(ref >> 8), byte(ref)} // REF_invokeStatic
		copied = bootstrapMethod{handle: im.add(15, linker[:], []int{ref}), args: []int{handle}}
	}
	for _, arg := range boot.args {
		mapped, err := im.index(arg)
		if err != nil {
			return 0, err
		}
		copied.args = append(copied.args, mapped)
	}
	mapped := len(im.dst.bootstraps)
	im.dst.bootstraps = append(im.dst.bootstraps, copied)
	im.boots[index] = mapped
	return mapped, nil
}

// programTooLargeError reports a program past the JVM's constant pool limit
// that splitting its class cannot bring under it.
type programTooLargeError struct {
	class string
	cause error
}

func (e *programTooLargeError) Error() string {
	return fmt.Sprintf("generated class %s is too large for the JVM and cannot be split: %v", e.class, e.cause)
}

func (e *programTooLargeError) Unwrap() error { return e.cause }
