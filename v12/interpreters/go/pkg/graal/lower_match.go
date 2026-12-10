package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) allocSlot(typ valType) binding {
	b := binding{slot: g.nextSlot, typ: typ}
	g.nextSlot += typ.slots()
	g.patternSlots = append(g.patternSlots, b)
	return b
}

func (g *gen) scanMatch(expr *ast.MatchExpression) error {
	if expr == nil || g.matchSeen[expr] {
		return nil
	}
	g.matchSeen[expr] = true
	if len(expr.Clauses) == 0 {
		return g.fail(expr, "match needs a clause")
	}
	if err := g.scanExpr(expr.Subject); err != nil {
		return err
	}
	subj, err := g.matchInputType(expr)
	if err != nil {
		return err
	}
	g.matchSubject[expr] = g.allocSlot(subj)
	saved := g.overlay
	defer func() { g.overlay = saved }()
	remaining := patternAlternatives(subj)
	for _, clause := range expr.Clauses {
		if clause == nil {
			return g.fail(expr, "match clause is missing")
		}
		patternType := subj
		if len(remaining) > 0 && (len(remaining) == 1 || len(remaining) < len(patternAlternatives(subj))) && g.catchallPattern(clause.Pattern) {
			patternType, err = g.joinFlowTypes(remaining)
			if err != nil {
				return err
			}
		}
		if err := g.scanPattern(clause.Pattern, patternType); err != nil {
			return err
		}
		if clause.Guard == nil {
			remaining = g.residualPatternTypes(clause.Pattern, remaining)
		}
	}
	g.noteMatchArmContexts(expr)
	for _, clause := range expr.Clauses {
		g.overlay = saved
		overlay, err := g.overlayOf(clause.Pattern)
		if err != nil {
			return err
		}
		g.overlay = overlay
		if err := g.scanMatchArm(expr, clause); err != nil {
			return err
		}
		// Retain each resolved arm type before the common result becomes a
		// union. Re-inferring generic calls under that union can retarget or
		// reject an already concrete argument such as identity(1).
		if typ, err := g.matchArmType(expr, clause); err == nil && typ.kind != kindNever {
			if g.matchContexts == nil {
				g.matchContexts = map[*ast.MatchClause]valType{}
			}
			g.matchContexts[clause] = typ
		}
	}
	return nil
}

