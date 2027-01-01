package graal

import "able/interpreter-go/pkg/ast"

// A range is a value of one of the kernel's range structs, whose methods and
// implementations (`Iterable`, with every default: fold, sum, lazy, ...) apply
// to it. Range holds i32 bounds; IntegerRange T those of the other integer types
// and of char.
func kernelRangeLayout(elem valType) *structLayout {
	if kernelHashScope == nil {
		return nil
	}
	if elem.integerName() == "i32" {
		return kernelHashScope.structs["Range"]
	}
	template := kernelHashScope.types.structTemplates["IntegerRange"]
	if template == nil {
		return nil
	}
	layout, err := instantiateStruct(template, []valType{elem}, kernelHashScope.structs, kernelHashScope.ifaces)
	if err != nil {
		return nil
	}
	return layout
}

// rangeOf is the type of a range of elem, an integer type or char.
func rangeOf(elem valType) (valType, bool) {
	layout := kernelRangeLayout(elem)
	if layout == nil {
		return valType{}, false
	}
	return layoutSelfType(layout), true
}

// rangeElement is the element type of a range whose elements fit a long; ok is
// false for 128-bit ranges, which loops iterate by the protocol, and for other
// types.
func rangeElement(typ valType) (elem valType, ok bool) {
	layout := allStructs[typ.class]
	if typ.kind != kindStruct || layout == nil || len(layout.subst) > 1 {
		return valType{}, false
	}
	elem = integerType(32, false)
	for _, argument := range layout.subst {
		if elem = argument; elem.kind != kindLong || elem.integerName() == "i32" {
			return valType{}, false
		}
	}
	ranged, ok := rangeOf(elem)
	return elem, ok && ranged.class == typ.class
}

// rangeArgument is T of a range value, for every integer type.
func rangeArgument(typ valType) (valType, bool) {
	layout := allStructs[typ.class]
	if typ.kind != kindStruct || layout == nil || kernelHashScope == nil {
		return valType{}, false
	}
	if layout == kernelHashScope.structs["Range"] {
		return integerType(32, false), true
	}
	if template := layout.template; template == nil || template != kernelHashScope.types.structTemplates["IntegerRange"] {
		return valType{}, false
	}
	elem, ok := layout.subst["T"]
	return elem, ok
}

func (g *gen) rangeValueType(expr *ast.RangeExpression) (valType, error) {
	typ, ok := rangeOf(g.rangeParts[expr].elem)
	if !ok {
		return valType{}, g.fail(expr, "a range needs the kernel library")
	}
	return typ, nil
}

func (g *gen) emitWideRangeBounds(expr *ast.RangeExpression, parts rangeParts) error {
	for _, bound := range []struct {
		value ast.Expression
		slot  int
	}{{expr.Start, parts.start.slot}, {expr.End, parts.end.slot}} {
		got, err := g.emitExpected(bound.value, parts.elem)
		if err != nil {
			return err
		}
		if err := g.coerce(got, parts.elem, bound.value); err != nil {
			return err
		}
		g.store(bound.slot, parts.elem)
	}
	return nil
}
