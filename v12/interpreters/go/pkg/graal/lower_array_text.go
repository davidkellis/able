package graal

import "able/interpreter-go/pkg/ast"

// Capture the buffer and length once, as iteration does. Reading each slot at
// formatting time retains ordinary aliasing and left-to-right Display effects.
func (g *gen) stringifyArray(at ast.Node, typ valType) error {
	if typ.elem == nil {
		return g.fail(at, "array formatting requires an element type")
	}
	locals := append([]vinfo(nil), g.a.locals...)
	defer func() { g.a.locals = locals }()
	buffer := g.fieldTransportSlot(nilType(), true)
	length := g.fieldTransportSlot(longType(), true)
	index := g.fieldTransportSlot(longType(), true)
	builder := g.fieldTransportSlot(nilType(), true)
	layout := layoutArray(typ.class, *typ.elem)
	g.emitOpenArraySnapshot(typ.class)
	g.a.dup()
	g.a.getfield(typ.class, "size", "I")
	g.a.i2l()
	g.a.lstore(length.slot)
	g.a.getfield(typ.class, "data", layout.dataDesc)
	g.a.astore(buffer.slot, layout.dataDesc)
	g.a.lconst(0)
	g.a.lstore(index.slot)
	g.a.newObject("java/lang/StringBuilder")
	g.a.dup()
	g.a.ldcString("[")
	g.a.invoke(0xb7, "java/lang/StringBuilder", "<init>", "(Ljava/lang/String;)V", true)
	g.a.astore(builder.slot, "java/lang/StringBuilder")
	head, element, end := g.fresh("array_text_head"), g.fresh("array_text_element"), g.fresh("array_text_end")
	g.a.label(head)
	g.a.lload(index.slot)
	g.a.lload(length.slot)
	g.a.lcmp()
	g.a.ifBranch(0x9c, end)
	g.a.lload(index.slot)
	g.a.lconst(0)
	g.a.lcmp()
	g.a.ifBranch(0x99, element)
	g.a.aload(builder.slot)
	g.a.ldcString(", ")
	g.a.invoke(0xb6, "java/lang/StringBuilder", "append", "(Ljava/lang/String;)Ljava/lang/StringBuilder;", true)
	g.a.popCat1()
	g.a.label(element)
	g.a.aload(builder.slot)
	g.a.aload(buffer.slot)
	g.a.lload(index.slot)
	g.a.l2i()
	layout.loadElem(g.a)
	if err := g.stringify(at, *typ.elem); err != nil {
		return err
	}
	g.a.invoke(0xb6, "java/lang/StringBuilder", "append", "(Ljava/lang/String;)Ljava/lang/StringBuilder;", true)
	g.a.popCat1()
	g.a.lload(index.slot)
	g.a.lconst(1)
	g.a.ladd()
	g.a.lstore(index.slot)
	g.a.invoke(0xb8, futuresClass, "poll", "()V", false)
	g.a.gotoLabel(head)
	g.a.label(end)
	g.a.aload(builder.slot)
	g.a.ldcString("]")
	g.a.invoke(0xb6, "java/lang/StringBuilder", "append", "(Ljava/lang/String;)Ljava/lang/StringBuilder;", true)
	g.a.invoke(0xb6, "java/lang/StringBuilder", "toString", "()Ljava/lang/String;", true)
	return nil
}
