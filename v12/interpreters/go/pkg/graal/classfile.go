package graal

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

const (
	vtTop = iota
	vtInt
	vtLong
	vtFloat
	vtDouble
	vtPad
	vtObject
	vtNull
)

type vinfo struct {
	kind  int
	class string
}

type constPool struct {
	items      []cpItem
	utf8       map[string]int
	class      map[string]int
	nat        map[string]int
	meth       map[string]int
	imeth      map[string]int
	field      map[string]int
	longs      map[int64]int
	ints       map[int32]int
	strs       map[string]int
	dynamic    map[string]int
	bootstraps []bootstrapMethod
	// lateBootstrap is one more than the index of the late bodies' bootstrap.
	lateBootstrap int
	slots         int
}

type cpItem struct {
	tag   byte
	body  []byte
	width int
	// refs holds the full indices of the constants body names, in field
	// order; body truncates indices past 0xffff (see classfile_program_parts.go).
	refs []int
}

// wideConst records a constant index past 0xffff where a class file holds a
// u2: at is a byte offset in the enclosing code or attribute.
type wideConst struct {
	at    int
	index int
}

func newConstPool() *constPool {
	return &constPool{
		utf8:  map[string]int{},
		class: map[string]int{},
		nat:   map[string]int{},
		meth:  map[string]int{},
		imeth: map[string]int{},
		field: map[string]int{},
		longs: map[int64]int{},
		ints:  map[int32]int{},
		strs:  map[string]int{},
	}
}

func (p *constPool) add(tag byte, body []byte, width int) int {
	return p.addRefs(tag, body, width)
}

// addRefs adds an entry whose body names other constants by index.
func (p *constPool) addRefs(tag byte, body []byte, width int, refs ...int) int {
	idx := p.slots + 1
	p.slots += width
	p.items = append(p.items, cpItem{tag: tag, body: body, width: width, refs: refs})
	return idx
}

func (p *constPool) intIndex(value int32) int {
	if index, ok := p.ints[value]; ok {
		return index
	}
	var data [4]byte
	binary.BigEndian.PutUint32(data[:], uint32(value))
	index := p.add(3, data[:], 1)
	p.ints[value] = index
	return index
}

func (p *constPool) utf8Index(s string) int {
	if idx, ok := p.utf8[s]; ok {
		return idx
	}
	encoded := modifiedUTF8(s)
	body := make([]byte, 2+len(encoded))
	binary.BigEndian.PutUint16(body[:2], uint16(len(encoded)))
	copy(body[2:], encoded)
	idx := p.add(1, body, 1)
	p.utf8[s] = idx
	return idx
}

func (p *constPool) classIndex(internal string) int {
	if idx, ok := p.class[internal]; ok {
		return idx
	}
	name := p.utf8Index(internal)
	body := make([]byte, 2)
	binary.BigEndian.PutUint16(body, uint16(name))
	idx := p.addRefs(7, body, 1, name)
	p.class[internal] = idx
	return idx
}

func (p *constPool) nameAndType(name, desc string) int {
	key := name + " " + desc
	if idx, ok := p.nat[key]; ok {
		return idx
	}
	body := make([]byte, 4)
	nameIndex, descIndex := p.utf8Index(name), p.utf8Index(desc)
	binary.BigEndian.PutUint16(body[0:2], uint16(nameIndex))
	binary.BigEndian.PutUint16(body[2:4], uint16(descIndex))
	idx := p.addRefs(12, body, 1, nameIndex, descIndex)
	p.nat[key] = idx
	return idx
}

func (p *constPool) methodRef(class, name, desc string) int {
	key := class + "." + name + desc
	if idx, ok := p.meth[key]; ok {
		return idx
	}
	if activeDeadCode != nil {
		activeDeadCode.noteMethod(p, class, name)
	}
	body := make([]byte, 4)
	classRef, natRef := p.classIndex(class), p.nameAndType(name, desc)
	binary.BigEndian.PutUint16(body[0:2], uint16(classRef))
	binary.BigEndian.PutUint16(body[2:4], uint16(natRef))
	idx := p.addRefs(10, body, 1, classRef, natRef)
	p.meth[key] = idx
	return idx
}