func (g *gen) scanPattern(pat ast.Pattern, expect valType) error {
	switch p := pat.(type) {
	case *ast.WildcardPattern:
		return nil
	case *ast.Identifier:
		if p.Name != "_" {
			if _, bound := g.lookupBinding(p.Name); !bound {
				if _, ok := g.singletonByName(p.Name); ok {
					return nil
				}
			}
		}
		g.patBind[p] = g.allocSlot(expect)
		if p.Name != "_" {
			g.bindings[p.Name] = g.patBind[p]
		}
		return nil
	case *ast.LiteralPattern:
		if !literalMatches(p.Literal, expect) {
			return g.fail(p, "pattern type does not match the subject")
		}
		return nil
	case *ast.TypedPattern:
		typ, err := g.typeOf(p.TypeAnnotation)
		typ = valueType(typ)
		if err != nil {
			return err
		}
		g.typedConversions[p] = g.allocSlot(typ)
		if err := g.scanPattern(p.Pattern, typ); err != nil {
			return err
		}
		return nil
	case *ast.StructPattern:
		if handled, err := g.scanUnionStructPattern(p, expect); handled || err != nil {
			return err
		}
		layout, err := g.structPatternLayout(p, expect)
		if err != nil {
			return err
		}
		if layout == nil {
			return g.fail(p, "struct pattern does not match the subject")
		}
		if p.IsPositional {
			if !layout.positional {
				return g.fail(p, "struct %s has named fields", layout.name)
			}
			if len(p.Fields) != len(layout.fields) {
				return g.fail(p, "struct %s expects %d fields", layout.name, len(layout.fields))
			}
			g.patBind[p] = g.allocSlot(valType{kind: kindStruct, class: layout.className})
			for i, field := range p.Fields {
				if field == nil || field.Pattern == nil {
					return g.fail(p, "positional pattern is missing a field")
				}
				if err := g.scanPattern(field.Pattern, layout.fields[i].typ); err != nil {
					return err
				}
			}
			return nil
		}
		if layout.positional {
			return g.fail(p, "struct %s fields are numbered", layout.name)
		}
		g.patBind[p] = g.allocSlot(valType{kind: kindStruct, class: layout.className})
		seen := map[string]bool{}
		for _, field := range p.Fields {
			if field == nil || field.FieldName == nil {
				return g.fail(p, "struct pattern field is missing a name")
			}
			if seen[field.FieldName.Name] {
				return g.fail(field, "field %s is matched twice", field.FieldName.Name)
			}
			seen[field.FieldName.Name] = true
			found := false
			for _, decl := range layout.fields {
				if decl.name == field.FieldName.Name {
					found = true
					if err := g.scanPattern(field.Pattern, decl.typ); err != nil {
						return err
					}
				}
			}
			if !found {
				return g.fail(field, "struct %s has no field %s", layout.name, field.FieldName.Name)
			}
		}
		return nil
	case *ast.ArrayPattern:
		var arraySubject valType
		for _, alternative := range patternAlternatives(expect) {
			if alternative.kind == kindArray {
				if arraySubject.kind != kindVoid && !arraySubject.same(alternative) {
					return g.fail(p, "array pattern needs a typed pattern to distinguish element types")
				}
				if arraySubject.kind == kindArray {
					arraySubject = commonTypeEvidence(arraySubject, alternative)
				} else {
					arraySubject = alternative
				}
			}
		}
		if arraySubject.kind == kindArray {
			expect = arraySubject
		}
		if expect.kind != kindArray || expect.elem == nil {
			return g.fail(p, "array pattern requires an array subject")
		}
		g.trackArray(expect)
		g.patBind[p] = g.allocSlot(expect)
		for _, element := range p.Elements {
			if err := g.scanPattern(element, *expect.elem); err != nil {
				return err
			}
		}
		return g.scanArrayRest(p, expect)
	default:
		return g.fail(pat, "this pattern is not lowered yet")
	}
}

func (g *gen) scanArrayRest(p *ast.ArrayPattern, expect valType) error {
	if p.RestPattern == nil {
		return nil
	}
	switch rest := p.RestPattern.(type) {
	case *ast.WildcardPattern:
		return nil
	case *ast.Identifier:
		if rest.Name == "_" {
			return nil
		}
		g.patBind[rest] = g.allocSlot(expect)
		g.bindings[rest.Name] = g.patBind[rest]
		return nil
	default:
		return g.fail(p, "unsupported rest pattern type")
	}
}

func literalMatches(lit ast.Literal, expect valType) bool {
	if expect.kind == kindFieldValue {
		return true
	}
	if expect.kind == kindUnion {
		if union := unionValueLayout(expect); union != nil {
			for _, variant := range union.variants {
				if literalMatches(lit, variant) {
					return true
				}
			}
		}
		return false
	}
	if (expect.kind == kindOption || expect.kind == kindResult) && expect.elem != nil {
		if _, nilLiteral := lit.(*ast.NilLiteral); nilLiteral && expect.kind == kindOption {
			return true
		}
		return literalMatches(lit, *expect.elem)
	}
	switch lit.(type) {
	case *ast.NilLiteral:
		if expect.kind == kindOption || expect.kind == kindNil {
			return true
		}
		if expect.kind == kindResult && expect.elem != nil && expect.elem.kind == kindNil {
			return true
		}
		if expect.kind != kindUnion {
			return false
		}
		for _, union := range allUnions {
			if union.className != expect.class {
				continue
			}
			for _, variant := range union.variants {
				if variant.kind == kindNil {
					return true
				}
			}
		}
		return false
	case *ast.IntegerLiteral:
		return expect.integer()
	case *ast.FloatLiteral:
		return floatPatternMatches(lit.(*ast.FloatLiteral), expect)
	case *ast.CharLiteral:
		return expect.character
	case *ast.BooleanLiteral:
		return expect.kind == kindBool
	case *ast.StringLiteral:
		return expect.kind == kindString
	default:
		return false
	}
}

