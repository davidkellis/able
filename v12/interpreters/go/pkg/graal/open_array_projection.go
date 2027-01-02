package graal

import (
	"sort"
	"strconv"

	"able/interpreter-go/pkg/ast"
)

// An erased polymorphic recursion (polymorphic_recursion.go) builds its
// arrays over open values (`Array T` with T open is Array FieldValue), but a
// value built outside it at a concrete instantiation, such as the
// `Nested (Array (Array i32))` a program prebuilds three levels down, holds
// a concrete array (Array_Array_i32) inside the open value. Arrays are shared
// mutable references, so projecting it to `Array FieldValue` (a callback
// `fn(xs: Array T)` written in the erased function) yields a view over the
// concrete array's storage, not a copy: Array_FieldValue keeps the concrete
// array in its `view` field, and each of its methods then forwards to
// OpenArrays, which boxes elements read and unboxes and checks elements
// written (open_array_view.go).

const (
	openArraysClass = "able/prog/OpenArrays"
	arrayViewClass  = "able/prog/ArrayView" // what Array_FieldValue knows of it
)

// openArraysNeeded records that a projector calls OpenArrays, so the package
// emits the class and the view-forwarding Array_FieldValue methods once every
// array type is known.
var openArraysNeeded bool

// openArraysShared is set for a program that can load code. Array_FieldValue
// then always forwards, so that it is the same class in every unit.
var openArraysShared bool

func openArrayTarget(target valType) bool {
	return target.kind == kindArray && target.elem != nil && target.elem.kind == kindFieldValue
}

// openArrayClass reports Array_FieldValue, whose `data` and `size` belong
// to a view's concrete array when it has one: code outside the class reaches
// them through its methods or a snapshot (openArraySnapshot).
func openArrayClass(class string) bool {
	return class == arrayClassName(fieldValueType())
}

// emitOpenArraySnapshot replaces the Array_FieldValue on the stack with one
// whose own fields hold its elements: itself, or a copy of a view's array.
// Code that reads `data` and `size` once, such as formatting, uses it.
func (g *gen) emitOpenArraySnapshot(class string) {
	if openArrayClass(class) {
		g.a.invoke(0xb6, class, "$snapshot", "()L"+class+";", true)
	}
}

// emitOpenArrayAttempt tries a view for a projector whose open value (local
// 0) did not carry target itself; local 2 is scratch. On success the view
// goes on as target; otherwise control reaches the next attempt with the
// entry locals.
func (g *gen) emitOpenArrayAttempt(target, want valType, at ast.Node, finish func(), entry []vinfo) error {
	openArraysNeeded = true
	a := g.a
	next := g.fresh("open_array_next")
	a.aload(0)
	a.invoke(0xb8, openArraysClass, "open", "("+fieldValueType().descriptor()+")Ljava/lang/Object;", false)
	a.astore(2, "java/lang/Object")
	a.aload(2)
	a.ifNull(next)
	a.aload(2)
	a.checkcast(target.class)
	if err := g.coerce(target, want, at); err != nil {
		return err
	}
	finish()
	a.setStack(nil)
	a.locals = append([]vinfo(nil), entry...)
	a.label(next)
	return nil
}

// appendOpenArraysClass adds OpenArrays when a projector calls it.
func (g *gen) appendOpenArraysClass(arrays map[string]valType) error {
	if !openArraysNeeded {
		return nil
	}
	body, err := g.emitOpenArraysClass(arrays)
	if err != nil {
		return err
	}
	lambdaClasses = append(lambdaClasses, namedBytes{name: openArraysClass, body: body})
	return nil
}

// openArrayContext is a generator for one static OpenArrays method.
func (g *gen) openArrayContext(a *assembler, arrays map[string]valType, slots int) *gen {
	return &gen{a: a, file: g.file, structs: g.structs, ifaces: g.ifaces, subst: g.subst,
		fn: g.fn, fns: g.fns, generics: g.generics, specs: g.specs, arrays: arrays,
		scratchRef: slots, scratchObj: slots + 1, nextSlot: slots + 2, totalSlots: slots + 2}
}