func (p *constPool) interfaceMethodRef(class, name, desc string) int {
	key := class + "." + name + desc
	if idx, ok := p.imeth[key]; ok {
		return idx
	}
	if activeDeadCode != nil {
		activeDeadCode.noteMethod(p, class, name)
	}
	body := make([]byte, 4)
	classRef, natRef := p.classIndex(class), p.nameAndType(name, desc)
	binary.BigEndian.PutUint16(body[0:2], uint16(classRef))
	binary.BigEndian.PutUint16(body[2:4], uint16(natRef))
	idx := p.addRefs(11, body, 1, classRef, natRef)
	p.imeth[key] = idx
	return idx
}

func (p *constPool) fieldRef(class, name, desc string) int {
	key := class + "." + name + desc
	if idx, ok := p.field[key]; ok {
		return idx
	}
	body := make([]byte, 4)
	classRef, natRef := p.classIndex(class), p.nameAndType(name, desc)
	binary.BigEndian.PutUint16(body[0:2], uint16(classRef))
	binary.BigEndian.PutUint16(body[2:4], uint16(natRef))
	idx := p.addRefs(9, body, 1, classRef, natRef)
	p.field[key] = idx
	return idx
}

func (p *constPool) stringIndex(s string) int {
	if idx, ok := p.strs[s]; ok {
		return idx
	}
	raw := modifiedUTF8(s)
	body := make([]byte, 2+len(raw))
	binary.BigEndian.PutUint16(body[:2], uint16(len(raw)))
	copy(body[2:], raw)
	utf := p.add(1, body, 1)
	ref := make([]byte, 2)
	binary.BigEndian.PutUint16(ref, uint16(utf))
	idx := p.addRefs(8, ref, 1, utf)
	p.strs[s] = idx
	return idx
}

func (p *constPool) longIndex(v int64) int {
	if idx, ok := p.longs[v]; ok {
		return idx
	}
	body := make([]byte, 8)
	binary.BigEndian.PutUint64(body, uint64(v))
	idx := p.add(5, body, 2)
	p.longs[v] = idx
	return idx
}

// count is the constant_pool_count a class file records: one more than the
// slots the items use. The JVM limit is 65535.
func (p *constPool) count() int {
	return p.slots + 1
}

func (p *constPool) bytes() []byte {
	count := p.count()
	var buf bytes.Buffer
	var n [2]byte
	binary.BigEndian.PutUint16(n[:], uint16(count))
	buf.Write(n[:])
	for _, item := range p.items {
		buf.WriteByte(item.tag)
		buf.Write(item.body)
	}
	return buf.Bytes()
}

type patch struct {
	opPos int
	label string
}

type frameSnap struct {
	pc     int
	stack  []vinfo
	locals []vinfo
}

type assembler struct {
	scratch         *scratchInitializers
	err             error
	pool            *constPool
	code            []byte
	stack           []vinfo
	locals          []vinfo
	maxStack        int
	maxLocal        int
	labels          map[string]int
	patches         []patch
	widePatches     []widePatch
	frames          []frameSnap
	targets         map[string]bool
	handlers        []exRange
	sourceSite      int
	sourcePositions []sourcePosition
	backedge        func()
	// Constant indices past 0xffff in code and in the stack map.
	wideCode, wideFrames []wideConst
}

type exRange struct {
	start   string
	end     string
	handler string
	catch   string
}

func newAssembler(pool *constPool) *assembler {
	return &assembler{
		pool:    pool,
		labels:  map[string]int{},
		targets: map[string]bool{},
	}
}

func (a *assembler) slotWidth(v vinfo) int {
	if v.kind == vtLong || v.kind == vtDouble {
		return 2
	}
	return 1
}

func (a *assembler) stackDepth() int {
	n := 0
	for _, v := range a.stack {
		n += a.slotWidth(v)
	}
	return n
}

func (a *assembler) push(v vinfo) {
	a.stack = append(a.stack, v)
	if d := a.stackDepth(); d > a.maxStack {
		a.maxStack = d
	}
}

