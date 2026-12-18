package graal

import (
	"sort"

	"able/interpreter-go/pkg/ast"
)

// An erased polymorphic recursion (polymorphic_recursion.go) builds its
// arrays over open values (`Array T` with T open is Array FieldValue), but a
// value built outside it at a concrete instantiation, such as the
// `Nested (Array (Array i32))` a program prebuilds three levels down, holds
// a concrete array (Array_Array_i32) inside the open value. Projecting it to
// `Array FieldValue` (a callback `fn(xs: Array T)` written in the erased
// function) copies it into an array of open elements. The copy is a
// snapshot: writes through it do not reach the original array.

const openArraysClass = "able/prog/OpenArrays"

// openArraysNeeded records that a projector calls OpenArrays.open, so the
// package emits the class once every array type is known.
var openArraysNeeded bool

func openArrayTarget(target valType) bool {
	return target.kind == kindArray && target.elem != nil && target.elem.kind == kindFieldValue
}

// emitOpenArrayAttempt tries the copy for a projector whose open value (local
// 0) did not carry target itself; local 2 is scratch. On success the
// converted array goes on as target; otherwise control reaches the next
// attempt with the entry locals.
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

// emitOpenArraysClass writes OpenArrays.open(FieldValue): the open value's
// payload copied into an Array FieldValue when it is an array of any other
// element type the program uses, else null.
func (g *gen) emitOpenArraysClass(arrays map[string]valType) ([]byte, error) {
	pool := newConstPool()
	a := newAssembler(pool)
	a.noteLocal(0, fieldValueType().vinfo())
	context := &gen{a: a, file: g.file, structs: g.structs, ifaces: g.ifaces, subst: g.subst,
		fn: g.fn, fns: g.fns, generics: g.generics, specs: g.specs, arrays: arrays, scratchRef: 1, scratchObj: 2, nextSlot: 4, totalSlots: 4}
	open := fieldValueType()
	openClass := arrayClassName(open)
	g.trackArray(arrayType(open))
	names := make([]string, 0, len(arrays))
	for className := range arrays {
		names = append(names, className)
	}
	sort.Strings(names)
	entry := append([]vinfo(nil), a.locals...)
	for _, className := range names {
		elem := arrays[className]
		if className == openClass || elem.kind == kindFieldValue {
			continue
		}
		packer, err := context.ensureSemanticPacker(elem)
		if err != nil {
			return nil, err
		}
		next, loop, done := context.fresh("open_array_other"), context.fresh("open_array_loop"), context.fresh("open_array_done")
		a.aload(0)
		a.getfield(fieldValueClass, "value", "Ljava/lang/Object;")
		a.instanceof(className)
		a.ifBranch(0x99, next)
		a.aload(0)
		a.getfield(fieldValueClass, "value", "Ljava/lang/Object;")
		a.checkcast(className)
		a.astore(1, className)
		a.newObject(openClass)
		a.dup()
		a.aload(1)
		a.getfield(className, "size", "I")
		a.invoke(0xb7, openClass, "<init>", "(I)V", true)
		a.astore(2, openClass)
		a.iconst(0)
		a.istore(3)
		a.label(loop)
		a.iload(3)
		a.aload(1)
		a.getfield(className, "size", "I")
		a.ifIcmp(0xa2, done)
		a.aload(2)
		a.iload(3)
		a.i2l()
		a.aload(1)
		a.iload(3)
		a.i2l()
		a.invoke(0xb6, className, "get", "(J)"+elem.descriptor(), true)
		a.invoke(0xb8, packer, "pack", methodDesc([]valType{elem}, open), false)
		a.invoke(0xb6, openClass, "set", "(J"+open.descriptor()+")V", true)
		a.iinc(3, 1)
		a.gotoLabel(loop)
		a.label(done)
		a.aload(2)
		a.areturn()
		a.setStack(nil)
		a.locals = append([]vinfo(nil), entry...)
		a.label(next)
	}
	a.aconstNull()
	a.checkcast("java/lang/Object")
	a.areturn()
	method, err := a.finish(0x0009, "open", "("+open.descriptor()+")Ljava/lang/Object;")
	if err != nil {
		return nil, err
	}
	return (&classImage{name: openArraysClass, super: "java/lang/Object", access: 0x0031,
		pool: pool, methods: []methodInfo{method}}).bytes(), nil
}
