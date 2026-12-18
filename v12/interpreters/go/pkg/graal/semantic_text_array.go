package graal

// Keep the initial buffer and length, then read each slot at formatting time.
// This preserves mutations observed by later Display calls without extending a
// traversal when Display grows or replaces the source buffer.
func (g *gen) emitSemanticArrayText(typ valType, value int) error {
	a := g.a
	layout := layoutArray(typ.class, *typ.elem)
	buffer, count, index, builder := g.allocSlot(nilType()), g.allocSlot(boolType()), g.allocSlot(boolType()), g.allocSlot(nilType())
	g.load(value, typ)
	g.emitOpenArraySnapshot(typ.class)
	a.getfield(typ.class, "data", layout.dataDesc)
	a.astore(buffer.slot, layout.dataDesc)
	g.load(value, typ)
	g.emitArrayCount(typ.class)
	a.istore(count.slot)
	a.iconst(0)
	a.istore(index.slot)
	emitTextBuilder(a, "[")
	a.astore(builder.slot, "java/lang/StringBuilder")
	head, element, end := g.fresh("semantic_array_text"), g.fresh("semantic_array_element"), g.fresh("semantic_array_end")
	a.label(head)
	a.iload(index.slot)
	a.iload(count.slot)
	a.ifIcmp(0xa2, end)
	a.iload(index.slot)
	a.ifBranch(0x99, element)
	a.aload(builder.slot)
	a.ldcString(", ")
	emitTextAppend(a)
	a.label(element)
	a.aload(builder.slot)
	a.aload(buffer.slot)
	a.iload(index.slot)
	layout.loadElem(a)
	if err := g.emitSemanticValue(*typ.elem); err != nil {
		return err
	}
	a.invoke(0xb6, fieldValueClass, "text", "()Ljava/lang/String;", true)
	emitTextAppend(a)
	a.iload(index.slot)
	a.iconst(1)
	a.iadd()
	a.istore(index.slot)
	a.invoke(0xb8, futuresClass, "poll", "()V", false)
	a.gotoLabel(head)
	a.label(end)
	a.aload(builder.slot)
	a.ldcString("]")
	emitTextAppend(a)
	a.aload(builder.slot)
	a.invoke(0xb6, "java/lang/StringBuilder", "toString", "()Ljava/lang/String;", true)
	return nil
}