func (a *assembler) pop(kind int) vinfo {
	if len(a.stack) == 0 {
		panic("operand stack underflow")
	}
	v := a.stack[len(a.stack)-1]
	a.stack = a.stack[:len(a.stack)-1]
	if kind != -1 && v.kind != kind {
		panic(fmt.Sprintf("operand stack kind %d, want %d", v.kind, kind))
	}
	return v
}

func (a *assembler) noteLocal(slot int, v vinfo) {
	need := slot + a.slotWidth(v)
	for len(a.locals) < need {
		a.locals = append(a.locals, vinfo{kind: vtTop})
	}
	// Writing one half of a wide value leaves the other half unusable.
	if a.locals[slot].kind == vtPad && slot > 0 {
		a.locals[slot-1] = vinfo{kind: vtTop}
	}
	if need < len(a.locals) && a.locals[need].kind == vtPad {
		a.locals[need] = vinfo{kind: vtTop}
	}
	a.locals[slot] = v
	if v.kind == vtLong || v.kind == vtDouble {
		a.locals[slot+1] = vinfo{kind: vtPad}
	}
	if need > a.maxLocal {
		a.maxLocal = need
	}
}

func (a *assembler) growLocals(n int) {
	for len(a.locals) < n {
		a.locals = append(a.locals, vinfo{kind: vtTop})
	}
	if n > a.maxLocal {
		a.maxLocal = n
	}
}

func (a *assembler) u8(op byte) {
	a.code = append(a.code, op)
}

func (a *assembler) insnIndex(op byte, index int) {
	if index > 0xffff {
		a.wideCode = append(a.wideCode, wideConst{at: len(a.code) + 1, index: index})
	}
	var buf [2]byte
	binary.BigEndian.PutUint16(buf[:], uint16(index))
	a.code = append(a.code, op, buf[0], buf[1])
}

func (a *assembler) branch(op byte, label string) {
	a.targets[label] = true
	a.patches = append(a.patches, patch{opPos: len(a.code), label: label})
	a.code = append(a.code, op, 0, 0)
}

func (a *assembler) label(name string) {
	if _, ok := a.labels[name]; ok {
		panic("duplicate label " + name)
	}
	a.labels[name] = len(a.code)
	a.frames = append(a.frames, frameSnap{
		pc:     len(a.code),
		stack:  append([]vinfo(nil), a.stack...),
		locals: append([]vinfo(nil), a.locals...),
	})
}

func (a *assembler) setStack(stack []vinfo) {
	a.stack = append([]vinfo(nil), stack...)
}

func (a *assembler) iconst(v int) {
	if int64(v) != int64(int32(v)) {
		panic("JVM int constant out of range")
	}
	switch v {
	case -1:
		a.u8(0x02)
	case 0:
		a.u8(0x03)
	case 1:
		a.u8(0x04)
	case 2:
		a.u8(0x05)
	case 3:
		a.u8(0x06)
	case 4:
		a.u8(0x07)
	case 5:
		a.u8(0x08)
	default:
		if v >= -128 && v <= 127 {
			a.u8(0x10)
			a.u8(byte(int8(v)))
			break
		}
		if v < -32768 || v > 32767 {
			a.insnIndex(0x13, a.pool.intIndex(int32(v))) // ldc_w
			break
		}
		var buf [2]byte
		binary.BigEndian.PutUint16(buf[:], uint16(int16(v)))
		a.code = append(a.code, 0x11, buf[0], buf[1])
	}
	a.push(vinfo{kind: vtInt})
}

func (a *assembler) iload(slot int) {
	if slot+1 > a.maxLocal {
		a.maxLocal = slot + 1
	}
	a.localInstruction(0x15, slot, 1)
	a.push(vinfo{kind: vtInt})
}

func (a *assembler) istore(slot int) {
	a.pop(vtInt)
	a.localInstruction(0x36, slot, 1)
	a.noteLocal(slot, vinfo{kind: vtInt})
}

