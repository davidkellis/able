package graal

import (
	"fmt"
	"strings"
)

// Anonymous mixed carriers keep numeric primitives in native fields. Declared
// union layouts retain their reference payload ABI.
func unionFactory(tag int) string { return fmt.Sprintf("of$%d", tag) }

func unionPrimitivePayload(layout *unionLayout, variant valType) (string, string) {
	if !strings.HasPrefix(layout.name, "inferred:") && !strings.HasPrefix(layout.name, "inline:") {
		return "", ""
	}
	var field string
	switch variant.kind {
	case kindLong:
		field = "primitiveLong"
	case kindFloat:
		field = "primitiveFloat"
	case kindDouble:
		field = "primitiveDouble"
	default:
		return "", ""
	}
	for _, candidate := range layout.variants {
		if candidate.kind != kindLong && candidate.kind != kindFloat && candidate.kind != kindDouble {
			return field, variant.descriptor()
		}
	}
	return "", ""
}

func (g *gen) wrapUnion(union valType, tag int, got valType) error {
	layout := unionValueLayout(union)
	if layout == nil || tag < 0 || tag >= len(layout.variants) {
		return g.fail(nil, "missing union variant layout")
	}
	want := layout.variants[tag]
	if !got.same(want) {
		if err := g.coerce(got, want, nil); err != nil {
			return err
		}
	}
	g.a.invoke(0xb8, union.class, unionFactory(tag), methodDesc([]valType{want}, union), false)
	return nil
}

// The caller has checked the tag or proved a single residual alternative.
func (g *gen) loadUnionPayload(union valType, tag int) valType {
	layout := unionValueLayout(union)
	variant := layout.variants[tag]
	if field, descriptor := unionPrimitivePayload(layout, variant); field != "" {
		g.a.getfield(union.class, field, descriptor)
		return variant
	}
	g.a.getfield(union.class, "value", "Ljava/lang/Object;")
	g.unbox(variant)
	return variant
}

func emitUnionClass(layout *unionLayout) ([]byte, error) {
	pool := newConstPool()
	image := &classImage{name: layout.className, super: "java/lang/Object", interfaces: []string{unionViewClass}, pool: pool,
		fields: []fieldInfo{{access: 0x0011, name: "tag", desc: "I"}, {access: 0x0011, name: "value", desc: "Ljava/lang/Object;"}}}
	a := newAssembler(pool)
	a.noteLocal(0, unionType(layout).vinfo())
	a.aload(0)
	a.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
	a.retV()
	init, err := a.finish(0x0001, "<init>", "()V")
	if err != nil {
		return nil, err
	}
	image.methods = append(image.methods, init)
	a = newAssembler(pool)
	a.noteLocal(0, unionType(layout).vinfo())
	a.noteLocal(1, vinfo{kind: vtInt})
	a.noteLocal(2, vinfo{kind: vtObject, class: "java/lang/Object"})
	a.aload(0)
	a.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
	a.aload(0)
	a.iload(1)
	a.putfield(layout.className, "tag", "I")
	a.aload(0)
	a.aload(2)
	a.putfield(layout.className, "value", "Ljava/lang/Object;")
	a.retV()
	init, err = a.finish(0x0002, "<init>", "(ILjava/lang/Object;)V")
	if err != nil {
		return nil, err
	}
	image.methods = append(image.methods, init)
	lanes := map[string]bool{}
	for _, variant := range layout.variants {
		field, descriptor := unionPrimitivePayload(layout, variant)
		if field == "" || lanes[field] {
			continue
		}
		lanes[field] = true
		image.fields = append(image.fields, fieldInfo{access: 0x0011, name: field, desc: descriptor})
		a = newAssembler(pool)
		a.noteLocal(0, unionType(layout).vinfo())
		a.noteLocal(1, vinfo{kind: vtInt})
		a.noteLocal(2, vinfo{kind: vtObject, class: "java/lang/Object"})
		a.noteLocal(3, variant.vinfo())
		a.aload(0)
		a.iload(1)
		a.aload(2)
		a.invoke(0xb7, layout.className, "<init>", "(ILjava/lang/Object;)V", true)
		a.aload(0)
		(&gen{a: a}).load(3, variant)
		a.putfield(layout.className, field, descriptor)
		a.retV()
		constructor, err := a.finish(0x0002, "<init>", "(ILjava/lang/Object;"+descriptor+")V")
		if err != nil {
			return nil, err
		}
		image.methods = append(image.methods, constructor)
	}
	for tag, variant := range layout.variants {
		a = newAssembler(pool)
		a.noteLocal(0, variant.vinfo())
		g := &gen{a: a}
		if field, _ := unionPrimitivePayload(layout, variant); field != "" {
			a.aconstNull()
			a.checkcast("java/lang/Object")
		} else {
			g.load(0, variant)
			g.box(variant)
		}
		a.astore(variant.slots(), "java/lang/Object")
		a.newObject(layout.className)
		a.dup()
		a.iconst(tag)
		a.aload(variant.slots())
		constructor := "(ILjava/lang/Object;)V"
		if field, descriptor := unionPrimitivePayload(layout, variant); field != "" {
			g.load(0, variant)
			constructor = "(ILjava/lang/Object;" + descriptor + ")V"
		}
		a.invoke(0xb7, layout.className, "<init>", constructor, true)
		a.areturn()
		factory, err := a.finish(0x0009, unionFactory(tag), methodDesc([]valType{variant}, unionType(layout)))
		if err != nil {
			return nil, err
		}
		image.methods = append(image.methods, factory)
	}
	held, err := emitUnionHeld(layout, pool)
	if err != nil {
		return nil, err
	}
	image.methods = append(image.methods, held)
	return image.bytes(), nil
}

