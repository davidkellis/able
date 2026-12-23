package graal

import "able/interpreter-go/pkg/ast"

// A native range is a value of one of the kernel's range structs, so the
// struct's methods and implementations (`Iterable i32 for Range`, with
// every Iterable default: fold, sum, count, lazy, ...) apply to it. `for`
// loops keep the native representation; a method call converts the range
// to the struct first.

// Range holds i32 bounds; IntegerRange T holds those of the other types.
func kernelRangeLayout(obj valType) *structLayout {
	if kernelHashScope == nil {
		return nil
	}
	if obj.elem == nil || obj.elem.integerName() == "i32" {
		return kernelHashScope.structs["Range"]
	}
	template := kernelHashScope.types.structTemplates["IntegerRange"]
	if template == nil {
		return nil
	}
	layout, err := instantiateStruct(template, []valType{*obj.elem}, kernelHashScope.structs, kernelHashScope.ifaces)
	if err != nil {
		return nil
	}
	return layout
}

// rangeStructType is the struct a method call on a native range runs on.
func rangeStructType(obj valType) (valType, bool) {
	if obj.kind != kindRange {
		return valType{}, false
	}
	layout := kernelRangeLayout(obj)
	if layout == nil {
		return valType{}, false
	}
	return valType{kind: kindStruct, class: layout.className, arguments: layoutSelfType(layout).arguments}, true
}

// emitRangeStruct replaces the native range on the stack with an equal
// kernel Range struct.
func (g *gen) emitRangeStruct(obj valType, at ast.Node) (valType, error) {
	typ, ok := rangeStructType(obj)
	if !ok {
		return valType{}, g.fail(at, "this range has no struct form")
	}
	layout := kernelRangeLayout(obj)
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

// rangeValueType is a range expression's type. The native representation holds
// two longs, so a 128-bit range is a kernel struct from the start.
func (g *gen) rangeValueType(expr *ast.RangeExpression) (valType, error) {
	native := rangeType(g.rangeParts[expr].elem)
	if native.elem.kind != kindWide {
		return native, nil
	}
	typ, ok := rangeStructType(native)
	if !ok {
		return valType{}, g.fail(expr, "this range has no struct form")
	}
	return typ, nil
}

func (g *gen) emitWideRange(expr *ast.RangeExpression, parts rangeParts) (valType, error) {
	typ, err := g.rangeValueType(expr)
	if err != nil {
		return valType{}, err
	}
	for _, bound := range []struct {
		value ast.Expression
		slot  int
	}{{expr.Start, parts.start.slot}, {expr.End, parts.end.slot}} {
		got, err := g.emitExpected(bound.value, parts.elem)
		if err != nil {
			return valType{}, err
		}
		if err := g.coerce(got, parts.elem, bound.value); err != nil {
			return valType{}, err
		}
		g.store(bound.slot, parts.elem)
	}
	g.a.newObject(typ.class)
	g.a.dup()
	g.a.invoke(0xb7, typ.class, "<init>", "()V", true)
	for _, field := range g.layoutByClass(typ.class).fields {
		g.a.dup()
		switch field.name {
		case "start":
			g.load(parts.start.slot, parts.elem)
		case "end":
			g.load(parts.end.slot, parts.elem)
		case "inclusive":
			if expr.Inclusive {
				g.a.iconst(1)
			} else {
				g.a.iconst(0)
			}
		}
		g.putStructField(typ.class, field.name, field.typ)
	}
	return typ, nil
}