func (g *gen) overlayOf(pat ast.Pattern) (map[string]binding, error) {
	overlay := map[string]binding{}
	for name, bound := range g.overlay {
		overlay[name] = bound
	}
	if err := g.collectOverlay(pat, overlay); err != nil {
		return nil, err
	}
	return overlay, nil
}

func (g *gen) collectOverlay(pat ast.Pattern, dst map[string]binding) error {
	switch p := pat.(type) {
	case *ast.Identifier:
		if p.Name == "_" {
			return nil
		}
		b, ok := g.patBind[p]
		if !ok {
			if _, singleton := g.singletonByName(p.Name); singleton {
				return nil
			}
			return g.fail(p, "missing pattern binding")
		}
		if _, exists := dst[p.Name]; exists {
			return g.fail(p, "name %s is bound twice in one pattern", p.Name)
		}
		dst[p.Name] = b
	case *ast.TypedPattern:
		return g.collectOverlay(p.Pattern, dst)
	case *ast.StructPattern:
		for _, field := range p.Fields {
			if field != nil {
				if err := g.collectOverlay(field.Pattern, dst); err != nil {
					return err
				}
				if field.Binding != nil && g.structPatterns[p] != nil {
					if err := g.collectOverlay(field.Binding, dst); err != nil {
						return err
					}
				}
			}
		}
	case *ast.ArrayPattern:
		for _, element := range p.Elements {
			if err := g.collectOverlay(element, dst); err != nil {
				return err
			}
		}
		if id, ok := p.RestPattern.(*ast.Identifier); ok && id.Name != "_" {
			return g.collectOverlay(id, dst)
		}
	}
	return nil
}

func (g *gen) emitMatch(expr *ast.MatchExpression) (valType, error) {
	if err := g.scanMatch(expr); err != nil {
		return valType{}, err
	}
	subject := g.matchSubject[expr]
	base := append([]vinfo(nil), g.a.stack...)
	got, err := g.emitMatchInput(expr)
	if err != nil {
		return valType{}, err
	}
	if !got.same(subject.typ) {
		return valType{}, g.fail(expr.Subject, "match subject type changed")
	}
	g.store(subject.slot, subject.typ)
	joinLocals := append([]vinfo(nil), g.a.locals...)
	endLabel := g.fresh("mend")
	unified, err := g.matchValueType(expr)
	if err != nil {
		return valType{}, err
	}
	var result valType
	haveResult := false
	for _, clause := range expr.Clauses {
		leaveArm := g.enterMatchArm(expr, clause)
		nextLabel := g.fresh("mnext")
		g.renewPatternCells(clause.Pattern)
		if err := g.emitPattern(clause.Pattern, subject, nextLabel); err != nil {
			return valType{}, err
		}
		overlay, err := g.overlayOf(clause.Pattern)
		if err != nil {
			return valType{}, err
		}
		if clause.Guard != nil {
			saved := g.overlay
			g.overlay = overlay
			err := g.emitCondition(clause.Guard)
			g.overlay = saved
			if err == transferredOperand {
				g.a.setStack(base)
				g.a.locals = append([]vinfo(nil), joinLocals...)
				g.a.label(nextLabel)
				leaveArm()
				continue
			}
			if err != nil {
				return valType{}, err
			}
			g.a.ifBranch(0x99, nextLabel)
		}
		saved := g.overlay
		g.overlay = overlay
		if block, raised := raiseBlock(clause.Body); raised {
			terminated, err := g.emitStmtList(block.Body)
			g.overlay = saved
			if err != nil {
				return valType{}, err
			}
			if !terminated {
				return valType{}, g.fail(clause.Body, "raise must leave the match arm")
			}
			g.a.setStack(base)
			g.a.locals = append([]vinfo(nil), joinLocals...)
			g.a.label(nextLabel)
			leaveArm()
			continue
		}
		context := unified
		if expected, known := g.matchContexts[clause]; known {
			context = expected
		}
		body, err := g.emitExpected(clause.Body, context)
		g.overlay = saved
		if err == transferredOperand {
			g.a.setStack(base)
			g.a.locals = append([]vinfo(nil), joinLocals...)
			g.a.label(nextLabel)
			leaveArm()
			continue
		}
		if err != nil {
			return valType{}, err
		}
		if err := g.coerce(body, unified, clause.Body); err != nil {
			return valType{}, err
		}
		if !haveResult {
			result = unified
			haveResult = true
		} else if !g.assignable(body, unified) {
			return valType{}, g.fail(clause.Body, "match clauses must produce the same type")
		}
		g.a.gotoLabel(endLabel)
		g.a.setStack(base)
		g.a.locals = append([]vinfo(nil), joinLocals...)
		g.a.label(nextLabel)
		leaveArm()
	}
	g.a.label(g.fresh("mfail"))
	g.raiseEmpty("MatchError")
	if !haveResult {
		return valType{kind: kindNever}, nil
	}
	g.a.setStack(append(append([]vinfo(nil), base...), result.vinfo()))
	g.a.locals = append([]vinfo(nil), joinLocals...)
	g.a.label(endLabel)
	return result, nil
}