func (a *assembler) ldcString(s string) {
	if len(modifiedUTF8(s)) > 65535 {
		class, err := cachedLargeString(s)
		if err != nil {
			a.err = err
			s = "" // Keep stack accounting valid until finish reports the error.
		} else {
			a.getstatic(class, "value", "Ljava/lang/String;")
			return
		}
	}
	a.insnIndex(0x13, a.pool.stringIndex(s))
	a.push(vinfo{kind: vtObject, class: "java/lang/String"})
}

func (a *assembler) lconst(v int64) {
	switch v {
	case 0:
		a.u8(0x09)
	case 1:
		a.u8(0x0a)
	default:
		a.insnIndex(0x14, a.pool.longIndex(v))
	}
	a.push(vinfo{kind: vtLong})
}

func (a *assembler) lload(slot int) {
	if slot+2 > a.maxLocal {
		a.maxLocal = slot + 2
	}
	a.localInstruction(0x16, slot, 2)
	a.push(vinfo{kind: vtLong})
}

func (a *assembler) lstore(slot int) {
	a.pop(vtLong)
	a.localInstruction(0x37, slot, 2)
	a.noteLocal(slot, vinfo{kind: vtLong})
}

func (a *assembler) aload(slot int) {
	if slot+1 > a.maxLocal {
		a.maxLocal = slot + 1
	}
	a.localInstruction(0x19, slot, 1)
	if slot >= len(a.locals) || a.locals[slot].kind != vtObject {
		panic("aload of non-object local")
	}
	a.push(a.locals[slot])
}

func (a *assembler) astore(slot int, class string) {
	a.pop(vtObject)
	a.localInstruction(0x3a, slot, 1)
	a.noteLocal(slot, vinfo{kind: vtObject, class: a.scratchClass(slot, class)})
}

func (a *assembler) popCat1() {
	a.pop(vtObject)
	a.u8(0x57)
}

func (a *assembler) popLong() {
	a.pop(vtLong)
	a.u8(0x58)
}

func (a *assembler) popInt() {
	a.pop(vtInt)
	a.u8(0x57)
}

func (a *assembler) ixor() {
	a.pop(vtInt)
	a.pop(vtInt)
	a.u8(0x82)
	a.push(vinfo{kind: vtInt})
}

func (a *assembler) ifIcmp(op byte, label string) {
	a.pop(vtInt)
	a.pop(vtInt)
	a.branch(op, label)
}

func (a *assembler) dup() {
	if len(a.stack) == 0 || a.slotWidth(a.stack[len(a.stack)-1]) == 2 {
		panic("dup requires a category-1 value")
	}
	a.push(a.stack[len(a.stack)-1])
	a.u8(0x59)
}

func (a *assembler) retV() {
	a.u8(0xb1)
	a.stack = nil
}

func (a *assembler) lreturn() {
	a.pop(vtLong)
	a.u8(0xad)
	a.stack = nil
}

func (a *assembler) ireturn() {
	a.pop(vtInt)
	a.u8(0xac)
	a.stack = nil
}

func (a *assembler) areturn() {
	a.pop(vtObject)
	a.u8(0xb0)
	a.stack = nil
}

func (a *assembler) lcmp() {
	a.pop(vtLong)
	a.pop(vtLong)
	a.u8(0x94)
	a.push(vinfo{kind: vtInt})
}

func (a *assembler) ladd() {
	a.pop(vtLong)
	a.pop(vtLong)
	a.u8(0x61)
	a.push(vinfo{kind: vtLong})
}

func (a *assembler) i2l() {
	a.pop(vtInt)
	a.u8(0x85)
	a.push(vinfo{kind: vtLong})
}

func (a *assembler) l2i() {
	a.pop(vtLong)
	a.u8(0x88)
	a.push(vinfo{kind: vtInt})
}

func (a *assembler) iadd() {
	a.pop(vtInt)
	a.pop(vtInt)
	a.u8(0x60)
	a.push(vinfo{kind: vtInt})
}

func (a *assembler) newPrimArray(atype byte, desc string) {
	a.pop(vtInt)
	a.u8(0xbc)
	a.u8(atype)
	a.push(vinfo{kind: vtObject, class: desc})
}

func (a *assembler) anewarray(class string) {
	a.pop(vtInt)
	a.insnIndex(0xbd, a.pool.classIndex(class))
	a.push(vinfo{kind: vtObject, class: "[L" + class + ";"})
}

