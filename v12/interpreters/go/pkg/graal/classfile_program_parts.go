package graal

import (
	"encoding/binary"
	"fmt"
	"os"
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

const (
	programPartPrefix = programClass + "$Part"
	classPoolLimit    = 0xffff
	classMethodLimit  = 0xffff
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
	if forced == 0 && program.pool.count() <= classPoolLimit && len(program.methods) <= classMethodLimit {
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
	var pinned, movable []planned
	for _, method := range program.methods {
		refs, direct, err := src.methodReferences(method)
		if err != nil {
			return nil, fmt.Errorf("method %s: %w", method.name, err)
		}
		entry := planned{method: method, refs: refs}
		if src.classBound(method, direct) || anchored[method.name+method.desc] {
			pinned = append(pinned, entry)
		} else {
			movable = append(movable, entry)
		}
	}
	newPart := func() *programPart { return &programPart{have: map[int]bool{}} }
	add := func(part *programPart, entry planned) {
		for _, ref := range entry.refs {
			if !part.have[ref] {
				part.have[ref] = true
				part.size += src.width(ref)
			}
		}
		part.size += 2 // the method's name and descriptor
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
	for _, entry := range pinned {
		add(head, entry)
	}
	if head.size > budget || len(head.methods) > classMethodLimit {
		return nil, fmt.Errorf("its class-bound methods alone need %d constants", head.size)
	}
	parts := []*programPart{head}
	current := head
	methodCap := classMethodLimit
	if forced > 0 {
		methodCap = forced
		current = newPart()
		parts = append(parts, current)
	}
	for _, entry := range movable {
		if current.size+cost(current, entry) > budget || len(current.methods) >= methodCap {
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
		for _, method := range part.methods {
			attr, err := remapCodeAttribute(method.attribute, method.wide, src.text, imp.index)
			if err != nil {
				return nil, fmt.Errorf("method %s: %w", method.name, err)
			}
			method.attribute, method.wide = attr, nil
			// Parts call each other's methods: none may stay private.
			method.access &^= 0x0002
			image.methods = append(image.methods, method)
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

// memberRef names the class, member name and descriptor of a field, method
// or interface method reference.
func (s *sourcePool) memberRef(index int) (class, name, desc string) {
	nat := s.ref(index, 1)
	return s.text(s.ref(s.ref(index, 0), 0)), s.text(s.ref(nat, 0)), s.text(s.ref(nat, 1))
}

// classBound reports methods that must stay declared by Program itself:
// instance, synchronized and entry methods, and methods whose call sites or
// lookups see their caller class (dynamic call sites other than string
// concatenation key runtime state by the calling class).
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
		case 17, 18:
			handle := s.boots[s.bootstrapIndex(index)].handle
			class, name, _ := s.memberRef(s.ref(handle, 0))
			if class != "java/lang/invoke/StringConcatFactory" || name != "makeConcatWithConstants" {
				return true
			}
		case 10:
			if class, name, _ := s.memberRef(index); class == "java/lang/invoke/MethodHandles" && name == "lookup" {
				return true
			}
		}
	}
	return false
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
