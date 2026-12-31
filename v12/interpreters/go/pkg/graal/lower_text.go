package graal

import (
	"strings"
	"unicode/utf16"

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
	var params []string
	literal := 0
	for _, part := range expr.Parts {
		if lit, ok := part.(*ast.StringLiteral); ok {
			if !strings.ContainsAny(lit.Value, "\x01\x02") {
				recipe.WriteString(lit.Value)
				literal += len(utf16.Encode([]rune(lit.Value)))
				continue
			}
			g.a.ldcString(lit.Value)
			params = append(params, "Ljava/lang/String;")
			recipe.WriteByte(1)
			continue
		}
		desc, err := g.emitConcatPart(part)
		if err != nil {
			return valType{}, err
		}
		params = append(params, desc)
		recipe.WriteByte(1)
	}
	if len(params) == 0 {
		g.a.ldcString(recipe.String())
		return stringType(), nil
	}
	g.emitCheckedConcat(recipe.String(), params, literal)
	return stringType(), nil
}

// emitCheckedConcat joins the parts on the stack. The JVM fails for a String
// above its limit with an OutOfMemoryError; the handler names the size asked
// for (spec 6.8). The parts are kept in locals for it, which compiled code
// does not pay for.
func (g *gen) emitCheckedConcat(recipe string, params []string, literal int) {
	if len(params) == 1 && literal < 1<<12 && params[0] != "Ljava/lang/String;" {
		g.a.stringConcat(recipe, "("+params[0]+")Ljava/lang/String;")
		return // a number cannot reach the limit
	}
	totalSlots, locals := g.totalSlots, append([]vinfo(nil), g.a.locals...)
	defer func() { g.totalSlots, g.a.locals = totalSlots, locals }()
	parts := make([]binding, len(params))
	for i, desc := range params {
		typ := stringType()
		switch desc {
		case "J":
			typ = longType()
		case "Z":
			typ = boolType()
		}
		parts[i] = g.fieldTransportSlot(typ, true)
	}
	for i := len(parts) - 1; i >= 0; i-- {
		g.store(parts[i].slot, parts[i].typ)
	}
	prefix := append([]vinfo(nil), g.a.stack...)
	start, handler, done := g.fresh("concat"), g.fresh("concat_failed"), g.fresh("concat_done")
	g.a.label(start)
	for _, part := range parts {
		g.load(part.slot, part.typ)
	}
	g.a.stringConcat(recipe, "("+strings.Join(params, "")+")Ljava/lang/String;")
	g.a.gotoLabel(done)
	g.a.setStack([]vinfo{{kind: vtObject, class: outOfMemoryClass}})
	g.a.label(handler)
	g.a.catchRange(start, handler, handler, outOfMemoryClass)
	g.a.lconst(int64(literal))
	for i, part := range parts {
		g.load(part.slot, part.typ)
		g.a.invoke(0xb8, sizesClass, "more", "(J"+params[i]+")J", false)
	}
	g.a.invoke(0xb8, limitsClass, "textFailure", textFailureDesc, false)
	g.a.athrow()
	g.a.setStack(append(prefix, stringType().vinfo()))
	g.a.label(done)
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
			g.a.invoke(0xb8, limitsClass, "concat", stringPairDesc, false)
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
	case kindArray, kindUnion, kindOption, kindResult:
		if own, err := g.hasOwnText(typ); err != nil {
			return err
		} else if own {
			_, _, err := g.emitMemberCallable(typ, "to_string", nil, nil, at)
			return err
		}
	}
	switch typ.kind {
	case kindArray:
		return g.stringifyComposite(at, typ)
	case kindFunc, kindPolyFunc, kindFuture, kindChannel, kindMutex, kindIter, kindDyn:
		g.discard(typ)
		g.a.ldcString(opaqueText[typ.kind])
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
			if !g.foreignStruct(typ) {
				return g.stringifyComposite(at, typ)
			}
			locals := append([]vinfo(nil), g.a.locals...)
			defer func() { g.a.locals = locals }()
			value := g.fieldTransportSlot(typ, true)
			g.store(value.slot, typ)
			return g.emitForeignText(typ, value.slot, func() error {
				g.load(value.slot, typ)
				return g.stringifyComposite(at, typ)
			})
		}
		if !ok {
			g.discard(typ)
			g.a.ldcString(opaqueInterfaceText(typ))
			return nil
		}
		if ret.kind != kindString {
			return g.fail(at, "to_string must return a String")
		}
		return nil
	default:
		return g.fail(at, "this value has no text")
	}
}

// opaqueText is the text of values that show no internal state (spec 6.12.1).
var opaqueText = map[kindTag]string{
	kindFunc: "<function>", kindPolyFunc: "<function>", kindFuture: "[future]",
	kindChannel: "<Channel>", kindMutex: "<Mutex>", kindIter: "<interface Iterator>", kindDyn: "<Package>",
}

// opaqueInterfaceText is the text of an interface value without to_string.
func opaqueInterfaceText(typ valType) string {
	name := typ.class
	if layout := allIfaces[typ.class]; layout != nil {
		name = lexicalSourceName(layout.name)
	}
	return "<interface " + name + ">"
}