func (a *assembler) arraylength() {
	a.pop(vtObject)
	a.u8(0xbe)
	a.push(vinfo{kind: vtInt})
}

func (a *assembler) xaload(op byte, result vinfo) {
	a.pop(vtInt)
	a.pop(vtObject)
	a.u8(op)
	a.push(result)
}

func (a *assembler) xastore(op byte, value vinfo) {
	a.pop(value.kind)
	a.pop(vtInt)
	a.pop(vtObject)
	a.u8(op)
}

func (a *assembler) dup2() {
	v := a.pop(vtLong)
	a.push(v)
	a.push(v)
	a.u8(0x5c)
}

func (a *assembler) dupX1() {
	top := a.pop(vtObject)
	under := a.pop(vtObject)
	a.push(top)
	a.push(under)
	a.push(top)
	a.u8(0x5a)
}

func (a *assembler) dupX2() {
	top := a.pop(vtObject)
	under := a.pop(-1)
	if a.slotWidth(under) != 2 {
		panic("dup_x2 requires category-2 under value")
	}
	a.push(top)
	a.push(under)
	a.push(top)
	a.u8(0x5b)
}

func (a *assembler) swap() {
	top := a.pop(-1)
	under := a.pop(-1)
	a.push(top)
	a.push(under)
	a.u8(0x5f)
}

func (a *assembler) aconstNull() {
	a.u8(0x01)
	a.push(vinfo{kind: vtNull})
}

func (a *assembler) astoreNull(slot int) {
	a.pop(vtNull)
	a.localInstruction(0x3a, slot, 1)
	a.noteLocal(slot, vinfo{kind: vtNull})
}

func (a *assembler) instanceof(class string) {
	a.pop(vtObject)
	a.insnIndex(0xc1, a.pool.classIndex(class))
	a.push(vinfo{kind: vtInt})
}

func (a *assembler) catchRange(start, end, handler, catch string) {
	a.handlers = append(a.handlers, exRange{start: start, end: end, handler: handler, catch: catch})
}

func (a *assembler) athrow() {
	a.pop(vtObject)
	a.u8(0xbf)
	a.stack = nil
}

func (a *assembler) ldiv() {
	a.pop(vtLong)
	a.pop(vtLong)
	a.u8(0x6d)
	a.push(vinfo{kind: vtLong})
}

func (a *assembler) lrem() {
	a.pop(vtLong)
	a.pop(vtLong)
	a.u8(0x71)
	a.push(vinfo{kind: vtLong})
}

func (a *assembler) ifBranch(op byte, label string) {
	a.pop(vtInt)
	a.branch(op, label)
}

func (a *assembler) ifNull(label string) {
	top := a.pop(-1)
	if top.kind != vtObject && top.kind != vtNull {
		panic(fmt.Sprintf("ifnull on kind %d", top.kind))
	}
	a.branch(0xc6, label)
}

func (a *assembler) gotoLabel(label string) {
	if target, known := a.labels[label]; known && target <= len(a.code) && a.backedge != nil {
		a.backedge()
	}
	a.branch(0xa7, label)
}

func (a *assembler) newObject(class string) {
	a.insnIndex(0xbb, a.pool.classIndex(class))
	a.push(vinfo{kind: vtObject, class: class})
}

func (a *assembler) checkcast(class string) {
	top := a.pop(-1)
	if top.kind != vtObject && top.kind != vtNull {
		panic(fmt.Sprintf("checkcast on kind %d", top.kind))
	}
	a.insnIndex(0xc0, a.pool.classIndex(class))
	top.kind = vtObject
	top.class = class
	a.push(top)
}

func (a *assembler) invokeInterface(class, name, desc string) {
	args, ret := mustParseDesc(desc)
	slots := 1
	for i := len(args) - 1; i >= 0; i-- {
		a.pop(args[i].kind)
		slots += a.slotWidth(args[i])
	}
	a.pop(vtObject)
	idx := a.pool.interfaceMethodRef(class, name, desc)
	if idx > 0xffff {
		a.wideCode = append(a.wideCode, wideConst{at: len(a.code) + 1, index: idx})
	}
	var buf [2]byte
	binary.BigEndian.PutUint16(buf[:], uint16(idx))
	a.code = append(a.code, 0xb9, buf[0], buf[1], byte(slots), 0)
	if ret != nil {
		a.push(*ret)
	}
}