func (g *gen) emitMatchStmt(expr *ast.MatchExpression) (bool, error) {
	if _, ok := g.matchSubject[expr]; !ok {
		if err := g.scanMatch(expr); err != nil {
			return false, err
		}
	}
	subject := g.matchSubject[expr]
	base := append([]vinfo(nil), g.a.stack...)
	got, err := g.emitMatchInput(expr)
	if err != nil {
		return false, err
	}
	if !got.same(subject.typ) {
		return false, g.fail(expr.Subject, "match subject type changed")
	}
	g.store(subject.slot, subject.typ)
	joinLocals := append([]vinfo(nil), g.a.locals...)
	endLabel := g.fresh("mend")
	falls := false
	for _, clause := range expr.Clauses {
		if clause == nil || clause.Body == nil {
			return false, g.fail(expr, "match clause is missing")
		}
		leaveArm := g.enterMatchArm(expr, clause)
		nextLabel := g.fresh("mnext")
		g.renewPatternCells(clause.Pattern)
		if err := g.emitPattern(clause.Pattern, subject, nextLabel); err != nil {
			return false, err
		}
		overlay, err := g.overlayOf(clause.Pattern)
		if err != nil {
			return false, err
		}
		if clause.Guard != nil {
			saved := g.overlay
			g.overlay = overlay
			err := g.emitCondition(clause.Guard)
			g.overlay = saved
			if err == transferredOperand {
				g.a.setStack(base)
				g.a.locals = append([]vinfo(nil), joinLocals...)
				g.a.label(nextLabel)
				leaveArm()
				continue
			}
			if err != nil {
				return false, err
			}
			g.a.ifBranch(0x99, nextLabel)
		}
		stmt, ok := clause.Body.(ast.Statement)
		if !ok {
			return false, g.fail(clause.Body, "match arm must be a statement")
		}
		saved := g.overlay
		g.overlay = overlay
		terminated, err := g.emitStmt(stmt)
		g.overlay = saved
		if err != nil {
			return false, err
		}
		if !terminated {
			g.a.gotoLabel(endLabel)
			falls = true
		}
		g.a.setStack(base)
		g.a.locals = append([]vinfo(nil), joinLocals...)
		g.a.label(nextLabel)
		leaveArm()
	}
	g.raiseEmpty("MatchError")
	if !falls {
		return true, nil
	}
	g.a.setStack(base)
	g.a.locals = append([]vinfo(nil), joinLocals...)
	g.a.label(endLabel)
	return false, nil
}

func raiseBlock(expr ast.Expression) (*ast.BlockExpression, bool) {
	block, ok := expr.(*ast.BlockExpression)
	if !ok || block == nil || len(block.Body) == 0 {
		return nil, false
	}
	_, ok = block.Body[len(block.Body)-1].(*ast.RaiseStatement)
	return block, ok
}

