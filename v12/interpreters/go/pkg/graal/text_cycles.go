package graal

import "unicode/utf16"

const textCyclesClass = "able/prog/TextCycles"

// emitGuardedText emits the default text of a struct or array held in a local.
// A value inside its own text is written as its number there, so a value that
// contains itself has a finite text (spec 6.12.0). Types whose values hold no
// value that could contain itself need no check.
func (g *gen) emitGuardedText(typ valType, value int, body func() error) error {
	if !g.mayHoldCircle(typ) {
		return body()
	}
	locals := append([]vinfo(nil), g.a.locals...)
	first, start, end, handler, done := g.fresh("text_first"), g.fresh("text_start"), g.fresh("text_end"), g.fresh("text_failed"), g.fresh("text_done")
	g.load(value, typ)
	g.a.invoke(0xb8, textCyclesClass, "enter", "(Ljava/lang/Object;)Ljava/lang/String;", false)
	g.a.dup()
	g.a.ifNull(first)
	g.a.areturn()
	g.a.setStack([]vinfo{stringType().vinfo()})
	g.a.label(first)
	g.a.popCat1()
	g.a.label(start)
	if err := body(); err != nil {
		return err
	}
	g.a.label(end)
	g.a.locals = append([]vinfo(nil), locals...)
	g.load(value, typ)
	g.a.iconst(g.numberPosition(typ))
	g.a.invoke(0xb8, textCyclesClass, "leave", "(Ljava/lang/String;Ljava/lang/Object;I)Ljava/lang/String;", false)
	g.a.dup()
	g.a.ifNonNull(done)
	g.a.popCat1()
	g.a.gotoLabel(start)
	g.a.setStack([]vinfo{{kind: vtObject, class: "java/lang/Throwable"}})
	g.a.label(handler)
	g.a.catchRange(start, end, handler, "java/lang/Throwable")
	g.load(value, typ)
	g.a.invoke(0xb8, textCyclesClass, "fail", "(Ljava/lang/Object;)V", false)
	g.a.athrow()
	g.a.setStack([]vinfo{stringType().vinfo()})
	g.a.label(done)
	return nil
}

// emitForeignText leaves the text of a struct held in a local: that of the
// Display its declaring package has when this program holds only the layout of
// the struct (spec 13.5), otherwise what standard leaves.
func (g *gen) emitForeignText(typ valType, value int, standard func() error) error {
	if !g.foreignStruct(typ) {
		return standard()
	}
	done := g.fresh("foreign_text")
	g.load(value, typ)
	if err := g.emitSemanticValue(typ); err != nil {
		return err
	}
	g.a.invoke(0xb8, "able/prog/ForeignOperators", "text", "("+fieldValueType().descriptor()+")Ljava/lang/String;", false)
	g.a.dup()
	g.a.ifNonNull(done)
	locals := append([]vinfo(nil), g.a.locals...)
	g.a.popCat1()
	if err := standard(); err != nil {
		return err
	}
	g.a.locals = locals
	g.a.label(done)
	return nil
}

// numberPosition is where the number of a value stands in its text:
// `Node #1 { next: #1 }` and `#1 [#1]`.
func (g *gen) numberPosition(typ valType) int {
	if layout := g.layoutByClass(typ.class); typ.kind == kindStruct && layout != nil {
		return len(utf16.Encode([]rune(lexicalSourceName(layout.name)))) + 1
	}
	return 0
}

// mayHoldCircle reports a struct or array type from which a value can be
// reached that contains itself: a type that fields and elements lead back to,
// or an interface or open value, which can hold any value. The numbers count
// through the whole text, so it begins with the outermost such value.
func (g *gen) mayHoldCircle(root valType) bool {
	open, done := map[string]bool{}, map[string]bool{}
	var circular func(valType) bool
	circular = func(typ valType) bool {
		for _, one := range patternAlternatives(typ) {
			switch one.kind {
			case kindInterface, kindFieldValue:
				return true
			case kindStruct, kindArray:
				key := typeIdentity(one)
				if open[key] {
					return true
				}
				if done[key] {
					continue
				}
				open[key], done[key] = true, true
				if one.kind == kindArray {
					if one.elem != nil && circular(*one.elem) {
						return true
					}
				} else if layout := g.layoutByClass(one.class); layout != nil {
					for _, field := range layout.fields {
						if circular(field.typ) {
							return true
						}
					}
				}
				delete(open, key)
			}
		}
		return false
	}
	return circular(root)
}
