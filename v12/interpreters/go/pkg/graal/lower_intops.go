package graal

import (
	"strings"

	"able/interpreter-go/pkg/ast"
)

func splitIntOp(name string) (string, string, bool) {
	var mode string
	switch {
	case strings.HasPrefix(name, "wrapping_"):
		mode = "wrapping"
		name = strings.TrimPrefix(name, "wrapping_")
	case strings.HasPrefix(name, "saturating_"):
		mode = "saturating"
		name = strings.TrimPrefix(name, "saturating_")
	case strings.HasPrefix(name, "checked_"):
		mode = "checked"
		name = strings.TrimPrefix(name, "checked_")
	default:
		return "", "", false
	}
	switch name {
	case "add", "sub", "mul":
		return mode, name, true
	default:
		return "", "", false
	}
}

func (g *gen) intMethodType(obj valType, name string, call *ast.FunctionCall) (valType, error) {
	if obj.character {
		if typ, found, err := g.methodTypeFor(obj, name, call.Arguments, call.TypeArguments); found || err != nil {
			return typ, err
		}
		return valType{}, g.fail(call, "method %s is not defined for char", name)
	}
	mode, _, ok := splitIntOp(name)
	if !ok {
		if typ, found, err := g.methodTypeFor(obj, name, call.Arguments, call.TypeArguments); found || err != nil {
			return typ, err
		}
		return valType{}, g.fail(call, "method %s is not lowered yet", name)
	}
	if call == nil || len(call.Arguments) != 1 {
		return valType{}, g.fail(call, "%s expects one argument", name)
	}
	if mode == "checked" {
		return outcomeType(kindOption, obj), nil
	}
	return obj, nil
}

func (g *gen) emitIntMethod(obj valType, name string, args []ast.Expression, typeArgs []ast.TypeExpression, at ast.Node) (valType, error) {
	if obj.character {
		return g.emitValueMethod(obj, name, args, typeArgs, at)
	}
	mode, op, ok := splitIntOp(name)
	if !ok {
		return g.emitValueMethod(obj, name, args, typeArgs, at)
	}
	if len(args) != 1 {
		return valType{}, g.fail(at, "%s expects one argument", name)
	}
	got, err := g.emitExpected(args[0], obj)
	if err != nil {
		return valType{}, err
	}
	if got.kind == kindFieldValue {
		if err := g.coerce(got, obj, args[0]); err != nil {
			return valType{}, err
		}
		got = obj
	}
	if !got.same(obj) {
		return valType{}, g.fail(args[0], "%s expects an i64", name)
	}
	if obj.kind == kindWide {
		return g.emitWideIntegerMethod(obj, mode, op)
	}
	if !obj.same(longType()) || mode != "wrapping" {
		return g.emitWidthIntegerMethod(obj, mode, op)
	}
	g.emitWrapping(op)
	return obj, nil
}

func (g *gen) emitWrapping(op string) {
	switch op {
	case "add":
		g.a.ladd()
	case "sub":
		g.a.lsub()
	default:
		g.a.lmul()
	}
}

func (g *gen) emitExactMul(left, right, result int, over string) {
	g.a.lstore(right)
	g.a.lstore(left)
	prefix := append([]vinfo(nil), g.a.stack...)
	start := g.fresh("mul0")
	handler := g.fresh("mulh")
	ok := g.fresh("mulok")
	g.a.lload(left)
	g.a.lload(right)
	g.a.label(start)
	g.a.invoke(0xb8, "java/lang/Math", "multiplyExact", "(JJ)J", false)
	g.a.gotoLabel(ok)
	g.a.setStack([]vinfo{{kind: vtObject, class: "java/lang/ArithmeticException"}})
	g.a.label(handler)
	g.a.catchRange(start, handler, handler, "java/lang/ArithmeticException")
	g.a.popCat1()
	g.a.gotoLabel(over)
	g.a.setStack(append(prefix, vinfo{kind: vtLong}))
	g.a.label(ok)
	g.a.lstore(result)
}

func (a *assembler) lmul() {
	a.pop(vtLong)
	a.pop(vtLong)
	a.u8(0x69)
	a.push(vinfo{kind: vtLong})
}