func (a *assembler) getstatic(class, name, desc string) {
	a.insnIndex(0xb2, a.pool.fieldRef(class, name, desc))
	a.push(singleFieldType(desc))
}

func (a *assembler) getfield(class, name, desc string) {
	a.pop(vtObject)
	a.insnIndex(0xb4, a.pool.fieldRef(class, name, desc))
	a.push(singleFieldType(desc))
}

func (a *assembler) putfield(class, name, desc string) {
	want := singleFieldType(desc)
	a.pop(want.kind)
	a.pop(vtObject)
	a.insnIndex(0xb5, a.pool.fieldRef(class, name, desc))
}

func (a *assembler) invoke(op byte, class, name, desc string, receiver bool) {
	args, ret := mustParseDesc(desc)
	for i := len(args) - 1; i >= 0; i-- {
		a.pop(args[i].kind)
	}
	if receiver {
		a.pop(vtObject)
	}
	a.insnIndex(op, a.pool.methodRef(class, name, desc))
	if ret != nil {
		a.push(*ret)
	}
}

func singleFieldType(desc string) vinfo {
	v, next, err := parseType(desc, 0)
	if err != nil || next != len(desc) {
		panic("field descriptor " + desc)
	}
	return v
}

func mustParseDesc(desc string) ([]vinfo, *vinfo) {
	args, ret, err := parseDesc(desc)
	if err != nil {
		panic(err)
	}
	return args, ret
}

func parseDesc(desc string) ([]vinfo, *vinfo, error) {
	if len(desc) == 0 || desc[0] != '(' {
		return nil, nil, fmt.Errorf("bad descriptor %q", desc)
	}
	i := 1
	var args []vinfo
	for i < len(desc) && desc[i] != ')' {
		v, next, err := parseType(desc, i)
		if err != nil {
			return nil, nil, err
		}
		args = append(args, v)
		i = next
	}
	if i >= len(desc) || desc[i] != ')' {
		return nil, nil, fmt.Errorf("bad descriptor %q", desc)
	}
	i++
	if i >= len(desc) {
		return nil, nil, fmt.Errorf("bad descriptor %q", desc)
	}
	if desc[i] == 'V' && i == len(desc)-1 {
		return args, nil, nil
	}
	v, next, err := parseType(desc, i)
	if err != nil {
		return nil, nil, err
	}
	if next != len(desc) {
		return nil, nil, fmt.Errorf("bad descriptor %q", desc)
	}
	return args, &v, nil
}

func parseType(desc string, i int) (vinfo, int, error) {
	switch desc[i] {
	case 'F':
		return vinfo{kind: vtFloat}, i + 1, nil
	case 'D':
		return vinfo{kind: vtDouble}, i + 1, nil
	case 'J':
		return vinfo{kind: vtLong}, i + 1, nil
	case 'I', 'Z', 'B', 'C', 'S':
		return vinfo{kind: vtInt}, i + 1, nil
	case 'L':
		end := i + 1
		for end < len(desc) && desc[end] != ';' {
			end++
		}
		if end >= len(desc) {
			return vinfo{}, 0, fmt.Errorf("bad object type in %q", desc)
		}
		return vinfo{kind: vtObject, class: desc[i+1 : end]}, end + 1, nil
	case '[':
		// Arrays are category-1 references. Skip one element type.
		v, next, err := parseType(desc, i+1)
		if err != nil {
			return vinfo{}, 0, err
		}
		class := desc[i:next]
		_ = v
		return vinfo{kind: vtObject, class: class}, next, nil
	default:
		return vinfo{}, 0, fmt.Errorf("unsupported type %q in %s", desc[i:i+1], desc)
	}
}

