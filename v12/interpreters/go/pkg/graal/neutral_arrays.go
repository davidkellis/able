package graal

// Neutral operations on arrays (see neutral_results.go). Calls of an array
// class's own methods (read_slot, push, len, ...) are neutral as they are: for
// .NET, pkg/clr takes them as operations and not as calls.

const neutralArrayClass = neutralPackage + "Array"

// itemOrJump pushes the element at the index in slot index of the array in
// slot ref, or jumps to missing with nothing pushed.
func (g *gen) itemOrJump(array valType, ref, index int, missing string) {
	if !netTarget || openArrayClass(array.class) {
		g.loadNativeElement(array, ref, index, missing)
		return
	}
	g.a.aload(ref)
	g.a.checkcast(array.class)
	g.a.lload(index)
	g.a.invoke(0xb8, neutralArrayClass, "outside", "(L"+array.class+";J)Z", false)
	g.a.rarely(0x9a, missing)
	g.a.aload(ref)
	g.a.checkcast(array.class)
	g.a.lload(index)
	g.a.invoke(0xb8, neutralArrayClass, "item", "(L"+array.class+";J)"+array.elem.descriptor(), false)
}
