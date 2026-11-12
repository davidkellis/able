package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) scanInterpolation(expr *ast.StringInterpolation) error {
	if expr == nil {
		return g.fail(nil, "string interpolation is missing")
	}
	for _, part := range expr.Parts {
		if err := g.scanExpr(part); err != nil {
			return err
		}
	}
	return nil
}

func (g *gen) emitInterpolation(expr *ast.StringInterpolation) (valType, error) {
	if expr == nil || len(expr.Parts) == 0 {
		g.a.ldcString("")
		return stringType(), nil
	}
	started := false
	for _, part := range expr.Parts {
		if part == nil {
			return valType{}, g.fail(expr, "string interpolation is missing a part")
		}
		if lit, ok := part.(*ast.StringLiteral); ok {
			g.a.ldcString(lit.Value)
		} else {
			if err := g.emitInterpolationPart(part); err != nil {
				return valType{}, err
			}
		}
		if started {
			g.a.invoke(0xb6, "java/lang/String", "concat", "(Ljava/lang/String;)Ljava/lang/String;", true)
		}
		started = true
	}
	return stringType(), nil
}

func (g *gen) stringify(at ast.Node, typ valType) error {
	if typ.kind == kindStruct && typ.class == iterEndEmitClass {
		g.discard(typ)
		g.a.ldcString("[iterator_end]")
		return nil
	}
	switch typ.kind {
	case kindArray:
		return g.stringifyComposite(at, typ)
	case kindFunc, kindPolyFunc, kindFuture:
		g.discard(typ)
		text := "<function>"
		if typ.kind == kindFuture {
			text = "[future]"
		}
		g.a.ldcString(text)
		return nil
	case kindHostHandle:
		g.a.invoke(0xb6, typ.class, "toString", "()Ljava/lang/String;", true)
		return nil
	case kindFieldValue:
		g.a.invoke(0xb6, fieldValueClass, "text", "()Ljava/lang/String;", true)
		return nil
	case kindWide:
		g.a.iconst(boolInt(typ.unsigned))
		g.a.invoke(0xb8, wideClass, "format", "("+typ.descriptor()+"Z)Ljava/lang/String;", false)
		return nil
	case kindUnion:
		return g.stringifyUnion(typ)
	case kindOption, kindResult:
		return g.stringifyOutcome(typ)
	case kindUnit, kindNil:
		g.discard(typ)
		text := "nil"
		if typ.kind == kindUnit {
			text = "void"
		}
		g.a.ldcString(text)
		return nil
	case kindString:
		return nil
	case kindFloat, kindDouble:
		g.a.invoke(0xb8, "able/prog/Numerics", "format", "("+typ.descriptor()+")Ljava/lang/String;", false)
		return nil
	case kindLong:
		if typ.character {
			g.a.l2i()
			g.a.invoke(0xb8, "java/lang/Character", "toString", "(I)Ljava/lang/String;", false)
			return nil
		}
		name := "toString"
		if typ.unsigned {
			name = "toUnsignedString"
		}
		g.a.invoke(0xb8, "java/lang/Long", name, "(J)Ljava/lang/String;", false)
		return nil
	case kindBool:
		g.a.invoke(0xb8, "java/lang/Boolean", "toString", "(Z)Ljava/lang/String;", false)
		return nil
	case kindStruct, kindInterface:
		ret, ok, err := g.emitMemberCallable(typ, "to_string", nil, nil, at)
		if err != nil {
			return err
		}
		if !ok && g.implementsError(typ) {
			g.a.invokeInterface(errorClass, "message", "()Ljava/lang/String;")
			return nil
		}
		if !ok && typ.kind == kindStruct {
			return g.stringifyComposite(at, typ)
		}
		if !ok || ret.kind != kindString {
			return g.fail(at, "this value cannot be interpolated yet")
		}
		return nil
	default:
		return g.fail(at, "this value cannot be interpolated yet")
	}
}