func (g *gen) emitSingletonPattern(id *ast.Identifier, expect valType, next string, load func()) error {
	typ, ok := g.singletonByName(id.Name)
	if !ok {
		return g.fail(id, "missing pattern binding")
	}
	if expect.kind == kindUnion {
		tag := g.variantTag(expect, typ)
		if tag < 0 {
			g.skipArm(next)
			return nil
		}
		load()
		g.a.getfield(expect.class, "tag", "I")
		g.a.iconst(tag)
		g.a.ifIcmp(0xa0, next)
		return nil
	}
	if expect.kind == kindStruct && expect.class == typ.class {
		return nil
	}
	g.skipArm(next)
	return nil
}

func (g *gen) skipArm(next string) {
	stack := append([]vinfo(nil), g.a.stack...)
	g.a.gotoLabel(next)
	g.a.setStack(stack)
	g.a.label(g.fresh("sdead"))
}

func (g *gen) emitPattern(pat ast.Pattern, subject binding, next string) error {
	return g.emitPatternOn(pat, subject.typ, next, func() {
		g.load(subject.slot, subject.typ)
	})
}

func (g *gen) emitPatternOn(pat ast.Pattern, expect valType, next string, load func()) error {
	if expect.same(errorType()) {
		logical, err := g.errorPatternUsesPayload(pat)
		if err != nil {
			return err
		}
		if logical {
			if err := ensureKernelErrorWrapper(); err != nil {
				return err
			}
			original := load
			load = func() {
				original()
				g.a.invoke(0xb8, kernelErrorWrapperClass, "unwrap", "("+errorType().descriptor()+")"+errorType().descriptor(), false)
			}
		}
	}
	if expect.kind == kindFieldValue {
		if handled, err := g.emitFieldValuePattern(pat, next, load); handled || err != nil {
			return err
		}
	}
	if p, typed := pat.(*ast.TypedPattern); typed {
		typ, err := g.typeOf(p.TypeAnnotation)
		if err != nil {
			return err
		}
		typ = valueType(typ)
		if !typ.same(expect) && (typ.kind == kindOption || typ.kind == kindResult || typ.kind == kindUnion) && g.assignable(expect, typ) {
			return g.emitConvertedPattern(p, expect, typ, next, load)
		}
	}
	if g.patternNeedsOutcomeValue(pat, expect) {
		return g.emitOutcomePattern(pat, expect, next, load)
	}
	switch p := pat.(type) {
	case *ast.WildcardPattern:
		return nil
	case *ast.Identifier:
		b, ok := g.patBind[p]
		if !ok {
			return g.emitSingletonPattern(p, expect, next, load)
		}
		load()
		if g.assignable(expect, b.typ) {
			if err := g.coerce(expect, b.typ, p); err != nil {
				return err
			}
		} else {
			if err := g.emitResidualBinding(expect, b.typ); err != nil {
				return err
			}
		}
		g.store(b.slot, b.typ)
		return nil
	case *ast.LiteralPattern:
		if !literalMatches(p.Literal, expect) {
			g.skipArm(next)
			return nil
		}
		if handled, err := g.emitDesignatedLiteralPattern(p, expect, next, load); handled || err != nil {
			return err
		}
		if expect.kind == kindUnion {
			return g.emitUnionLiteralPattern(p, expect, next, load)
		}

		load()
		return g.emitLiteralTest(p.Literal, next, expect)
	case *ast.TypedPattern:
		typ, err := g.typeOf(p.TypeAnnotation)
		typ = valueType(typ)
		if err != nil {
			return err
		}
		if typ.same(expect) {
			return g.emitPatternOn(p.Pattern, typ, next, load)
		}
		if expect.kind == kindInterface && expect.class != errorClass && typ.kind != kindInterface {
			load()
			g.a.invokeInterface(interfaceViewClass, "$typeIdentity", "()Ljava/lang/String;")
			g.a.ldcString(typeIdentity(typ))
			g.a.invoke(0xb6, "java/lang/String", "equals", "(Ljava/lang/Object;)Z", true)
			g.a.ifBranch(0x99, next)
			return g.emitPatternOn(p.Pattern, typ, next, func() {
				load()
				g.a.invokeInterface(interfaceViewClass, "$payload", "()Ljava/lang/Object;")
				g.unbox(typ)
			})
		}
		if expect.kind == kindUnion {
			return g.emitUnionTypedPattern(p, expect, typ, next, load)
		}

		if numericPatternWidening(expect, typ) {
			return g.emitPatternOn(p.Pattern, typ, next, func() {
				load()
				g.a.numericConvert(expect, typ)
			})
		}
		if typ.kind == kindInterface && typ.class == errorClass && implementsErrorType(expect, g.structs) {
			return g.emitPatternOn(p.Pattern, typ, next, load)
		}
		if !typ.same(expect) {
			if (expect.class == "java/lang/Object" || expect.kind == kindInterface) && (typ.kind == kindStruct || typ.kind == kindInterface) {
				load()
				g.a.instanceof(typ.class)
				g.a.ifBranch(0x99, next)
				return g.emitPatternOn(p.Pattern, typ, next, func() {
					load()
					g.a.checkcast(typ.class)
				})
			}
			g.skipArm(next)
			return nil
		}
		return g.emitPatternOn(p.Pattern, typ, next, load)
	case *ast.StructPattern:
		slot, ok := g.patBind[p]
		if plan := g.structPatterns[p]; plan != nil {
			return g.emitUnionStructPattern(p, plan, expect, next, load)
		}
		if !ok {
			g.skipArm(next)
			return nil
		}
		if expect.kind != kindUnion && expect.kind != kindInterface && !expect.same(slot.typ) {
			g.skipArm(next)
			return nil
		}

		if expect.kind == kindInterface && expect.class != errorClass {
			original := load
			load = func() { original(); g.a.invokeInterface(interfaceViewClass, "$payload", "()Ljava/lang/Object;") }
		}
		if expect.kind == kindUnion {
			tag := g.variantTag(expect, slot.typ)
			if tag < 0 {
				g.skipArm(next)
				return nil
			}
			load()
			g.a.getfield(expect.class, "tag", "I")
			g.a.iconst(tag)
			g.a.ifIcmp(0xa0, next)
			if union := unionValueLayout(expect); union != nil && union.variants[tag].kind == kindInterface {
				variant := union.variants[tag]
				return g.emitPatternOn(p, variant, next, func() {
					load()
					g.loadUnionPayload(expect, tag)
				})
			}
			load()
			g.loadUnionPayload(expect, tag)
			g.store(slot.slot, slot.typ)
		} else if expect.class == "java/lang/Object" || expect.kind == kindInterface {
			load()
			g.a.instanceof(slot.typ.class)
			g.a.ifBranch(0x99, next)
			load()
			g.a.checkcast(slot.typ.class)
			g.store(slot.slot, slot.typ)
		} else {
			load()
			g.store(slot.slot, slot.typ)
		}
		layout := g.layoutByClass(slot.typ.class)
		if p.IsPositional {
			for i, field := range p.Fields {
				decl := layout.fields[i]
				err := g.emitPatternOn(field.Pattern, decl.typ, next, func() {
					g.load(slot.slot, slot.typ)
					g.getStructField(layout.className, decl.name, decl.typ)
				})
				if err != nil {
					return err
				}
			}
			return nil
		}
		for _, field := range p.Fields {
			var fieldType valType
			for _, decl := range layout.fields {
				if decl.name == field.FieldName.Name {
					fieldType = decl.typ
				}
			}
			err := g.emitPatternOn(field.Pattern, fieldType, next, func() {
				g.load(slot.slot, slot.typ)
				g.getStructField(layout.className, field.FieldName.Name, fieldType)
			})
			if err != nil {
				return err
			}
		}
		return nil
	case *ast.ArrayPattern:
		slot, ok := g.patBind[p]
		if !ok {
			g.skipArm(next)
			return nil
		}
		if expect.kind == kindUnion {
			annotation, ok := resolvedTypeExpression(slot.typ)
			if !ok {
				return g.fail(p, "array pattern element type is not available")
			}
			return g.emitUnionTypedPattern(ast.NewTypedPattern(p, annotation), expect, slot.typ, next, load)
		}
		if !expect.same(slot.typ) {
			g.skipArm(next)
			return nil
		}
		load()
		g.store(slot.slot, slot.typ)
		g.load(slot.slot, slot.typ)
		g.a.invoke(0xb6, slot.typ.class, "size", "()J", true)
		g.a.lconst(int64(len(p.Elements)))
		g.a.lcmp()
		fail := byte(0x9a)
		if p.RestPattern != nil {
			fail = 0x9b
		}
		g.a.ifBranch(fail, next)
		for i, element := range p.Elements {
			index := i
			err := g.emitPatternOn(element, *slot.typ.elem, next, func() {
				g.load(slot.slot, slot.typ)
				g.a.lconst(int64(index))
				g.a.invoke(0xb6, slot.typ.class, "get", "(J)"+slot.typ.elem.descriptor(), true)
			})
			if err != nil {
				return err
			}
		}
		return g.emitArrayRest(p, slot)
	default:
		return g.fail(pat, "this pattern is not lowered yet")
	}
}