// concreteArrayClasses lists the program's array classes a view may hold.
func concreteArrayClasses(arrays map[string]valType) []string {
	names := make([]string, 0, len(arrays))
	for className, elem := range arrays {
		if !openArrayClass(className) && elem.kind != kindFieldValue {
			names = append(names, className)
		}
	}
	sort.Strings(names)
	return names
}

// emitOpenArraysClass writes OpenArrays: open and unview for projectors,
// snapshot, and one forwarder per Array method.
func (g *gen) emitOpenArraysClass(arrays map[string]valType) ([]byte, error) {
	open := fieldValueType()
	openClass := arrayClassName(open)
	g.trackArray(arrayType(open))
	concrete := concreteArrayClasses(arrays)
	pool := newConstPool()
	var methods []methodInfo
	for _, emit := range []func(*constPool, []string, string) (methodInfo, error){
		emitOpenArraysOpen, emitOpenArraysSnapshot, emitOpenArraysPushAll,
	} {
		method, err := emit(pool, concrete, openClass)
		if err != nil {
			return nil, err
		}
		methods = append(methods, method)
	}
	for _, method := range openArrayMethods {
		if method.name == "push_all" {
			continue
		}
		forward, err := g.emitOpenArraysForward(pool, arrays, concrete, openClass, method)
		if err != nil {
			return nil, err
		}
		methods = append(methods, forward)
	}
	instances, err := emitOpenArraysInstance(pool, openClass)
	if err != nil {
		return nil, err
	}
	methods = append(methods, instances...)
	return (&classImage{name: openArraysClass, super: arrayViewClass, access: 0x0031,
		pool: pool, methods: methods}).bytes(), nil
}

// emitOpenArraysOpen writes open(FieldValue): a view over the open value's
// payload when it is an array of another element type, else null.
func emitOpenArraysOpen(pool *constPool, concrete []string, openClass string) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, fieldValueType().vinfo())
	a.aload(0)
	a.getfield(fieldValueClass, "value", "Ljava/lang/Object;")
	a.astore(1, "java/lang/Object")
	for i, className := range concrete {
		next := "open_next_" + strconv.Itoa(i)
		a.aload(1)
		a.instanceof(className)
		a.ifBranch(0x99, next)
		emitOpenArrayView(a, openClass, func() { a.aload(1) })
		a.areturn()
		a.label(next)
	}
	a.aconstNull()
	a.checkcast("java/lang/Object")
	a.areturn()
	return a.finish(0x0009, "open", "("+fieldValueType().descriptor()+")Ljava/lang/Object;")
}

// emitOpenArrayView leaves a new view over the array loadBacking pushes.
func emitOpenArrayView(a *assembler, openClass string, loadBacking func()) {
	a.newObject(openClass)
	a.dup()
	a.iconst(0)
	a.invoke(0xb7, openClass, "<init>", "(I)V", true)
	a.dup()
	a.newObject(openArraysClass)
	a.dup()
	loadBacking()
	a.invoke(0xb7, openArraysClass, "<init>", "(Ljava/lang/Object;)V", true)
	a.putfield(openClass, "view", "L"+arrayViewClass+";")
}

