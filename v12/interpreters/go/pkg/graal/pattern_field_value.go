package graal

import "able/interpreter-go/pkg/ast"

func fieldPatternPrimitives() []valType {
	values := []valType{nilType(), {kind: kindUnit, class: unitClass}, boolType(), stringType(), charType(), floatType(), doubleType()}
	values = append(values, hostHandleType("IoHandle"), hostHandleType("ProcHandle"))
	for _, bits := range []int{8, 16, 32, 64, 128} {
		values = append(values, integerType(bits, false), integerType(bits, true))
	}
	return values
}

func (g *gen) emitFieldValuePattern(pat ast.Pattern, miss string, load func()) (bool, error) {
	switch p := pat.(type) {
	case *ast.TypedPattern:
		typ, err := g.typeOf(p.TypeAnnotation)
		if err != nil {
			return true, err
		}
		typ = valueType(typ)
		if typ.kind == kindInterface {
			// Test the handle first, then observe memoized Future layers on a
			// miss. Publish no binding until projection and the inner pattern pass.
			load()
			if err := g.emitOpenInterfacePatternProbe(typ, p, miss); err != nil {
				return true, err
			}
			converted, ok := g.typedConversions[p]
			if !ok {
				return true, g.fail(p, "open interface pattern conversion was not planned")
			}
			g.store(converted.slot, converted.typ)
			return true, g.emitPatternOn(p.Pattern, typ, miss, func() { g.load(converted.slot, converted.typ) })
		}
		return true, g.emitFieldTypedPattern(p, typ, miss, load)
	case *ast.StructPattern:
		if p.StructType == nil {
			return false, nil
		}
		subject, ok := g.patBind[p]
		if !ok {
			return true, g.fail(p, "named field pattern has no planned subject")
		}
		load()
		g.a.getfield(fieldValueClass, "value", "Ljava/lang/Object;")
		g.a.instanceof(subject.typ.class)
		g.a.ifBranch(0x99, miss)
		return true, g.emitPatternOn(p, subject.typ, miss, func() {
			load()
			g.a.getfield(fieldValueClass, "value", "Ljava/lang/Object;")
			g.unbox(subject.typ)
		})
	case *ast.LiteralPattern:
		if integer, ok := p.Literal.(*ast.IntegerLiteral); ok {
			if integer.Value == nil {
				return true, g.fail(integer, "integer pattern has no value")
			}
			load()
			g.a.ldcString(integer.Value.String())
			test := "numberEquals"
			if integer.IntegerType != nil {
				test = "integerEquals"
			}
			g.a.invoke(0xb6, fieldValueClass, test, "(Ljava/lang/String;)Z", true)
			g.a.ifBranch(0x99, miss)
			return true, nil
		}
		for _, typ := range fieldPatternPrimitives() {
			if !literalMatches(p.Literal, typ) {
				continue
			}
			load()
			g.a.getfield(fieldValueClass, "identity", "Ljava/lang/String;")
			g.a.ldcString(typeIdentity(typ))
			g.a.invoke(0xb6, "java/lang/String", "equals", "(Ljava/lang/Object;)Z", true)
			g.a.ifBranch(0x99, miss)
			load()
			g.a.getfield(fieldValueClass, "value", "Ljava/lang/Object;")
			g.unbox(typ)
			return true, g.emitLiteralTest(p.Literal, miss, typ)
		}
		return true, g.fail(p, "this open field literal pattern is not lowered yet")
	}
	return false, nil
}

func (g *gen) emitFieldTypedPattern(p *ast.TypedPattern, typ valType, miss string, load func()) error {
	converted, planned := g.typedConversions[p]
	if !planned {
		return g.fail(p, "open typed pattern conversion was not planned")
	}
	base := append([]vinfo(nil), g.a.stack...)
	done := g.fresh("field_typed")
	for _, target := range patternAlternatives(typ) {
		actuals := []valType{target}
		if target.numeric() {
			for _, primitive := range fieldPatternPrimitives() {
				if numericPatternWidening(primitive, target) {
					actuals = append(actuals, primitive)
				}
			}
		}
		for _, actual := range actuals {
			next := g.fresh("field_type_next")
			if actual.kind == kindInterface && actual.class != errorClass {
				if err := g.emitInterfacePatternValue(fieldValueType(), actual, p, next, load); err != nil {
					return err
				}
			} else {
				if actual.kind == kindInterface || actual.kind == kindStruct {
					load()
					g.a.getfield(fieldValueClass, "value", "Ljava/lang/Object;")
					g.a.instanceof(actual.class)
					g.a.ifBranch(0x99, next)
				} else {
					load()
					g.a.getfield(fieldValueClass, "identity", "Ljava/lang/String;")
					g.a.ldcString(typeIdentity(actual))
					g.a.invoke(0xb6, "java/lang/String", "equals", "(Ljava/lang/Object;)Z", true)
					g.a.ifBranch(0x99, next)
				}
				load()
				if actual.kind == kindFunc {
					if err := g.projectSemanticFunction(actual); err != nil {
						return err
					}
				} else {
					g.a.getfield(fieldValueClass, "value", "Ljava/lang/Object;")
					g.unbox(actual)
				}
			}
			if !actual.same(target) {
				g.a.numericConvert(actual, target)
			}
			if err := g.coerce(target, typ, p); err != nil {
				return err
			}
			g.store(converted.slot, typ)
			if err := g.emitPatternOn(p.Pattern, typ, miss, func() { g.load(converted.slot, typ) }); err != nil {
				return err
			}
			g.a.setStack(base)
			g.a.label(g.fresh("field_type_checked"))
			g.a.gotoLabel(done)
			g.a.setStack(base)
			g.a.label(next)
		}
	}
	g.a.gotoLabel(miss)
	g.a.setStack(base)
	g.a.label(done)
	return nil
}
