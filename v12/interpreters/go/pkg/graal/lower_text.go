package graal

import (
	"strings"

	"able/interpreter-go/pkg/ast"
)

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
	for _, part := range expr.Parts {
		if part == nil {
			return valType{}, g.fail(expr, "string interpolation is missing a part")
		}
	}
	if len(expr.Parts) == 1 || len(expr.Parts) > maxConcatParts {
		return g.emitInterpolationChain(expr)
	}
	// One StringConcatFactory call site sizes and fills the result once.
	// Signed integers and bools are passed unformatted: the factory writes
	// the same text as Long.toString and Boolean.toString, without an
	// intermediate String.
	var recipe strings.Builder
	var params strings.Builder
	for _, part := range expr.Parts {
		if lit, ok := part.(*ast.StringLiteral); ok {
			if !strings.ContainsAny(lit.Value, "\x01\x02") {
				recipe.WriteString(lit.Value)
				continue
			}
			g.a.ldcString(lit.Value)
			params.WriteString("Ljava/lang/String;")
			recipe.WriteByte(1)
			continue
		}
		desc, err := g.emitConcatPart(part)
		if err != nil {
			return valType{}, err
		}
		params.WriteString(desc)
		recipe.WriteByte(1)
	}
	if params.Len() == 0 {
		g.a.ldcString(recipe.String())
		return stringType(), nil
	}
	g.a.stringConcat(recipe.String(), "("+params.String()+")Ljava/lang/String;")
	return stringType(), nil
}

// StringConcatFactory accepts at most 200 argument slots (a long takes two).
const maxConcatParts = 90

func (g *gen) emitConcatPart(part ast.Expression) (string, error) {
	if found, err := g.emitFormattedDynamic(part); found || err != nil {
		return "Ljava/lang/String;", err
	}
	typ, err := g.emitExpr(part)
	if err != nil {
		return "", err
	}
	switch {
	case typ.kind == kindLong && !typ.character && !typ.unsigned:
		return "J", nil
	case typ.kind == kindBool:
		return "Z", nil
	}
	return "Ljava/lang/String;", g.stringify(part, typ)
}

func (g *gen) emitInterpolationChain(expr *ast.StringInterpolation) (valType, error) {
	started := false
	for _, part := range expr.Parts {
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
		if !ok && (g.implementsError(typ) || extendsError(typ)) {
			if extendsError(typ) {
				g.emitErrorOfView()
			}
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