// emitOpenArraysInstance writes what makes OpenArrays an ArrayView: its
// constructor, and for each forwarder a method on the array it holds.
func emitOpenArraysInstance(pool *constPool, openClass string) ([]methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: openArraysClass})
	a.noteLocal(1, vinfo{kind: vtObject, class: "java/lang/Object"})
	a.aload(0)
	a.aload(1)
	a.invoke(0xb7, arrayViewClass, "<init>", "(Ljava/lang/Object;)V", true)
	a.retV()
	init, err := a.finish(0x0001, "<init>", "(Ljava/lang/Object;)V")
	if err != nil {
		return nil, err
	}
	methods := []methodInfo{init}
	for _, method := range append(openArrayMethods[:len(openArrayMethods):len(openArrayMethods)], openArraySnapshot) {
		a := newAssembler(pool)
		a.noteLocal(0, vinfo{kind: vtObject, class: openArraysClass})
		method.noteParams(a, 1, fieldValueType(), "java/lang/Object")
		a.aload(0)
		a.getfield(arrayViewClass, "array", "Ljava/lang/Object;")
		slot := 1
		for _, param := range method.params {
			param.load(a, slot)
			if param == openSelf {
				a.checkcast(openClass)
			}
			slot += param.slots()
		}
		a.invoke(0xb8, openArraysClass, method.name, method.forwardDescriptor(openClass), false)
		method.ret.emitReturn(a)
		instance, err := a.finish(0x0001, method.name, method.viewDescriptor())
		if err != nil {
			return nil, err
		}
		methods = append(methods, instance)
	}
	return methods, nil
}

// emitOpenArraysSnapshot writes $snapshot(view): a new Array_FieldValue of
// the view's elements, boxed.
func emitOpenArraysSnapshot(pool *constPool, _ []string, openClass string) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: "java/lang/Object"})
	a.aload(0)
	a.invoke(0xb8, openArraysClass, "size", "(Ljava/lang/Object;)J", false)
	a.l2i()
	a.istore(1)
	a.newObject(openClass)
	a.dup()
	a.iload(1)
	a.invoke(0xb7, openClass, "<init>", "(I)V", true)
	a.astore(2, openClass)
	a.iconst(0)
	a.istore(3)
	a.label("loop")
	a.iload(3)
	a.iload(1)
	a.ifIcmp(0xa2, "done")
	a.aload(2)
	a.iload(3)
	a.i2l()
	a.aload(0)
	a.iload(3)
	a.i2l()
	a.invoke(0xb8, openArraysClass, "get", "(Ljava/lang/Object;J)"+fieldValueType().descriptor(), false)
	a.invoke(0xb6, openClass, "set", "(J"+fieldValueType().descriptor()+")V", true)
	a.iinc(3, 1)
	a.gotoLabel("loop")
	a.label("done")
	a.aload(2)
	a.areturn()
	return a.finish(0x0009, openArraySnapshot.name, openArraySnapshot.forwardDescriptor(openClass))
}

// emitOpenArraysPushAll writes push_all(view, other): each element of other
// pushed through the view, counted before the first push.
func emitOpenArraysPushAll(pool *constPool, _ []string, openClass string) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: "java/lang/Object"})
	a.noteLocal(1, vinfo{kind: vtObject, class: openClass})
	a.aload(1)
	a.invoke(0xb6, openClass, "size", "()J", true)
	a.l2i()
	a.istore(2)
	a.iconst(0)
	a.istore(3)
	a.label("loop")
	a.iload(3)
	a.iload(2)
	a.ifIcmp(0xa2, "done")
	a.aload(0)
	a.aload(1)
	a.iload(3)
	a.i2l()
	a.invoke(0xb6, openClass, "get", "(J)"+fieldValueType().descriptor(), true)
	a.invoke(0xb8, openArraysClass, "push", "(Ljava/lang/Object;"+fieldValueType().descriptor()+")V", false)
	a.iinc(3, 1)
	a.gotoLabel("loop")
	a.label("done")
	a.retV()
	return a.finish(0x0009, "push_all", "(Ljava/lang/Object;L"+openClass+";)V")
}

// emitArrayCount replaces the array on the stack with its element count as
// an int, through size() for Array_FieldValue.
func (g *gen) emitArrayCount(class string) {
	if openArrayClass(class) {
		g.a.invoke(0xb6, class, "size", "()J", true)
		g.a.l2i()
		return
	}
	g.a.getfield(class, "size", "I")
}