// unionViewClass is the runtime's view of a union whose type it does not know.
const unionViewClass = "able/prog/UnionView"

func emitUnionHeld(layout *unionLayout, pool *constPool) (methodInfo, error) {
	a := newAssembler(pool)
	union := unionType(layout)
	a.noteLocal(0, union.vinfo())
	a.aload(0)
	if g := (&gen{a: a}); !g.boxedUnionPayload(union) {
		a.getfield(layout.className, "value", "Ljava/lang/Object;")
	}
	a.areturn()
	return a.finish(0x0001, "$held", "()Ljava/lang/Object;")
}

func (g *gen) truthyUnion(typ valType) {
	layout := unionValueLayout(typ)
	prefix := append([]vinfo(nil), g.a.stack[:len(g.a.stack)-1]...)
	labels := make([]string, len(layout.variants))
	for i := range labels {
		labels[i] = g.fresh("union_truth")
	}
	bad, done := g.fresh("union_truth_invalid"), g.fresh("union_truth_done")
	g.a.dup()
	g.a.getfield(typ.class, "tag", "I")
	g.a.tableSwitch(labels, bad)
	for tag, label := range labels {
		g.a.setStack(append(append([]vinfo(nil), prefix...), typ.vinfo()))
		g.a.label(label)
		g.truthy(g.loadUnionPayload(typ, tag))
		g.a.gotoLabel(done)
	}
	g.a.setStack(append(append([]vinfo(nil), prefix...), typ.vinfo()))
	g.a.label(bad)
	g.a.popCat1()
	emitStateThrow(g.a, "invalid union tag")
	g.a.setStack(append(prefix, boolType().vinfo()))
	g.a.label(done)
}

// boxedUnionPayload replaces a union that holds numbers in native fields by its
// held value as an object. It reports false, doing nothing, for other unions.
func (g *gen) boxedUnionPayload(typ valType) bool {
	layout := unionValueLayout(typ)
	native := false
	for _, variant := range layout.variants {
		field, _ := unionPrimitivePayload(layout, variant)
		native = native || field != ""
	}
	if !native {
		return false
	}
	prefix := append([]vinfo(nil), g.a.stack[:len(g.a.stack)-1]...)
	labels := make([]string, len(layout.variants))
	for i := range labels {
		labels[i] = g.fresh("union_box")
	}
	bad, done := g.fresh("union_box_invalid"), g.fresh("union_box_done")
	object := append(append([]vinfo(nil), prefix...), vinfo{kind: vtObject, class: "java/lang/Object"})
	g.a.dup()
	g.a.getfield(typ.class, "tag", "I")
	g.a.tableSwitch(labels, bad)
	for tag, label := range labels {
		g.a.setStack(append(append([]vinfo(nil), prefix...), typ.vinfo()))
		g.a.label(label)
		if variant := layout.variants[tag]; variant.kind == kindLong || variant.kind == kindFloat || variant.kind == kindDouble {
			g.box(g.loadUnionPayload(typ, tag))
		} else {
			g.a.getfield(typ.class, "value", "Ljava/lang/Object;")
		}
		g.a.setStack(append([]vinfo(nil), object...))
		g.a.gotoLabel(done)
	}
	g.a.setStack(append(append([]vinfo(nil), prefix...), typ.vinfo()))
	g.a.label(bad)
	g.a.popCat1()
	emitStateThrow(g.a, "invalid union tag")
	g.a.setStack(object)
	g.a.label(done)
	return true
}