func (g *gen) emitLiteralTest(lit ast.Literal, next string, types ...valType) error {
	switch n := lit.(type) {
	case *ast.NilLiteral:
		g.a.ifNonNull(next)
		return nil
	case *ast.IntegerLiteral:
		if len(types) > 0 && types[0].kind == kindWide {
			typ := types[0]
			got, err := g.emitExpected(n, typ)
			if err != nil {
				return err
			}
			g.a.numericConvert(got, typ)
			g.a.iconst(boolInt(typ.unsigned))
			g.a.invoke(0xb8, wideClass, "compare", "("+wideDesc+wideDesc+"Z)I", false)
			g.a.ifBranch(0x9a, next)
			return nil
		}
		if n.Value == nil || !n.Value.IsInt64() {
			return g.fail(n, "integer pattern does not fit in i64")
		}
		g.a.lconst(n.Value.Int64())
		g.a.lcmp()
		g.a.ifBranch(0x9a, next)
		return nil
	case *ast.FloatLiteral:
		if len(types) == 0 || !types[0].floating() {
			return g.fail(n, "pattern type does not match the subject")
		}
		return g.emitFloatLiteralTest(n, types[0], next)
	case *ast.CharLiteral:
		if _, err := g.emitCharLiteral(n); err != nil {
			return err
		}
		g.a.lcmp()
		g.a.ifBranch(0x9a, next)
		return nil
	case *ast.BooleanLiteral:
		if n.Value {
			g.a.iconst(1)
		} else {
			g.a.iconst(0)
		}
		g.a.ifIcmp(0xa0, next)
		return nil
	case *ast.StringLiteral:
		g.a.ldcString(n.Value)
		g.a.invoke(0xb6, "java/lang/String", "equals", "(Ljava/lang/Object;)Z", true)
		g.a.ifBranch(0x99, next)
		return nil
	default:
		return g.fail(lit, "this literal pattern is not lowered yet")
	}
}

