package graal

const textCyclesClass = "able/prog/TextCycles"

// emitGuardedText emits the default text of a struct or array held in a local.
// A value reached again while its own text is being built has the text `again`,
// so a value that contains itself has a finite text (spec 6.12.0). Types whose
// values cannot contain themselves need no check.
func (g *gen) emitGuardedText(typ valType, value int, again string, body func() error) error {
	if !g.mayContainItself(typ) {
		return body()
	}
	locals := append([]vinfo(nil), g.a.locals...)
	first, start, handler, done := g.fresh("text_first"), g.fresh("text_start"), g.fresh("text_failed"), g.fresh("text_done")
	call := func(name, result string) {
		g.load(value, typ)
		g.a.invoke(0xb8, textCyclesClass, name, "(Ljava/lang/Object;)"+result, false)
	}
	call("enter", "Z")
	g.a.ifBranch(0x9a, first)
	g.a.ldcString(again)
	g.a.areturn()
	g.a.setStack(nil)
	g.a.label(first)
	g.a.label(start)
	if err := body(); err != nil {
		return err
	}
	g.a.locals = append([]vinfo(nil), locals...)
	call("leave", "V")
	g.a.gotoLabel(done)
	g.a.setStack([]vinfo{{kind: vtObject, class: "java/lang/Throwable"}})
	g.a.label(handler)
	g.a.catchRange(start, handler, handler, "java/lang/Throwable")
	call("leave", "V")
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

// repeatedText stands for a value inside its own text.
func (g *gen) repeatedText(typ valType) string {
	if typ.kind == kindArray {
		return "[...]"
	}
	if layout := g.layoutByClass(typ.class); layout != nil {
		return lexicalSourceName(layout.name) + " { ... }"
	}
	return "..."
}

// mayContainItself reports a struct or array type whose values can be reached
// from themselves through fields and elements. An interface or open value can
// hold any value.
func (g *gen) mayContainItself(root valType) bool {
	seen := map[string]bool{}
	var reaches func(valType) bool
	inside := func(typ valType) bool {
		if typ.kind == kindArray {
			return typ.elem != nil && reaches(*typ.elem)
		}
		layout := g.layoutByClass(typ.class)
		if layout == nil {
			return false
		}
		for _, field := range layout.fields {
			if reaches(field.typ) {
				return true
			}
		}
		return false
	}
	reaches = func(typ valType) bool {
		for _, one := range patternAlternatives(typ) {
			switch one.kind {
			case kindInterface, kindFieldValue:
				return true
			case kindStruct, kindArray:
				if one.kind == root.kind && one.class == root.class {
					return true
				}
				if key := typeIdentity(one); !seen[key] {
					seen[key] = true
					if inside(one) {
						return true
					}
				}
			}
		}
		return false
	}
	return inside(root)
}
