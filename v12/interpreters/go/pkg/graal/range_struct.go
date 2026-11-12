package graal

import "able/interpreter-go/pkg/ast"

// A native range is a value of the kernel's Range struct, so the struct's
// methods and implementations (the stdlib's `Iterable i32 for Range`, with
// every Iterable default: fold, sum, count, lazy, ...) apply to it. `for`
// loops keep the native representation; a method call converts the range
// to the struct first.

func kernelRangeLayout() *structLayout {
	if kernelHashScope == nil {
		return nil
	}
	return kernelHashScope.structs["Range"]
}

// rangeStructType is the struct a method call on a native range runs on.
// Only ranges of at most 32-bit elements fit the kernel struct's i32 fields.
func rangeStructType(obj valType) (valType, bool) {
	if obj.kind != kindRange || (obj.elem != nil && obj.elem.bits() > 32) {
		return valType{}, false
	}
	layout := kernelRangeLayout()
	if layout == nil {
		return valType{}, false
	}
	return valType{kind: kindStruct, class: layout.className}, true
}

// emitRangeStruct replaces the native range on the stack with an equal
// kernel Range struct.
func (g *gen) emitRangeStruct(obj valType, at ast.Node) (valType, error) {
	typ, ok := rangeStructType(obj)
	if !ok {
		return valType{}, g.fail(at, "this range has no struct form")
	}
	layout := kernelRangeLayout()
	g.a.astore(g.scratchObj, "java/lang/Object")
	g.a.newObject(layout.className)
	g.a.dup()
	g.a.invoke(0xb7, layout.className, "<init>", "()V", true)
	for _, field := range layout.fields {
		g.a.dup()
		g.a.aload(g.scratchObj)
		g.a.checkcast(rangeClass)
		switch field.name {
		case "start", "end":
			g.a.getfield(rangeClass, field.name, "J")
		case "inclusive":
			g.a.getfield(rangeClass, "inclusive", "Z")
		default:
			return valType{}, g.fail(at, "kernel Range field %s is not lowered", field.name)
		}
		g.putStructField(layout.className, field.name, field.typ)
	}
	return typ, nil
}