func (a *assembler) finish(access uint16, name, desc string) (methodInfo, error) {
	if a.err != nil {
		return methodInfo{}, a.err
	}
	if len(a.locals) > a.maxLocal {
		a.maxLocal = len(a.locals)
	}
	a.initializeUsedScratch()
	if len(a.code) > 65535 || a.maxLocal > 65535 || a.maxStack > 65535 {
		return methodInfo{}, &methodTooLargeError{name: name, code: len(a.code)}
	}
	if err := a.patchWideBranches(); err != nil {
		return methodInfo{}, err
	}
	for _, p := range a.patches {
		target, ok := a.labels[p.label]
		if !ok {
			return methodInfo{}, fmt.Errorf("undefined label %s", p.label)
		}
		rel := target - p.opPos
		if rel > 32767 || rel < -32768 {
			return methodInfo{}, fmt.Errorf("branch to %s is out of range", p.label)
		}
		binary.BigEndian.PutUint16(a.code[p.opPos+1:p.opPos+3], uint16(int16(rel)))
	}
	frames, err := a.stackMapAttribute()
	if err != nil {
		return methodInfo{}, err
	}
	if a.maxLocal < len(a.locals) {
		a.maxLocal = len(a.locals)
	}
	var body bytes.Buffer
	// wide holds attribute offsets; body starts after the six-byte header.
	var wide map[int]int
	note := func(at, index int) {
		if index > 0xffff {
			if wide == nil {
				wide = map[int]int{}
			}
			wide[6+at] = index
		}
	}
	writeU2(&body, uint16(a.maxStack))
	writeU2(&body, uint16(a.maxLocal))
	writeU4(&body, uint32(len(a.code)))
	for _, ref := range a.wideCode {
		note(body.Len()+ref.at, ref.index)
	}
	body.Write(a.code)
	writeU2(&body, uint16(len(a.handlers)))
	for _, handler := range a.handlers {
		start, ok := a.labels[handler.start]
		if !ok {
			return methodInfo{}, fmt.Errorf("undefined label %s", handler.start)
		}
		end, ok := a.labels[handler.end]
		if !ok {
			return methodInfo{}, fmt.Errorf("undefined label %s", handler.end)
		}
		at, ok := a.labels[handler.handler]
		if !ok {
			return methodInfo{}, fmt.Errorf("undefined label %s", handler.handler)
		}
		writeU2(&body, uint16(start))
		writeU2(&body, uint16(end))
		writeU2(&body, uint16(at))
		if handler.catch == "" {
			writeU2(&body, 0)
		} else {
			index := a.pool.classIndex(handler.catch)
			note(body.Len(), index)
			writeU2(&body, uint16(index))
		}
	}
	lines, sites := a.lineNumbers()
	attributes := 0
	if frames != nil {
		attributes++
	}
	if lines != nil {
		attributes++
	}
	writeU2(&body, uint16(attributes))
	if frames != nil {
		index := a.pool.utf8Index("StackMapTable")
		note(body.Len(), index)
		writeU2(&body, uint16(index))
		writeU4(&body, uint32(len(frames)))
		for _, ref := range a.wideFrames {
			note(body.Len()+ref.at, ref.index)
		}
		body.Write(frames)
	}
	if lines != nil {
		index := a.pool.utf8Index("LineNumberTable")
		note(body.Len(), index)
		writeU2(&body, uint16(index))
		writeU4(&body, uint32(len(lines)))
		body.Write(lines)
	}
	code := body.Bytes()
	var attr bytes.Buffer
	if index := a.pool.utf8Index("Code"); index > 0xffff {
		note(-6, index)
	}
	writeU2(&attr, uint16(a.pool.utf8Index("Code")))
	writeU4(&attr, uint32(len(code)))
	attr.Write(code)
	return methodInfo{access: access, name: name, desc: desc, attribute: attr.Bytes(), wide: wide, sites: sites}, nil
}

type fieldInfo struct {
	access uint16
	name   string
	desc   string
}

type methodInfo struct {
	access    uint16
	name      string
	desc      string
	attribute []byte
	// wide maps attribute offsets of truncated constant indices (pools past
	// 0xffff entries) to the full index.
	wide map[int]int
	// sites has the source site of each line entry when a site exceeds 0xffff.
	sites    []int
	abstract bool
}