func emitThrowMessage(a *assembler, className, message string) {
	a.newObject(className)
	a.dup()
	a.ldcString(message)
	a.invoke(0xb7, className, "<init>", "(Ljava/lang/String;)V", true)
	a.athrow()
}

func (g *gen) matchValueType(expr *ast.MatchExpression) (valType, error) {
	armTypes := make([]valType, 0, len(expr.Clauses))
	armResults := make([]ast.Expression, 0, len(expr.Clauses))
	for _, clause := range expr.Clauses {
		if clause == nil || clause.Body == nil {
			return valType{}, g.fail(expr, "match clause is missing")
		}
		if _, raised := raiseBlock(clause.Body); raised {
			continue
		}
		overlay, err := g.overlayOf(clause.Pattern)
		if err != nil {
			return valType{}, err
		}
		saved := g.overlay
		g.overlay = overlay
		typ, err := g.matchArmType(expr, clause)
		g.overlay = saved
		if err != nil {
			return valType{}, err
		}
		armTypes = append(armTypes, typ)
		armResults = append(armResults, resultExpression(clause.Body))
	}
	if len(armTypes) == 0 {
		return valType{}, g.fail(expr, "match must produce a value")
	}
	if shared, ok := siblingLiteralType(armResults, armTypes); ok {
		return shared, nil
	}
	return g.unifyTypes(armTypes, expr)
}
