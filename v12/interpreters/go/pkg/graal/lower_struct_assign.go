package graal

import "able/interpreter-go/pkg/ast"

type structBind struct {
	name   string
	jvm    string
	typ    valType
	skip   bool
	at     ast.Node
	nested ast.Pattern
	whole  string
	lit    *ast.LiteralPattern
	fail   bool
	check  bool
	narrow valType
}

func discardAssign(expr *ast.AssignmentExpression) bool {
	if expr == nil {
		return false
	}
	switch left := expr.Left.(type) {
	case *ast.WildcardPattern:
		return left != nil
	case *ast.Identifier:
		return left != nil && left.Name == "_"
	default:
		return false
	}
}

func (g *gen) emitPatternAssign(expr *ast.AssignmentExpression, asValue bool) (bool, error) {
	if _, planned := g.patternSubjects[expr]; planned {
		return true, g.emitDestructure(expr, asValue)
	}
	switch expr.Left.(type) {
	case *ast.ArrayPattern, *ast.StructPattern:
		return true, g.emitDestructure(expr, asValue)
	default:
		return false, nil
	}
}

func (g *gen) scanStructAssign(expr *ast.AssignmentExpression, pattern *ast.StructPattern) error {
	switch expr.Operator {
	case ast.AssignmentDeclare, ast.AssignmentAssign:
	default:
		return g.fail(expr, "assignment %s is outside this prototype", expr.Operator)
	}
	if pattern == nil {
		return g.fail(expr, "struct pattern is missing")
	}
	if err := g.scanExpr(expr.Right); err != nil {
		return err
	}
	typ, err := g.inferType(expr.Right)
	if err != nil {
		return err
	}
	return g.scanDestructure(expr, pattern, typ)
}

func (g *gen) emitStructAssign(expr *ast.AssignmentExpression, asValue bool) error {
	return g.emitDestructure(expr, asValue)
}

func (g *gen) scanDestructure(expr *ast.AssignmentExpression, pattern ast.Pattern, typ valType) error {
	if typ.kind == kindArray {
		g.trackArray(typ)
	}
	g.patternSubjects[expr] = g.allocSlot(typ)
	impossible, refutable, err := g.assignmentPatternFacts(pattern, typ)
	if err != nil {
		return err
	}
	start := g.nextSlot
	seen := map[string]bool{}
	var introduced int
	if impossible {
		g.patternAssignmentState().impossible[pattern] = true
		introduced, err = g.declareFailedPattern(expr, pattern, &typ, seen)
	} else {
		introduced, err = g.declarePattern(pattern, typ, seen)
	}
	if err != nil {
		return err
	}
	if refutable {
		g.noteRefutablePatternBindings(expr, start)
	}
	if impossible {
		if err := g.resolveFailedPatternWriteTypes(); err != nil {
			return err
		}
	}
	if expr.Operator == ast.AssignmentDeclare && introduced == 0 && len(seen) > 0 && !g.globalDeclaration(expr) {
		return g.fail(expr, ":= must declare a new name")
	}
	return nil
}

func (g *gen) declareName(name string, typ valType, at ast.Node, seen map[string]bool) (int, error) {
	if name == "" || name == "_" {
		return 0, nil
	}
	if seen[name] {
		return 0, g.fail(at, "name %s is bound twice in one pattern", name)
	}
	seen[name] = true
	if g.pendingPatternBinding(name) != nil {
		return 0, g.resolvePendingPatternBinding(name, typ, ast.AssignmentAssign)
	}
	if existing, ok := g.lookupBinding(name); ok {
		if !g.assignable(typ, existing.typ) {
			return 0, g.fail(at, "%s expects %s", name, existing.typ.descriptor())
		}
		return 0, nil
	}
	var err error
	typ, err = g.sharedLocalType(name, typ)
	if err != nil {
		return 0, err
	}
	g.bindings[name] = binding{slot: g.nextSlot, typ: typ}
	g.nextSlot += typ.slots()
	return 1, nil
}

func (g *gen) declarePattern(pat ast.Pattern, typ valType, seen map[string]bool) (int, error) {
	switch p := pat.(type) {
	case *ast.WildcardPattern, *ast.LiteralPattern:
		return 0, nil
	case *ast.TypedPattern:
		view, err := g.acceptTyped(p, typ)
		if err != nil {
			return 0, err
		}
		if view.kind == typedFail {
			return 0, nil
		}
		bindType := typ
		if view.kind == typedNarrow {
			bindType = view.typ
		}
		return g.declarePattern(view.inner, bindType, seen)
	case *ast.Identifier:
		return g.declareName(p.Name, typ, p, seen)
	case *ast.StructPattern:
		if added, narrowed, err := g.declareNarrowedPattern(p, typ, seen); narrowed || err != nil {
			return added, err
		}
		if typ.kind != kindStruct {
			return 0, g.fail(p, "struct pattern requires a struct")
		}
		layout := g.layoutByClass(typ.class)
		if layout == nil {
			return 0, g.fail(p, "struct pattern does not match the subject")
		}
		fields, err := g.structAssignFields(p, layout, typ)
		if err != nil {
			return 0, err
		}
		return g.declareFields(fields, seen)
	case *ast.ArrayPattern:
		if added, narrowed, err := g.declareNarrowedPattern(p, typ, seen); narrowed || err != nil {
			return added, err
		}
		if typ.kind != kindArray || typ.elem == nil {
			return 0, g.fail(p, "array pattern requires an array")
		}
		g.trackArray(typ)
		total := 0
		for _, element := range p.Elements {
			if element == nil {
				return 0, g.fail(p, "array pattern element is missing")
			}
			if inner, innerType, ok := g.compositeElement(element, *typ.elem); ok {
				g.nestedSlots[inner] = g.allocSlot(innerType)
				if innerType.kind == kindArray {
					g.trackArray(innerType)
				}
			}
			added, err := g.declarePattern(element, *typ.elem, seen)
			if err != nil {
				return 0, err
			}
			total += added
		}
		if p.RestPattern == nil {
			return total, nil
		}
		switch rest := p.RestPattern.(type) {
		case *ast.WildcardPattern:
			return total, nil
		case *ast.Identifier:
			added, err := g.declareName(rest.Name, typ, rest, seen)
			return total + added, err
		default:
			return 0, g.fail(p, "unsupported rest pattern type")
		}
	default:
		return 0, g.fail(pat, "this pattern is not lowered yet")
	}
}

func (g *gen) declareFields(fields []structBind, seen map[string]bool) (int, error) {
	total := 0
	for _, field := range fields {
		if field.whole != "" {
			added, err := g.declareName(field.whole, field.typ, field.at, seen)
			if err != nil {
				return 0, err
			}
			total += added
		}
		if field.nested != nil {
			g.nestedSlots[field.nested] = g.allocSlot(field.typ)
			if field.typ.kind == kindArray {
				g.trackArray(field.typ)
			}
			added, err := g.declarePattern(field.nested, field.typ, seen)
			if err != nil {
				return 0, err
			}
			total += added
			continue
		}
		if field.skip {
			continue
		}
		bindType := field.typ
		if field.check {
			bindType = field.narrow
		}
		added, err := g.declareName(field.name, bindType, field.at, seen)
		if err != nil {
			return 0, err
		}
		total += added
	}
	return total, nil
}

func compositePattern(pat ast.Pattern) bool {
	switch pat.(type) {
	case *ast.StructPattern, *ast.ArrayPattern:
		return true
	default:
		return false
	}
}

func (g *gen) emitDestructure(expr *ast.AssignmentExpression, asValue bool) error {
	previousExpected := g.dynamicGenericExpected
	defer func() { g.dynamicGenericExpected = previousExpected }()
	if pattern, ok := expr.Left.(*ast.TypedPattern); ok {
		if typ, err := g.typeOf(pattern.TypeAnnotation); err == nil {
			g.dynamicGenericExpected = &typ
		}
	}
	pattern, ok := expr.Left.(ast.Pattern)
	if !ok || pattern == nil {
		return g.fail(expr, "assignment pattern is missing")
	}
	subject, ok := g.patternSubjects[expr]
	if !ok {
		return g.fail(expr, "missing pattern subject")
	}
	restore := g.expectFutureValue(subject.typ)
	var got valType
	var err error
	if subject.typ.kind == kindFieldValue && g.directDynamicResult(expr.Right) {
		got, err = g.emitExpectedRaw(expr.Right, fieldValueType())
	} else {
		got, err = g.emitExpr(expr.Right)
	}
	restore()
	g.dynamicGenericExpected = previousExpected
	if err != nil {
		return err
	}
	if !got.same(subject.typ) {
		return g.fail(expr.Right, "pattern expects %s", subject.typ.descriptor())
	}
	g.store(subject.slot, subject.typ)
	g.initializeTypedAssertion(expr)
	g.initializePatternBindings(expr)
	result, err := g.assignmentType(expr)
	if err != nil {
		return err
	}
	prefix := append([]vinfo(nil), g.a.stack...)
	miss, done := g.fresh("pmiss"), g.fresh("pend")
	g.patternDoomed = false
	var staged error
	if typed, simple := pattern.(*ast.TypedPattern); simple && subject.typ.kind == kindFieldValue {
		staged = g.stageOpenTypedAssignment(typed, subject, miss)
		if staged == nil {
			if stored := g.typedStorePatterns[typed]; stored != nil {
				staged = g.emitPattern(stored, g.patBind[typed.Pattern.(*ast.Identifier)], miss)
			}
		}
	} else {
		staged = g.stagePattern(pattern, subject, miss)
	}
	if staged != nil {
		return staged
	}
	if !g.patternDoomed {
		if err := g.commitPattern(pattern, subject); err != nil {
			return err
		}
		assigned := subject
		if typed, ok := pattern.(*ast.TypedPattern); ok {
			if id, ok := typed.Pattern.(*ast.Identifier); ok {
				assigned, _ = g.lookupBinding(id.Name)
			}
		}
		g.load(assigned.slot, assigned.typ)
		if err := g.coerce(assigned.typ, result, expr); err != nil {
			return err
		}
		matched := append([]vinfo(nil), g.a.stack...)
		g.a.gotoLabel(done)
		if g.checkedPatternAssignment(expr) {
			// The declaration `else` already matched (spec 5.4).
			g.a.setStack(prefix)
			g.a.label(miss)
			emitStateThrow(g.a, "declaration else: pattern failed after its check")
			g.a.setStack(matched)
			g.a.label(done)
			if !asValue {
				g.discard(result)
			}
			return nil
		}
	}
	g.a.setStack(prefix)
	g.a.label(miss)
	if g.patternAssignmentRaises(expr) {
		raise := g.emitPatternMatchError
		expected := ast.PatternShape(pattern)
		if typed, ok := pattern.(*ast.TypedPattern); ok {
			raise, expected = g.emitTypedMatchError, patternTypeLabel(g.typedConversions[typed].typ)
		}
		if err := raise(expected, subject); err != nil {
			return err
		}
		g.a.setStack(append(prefix, result.vinfo()))
		g.a.label(done)
		if !asValue {
			g.discard(result)
		}
		return nil
	}
	failure := g.structs["PatternMismatchError"]
	g.a.newObject(failure.className)
	g.a.dup()
	g.a.invoke(0xb7, failure.className, "<init>", "()V", true)
	if err := g.coerce(valType{kind: kindStruct, class: failure.className}, result, expr); err != nil {
		return err
	}
	g.a.label(done)
	if !asValue {
		g.discard(result)
	}
	return nil
}

func (g *gen) stagePattern(pat ast.Pattern, src binding, miss string) error {
	if g.patternAssignments != nil && g.patternAssignments.impossible[pat] {
		g.patternDoomed = true
		g.a.gotoLabel(miss)
		return nil
	}
	switch p := pat.(type) {
	case *ast.TypedPattern:
		if err := g.emitPattern(p, src, miss); err != nil {
			return err
		}
		if stored := g.typedStorePatterns[p]; stored != nil {
			return g.emitPattern(stored, g.patBind[p.Pattern.(*ast.Identifier)], miss)
		}
		return nil
	case *ast.StructPattern:
		src, err := g.stageNarrowedSubject(p, src, miss)
		if err != nil {
			return err
		}
		return g.stageStruct(p, src, miss)
	case *ast.ArrayPattern:
		src, err := g.stageNarrowedSubject(p, src, miss)
		if err != nil {
			return err
		}
		return g.stageArray(p, src, miss)
	default:
		return nil
	}
}

func (g *gen) stageStruct(pattern *ast.StructPattern, src binding, miss string) error {
	layout := g.layoutByClass(src.typ.class)
	if layout == nil {
		return g.fail(pattern, "struct pattern does not match the subject")
	}
	fields, err := g.structAssignFields(pattern, layout, src.typ)
	if err != nil {
		return err
	}
	for _, field := range fields {
		if field.fail {
			g.patternDoomed = true
			g.a.gotoLabel(miss)
			return nil
		}
		if field.check {
			g.load(src.slot, src.typ)
			g.getStructField(layout.className, field.jvm, field.typ)
			if err := g.emitNarrowTest(field.typ, field.narrow, miss); err != nil {
				return err
			}
		}
		if field.lit != nil {
			if !literalMatches(field.lit.Literal, field.typ) {
				return g.fail(field.lit, "pattern type does not match the subject")
			}
			g.load(src.slot, src.typ)
			g.getStructField(layout.className, field.jvm, field.typ)
			if err := g.emitLiteralTest(field.lit.Literal, miss, field.typ); err != nil {
				return err
			}
			continue
		}
		if field.nested == nil {
			continue
		}
		slot, ok := g.nestedSlots[field.nested]
		if !ok {
			return g.fail(field.at, "missing pattern subject")
		}
		g.load(src.slot, src.typ)
		g.getStructField(layout.className, field.jvm, field.typ)
		g.store(slot.slot, slot.typ)
		if err := g.stagePattern(field.nested, slot, miss); err != nil {
			return err
		}
	}
	return nil
}

func (g *gen) commitPattern(pat ast.Pattern, src binding) error {
	switch p := pat.(type) {
	case *ast.TypedPattern:
		return g.commitTypedAssertion(p)
	case *ast.StructPattern:
		return g.commitStruct(p, g.narrowedSubject(p, src))
	case *ast.ArrayPattern:
		return g.commitArray(p, g.narrowedSubject(p, src))
	case *ast.Identifier:
		if p == nil || p.Name == "" || p.Name == "_" {
			return nil
		}
		b, ok := g.lookupBinding(p.Name)
		if !ok {
			return g.fail(p, "unknown name %s", p.Name)
		}
		g.load(src.slot, src.typ)
		return g.storePatternBinding(src.typ, b, p)
	case *ast.WildcardPattern:
		return nil
	default:
		return g.fail(pat, "this pattern is not lowered yet")
	}
}

func (g *gen) commitStruct(pattern *ast.StructPattern, src binding) error {
	layout := g.layoutByClass(src.typ.class)
	if layout == nil {
		return g.fail(pattern, "struct pattern does not match the subject")
	}
	fields, err := g.structAssignFields(pattern, layout, src.typ)
	if err != nil {
		return err
	}
	for _, field := range fields {
		if field.whole != "" {
			b, ok := g.lookupBinding(field.whole)
			if !ok {
				return g.fail(field.at, "unknown name %s", field.whole)
			}
			g.load(src.slot, src.typ)
			g.getStructField(layout.className, field.jvm, field.typ)
			if err := g.storePatternBinding(field.typ, b, field.at); err != nil {
				return err
			}
		}
		if field.nested != nil {
			slot, ok := g.nestedSlots[field.nested]
			if !ok {
				return g.fail(field.at, "missing pattern subject")
			}
			if err := g.commitPattern(field.nested, slot); err != nil {
				return err
			}
			continue
		}
		if field.check && !field.skip {
			b, ok := g.lookupBinding(field.name)
			if !ok {
				return g.fail(field.at, "unknown name %s", field.name)
			}
			g.load(src.slot, src.typ)
			g.getStructField(layout.className, field.jvm, field.typ)
			if err := g.emitNarrowValue(field.typ, field.narrow); err != nil {
				return err
			}
			if err := g.storePatternBinding(field.narrow, b, field.at); err != nil {
				return err
			}
			continue
		}
		if field.skip {
			continue
		}
		b, ok := g.lookupBinding(field.name)
		if !ok {
			return g.fail(field.at, "unknown name %s", field.name)
		}
		g.load(src.slot, src.typ)
		g.getStructField(layout.className, field.jvm, field.typ)
		if err := g.storePatternBinding(field.typ, b, field.at); err != nil {
			return err
		}
	}
	return nil
}

func (g *gen) structAssignFields(pattern *ast.StructPattern, layout *structLayout, receiver valType) ([]structBind, error) {
	var err error
	layout, err = g.valueStructLayout(receiver, layout)
	if err != nil {
		return nil, err
	}
	if pattern.StructType != nil && pattern.StructType.Name != "" && !g.sameStruct(pattern.StructType.Name, layout) {
		return nil, g.fail(pattern, "struct type mismatch in destructuring")
	}
	positional := layout.positional
	if pattern.StructType != nil && pattern.StructType.Name != "" {
		positional = pattern.IsPositional
	}
	if positional {
		if !layout.positional {
			return nil, g.fail(pattern, "expected positional struct value")
		}
		if len(pattern.Fields) != len(layout.fields) {
			return nil, g.fail(pattern, "struct field count mismatch in destructuring")
		}
		out := make([]structBind, 0, len(pattern.Fields))
		for i, field := range pattern.Fields {
			local, ok := structFieldLocal(field)
			if !ok {
				return nil, g.fail(pattern, "positional pattern is missing a field")
			}
			decl := layout.fields[i]
			view, err := g.acceptTyped(local, decl.typ)
			if err != nil {
				return nil, err
			}
			if view.kind == typedFail {
				out = append(out, structBind{jvm: decl.name, typ: decl.typ, skip: true, fail: true, at: local})
				continue
			}
			local = view.inner
			check := view.kind == typedNarrow
			narrow := view.typ
			if lit, ok := local.(*ast.LiteralPattern); ok {
				out = append(out, structBind{jvm: decl.name, typ: decl.typ, skip: true, at: local, lit: lit})
				continue
			}
			name, skip, nested, err := g.classifyLocal(local)
			if err != nil {
				return nil, err
			}
			out = append(out, structBind{name: name, jvm: decl.name, typ: decl.typ, skip: skip, at: local, nested: nested, check: check, narrow: narrow})
		}
		return out, nil
	}
	if layout.positional {
		return nil, g.fail(pattern, "expected positional struct value")
	}
	seen := map[string]bool{}
	out := make([]structBind, 0, len(pattern.Fields))
	for _, field := range pattern.Fields {
		if field == nil || field.FieldName == nil || field.FieldName.Name == "" {
			return nil, g.fail(pattern, "struct pattern field is missing a name")
		}
		if seen[field.FieldName.Name] {
			return nil, g.fail(field, "field %s is matched twice", field.FieldName.Name)
		}
		seen[field.FieldName.Name] = true
		var decl structField
		found := false
		for _, item := range layout.fields {
			if item.name == field.FieldName.Name {
				decl = item
				found = true
				break
			}
		}
		if !found {
			return nil, g.fail(field, "Missing field '%s' during destructuring", field.FieldName.Name)
		}
		local, ok := structFieldLocal(field)
		if !ok {
			return nil, g.fail(field, "struct pattern field is missing a name")
		}
		view, err := g.acceptTyped(local, decl.typ)
		if err != nil {
			return nil, err
		}
		if view.kind == typedFail {
			out = append(out, structBind{jvm: decl.name, typ: decl.typ, skip: true, fail: true, at: local})
			continue
		}
		local = view.inner
		check := view.kind == typedNarrow
		narrow := view.typ
		if lit, ok := local.(*ast.LiteralPattern); ok {
			out = append(out, structBind{jvm: decl.name, typ: decl.typ, skip: true, at: local, lit: lit})
			continue
		}
		name, skip, nested, err := g.classifyLocal(local)
		if err != nil {
			return nil, err
		}
		typ := decl.typ
		if field.TypeAnnotation != nil {
			annotated, err := g.typeOf(field.TypeAnnotation)
			annotated = valueType(annotated)
			if err != nil {
				return nil, g.fail(field, "%v", err)
			}
			if !annotated.same(decl.typ) {
				if g.canNarrow(decl.typ, annotated) {
					check = true
					narrow = annotated
				} else {
					out = append(out, structBind{jvm: decl.name, typ: decl.typ, skip: true, fail: true, at: field})
					continue
				}
			}
		}
		whole := ""
		if nested != nil && field.Binding != nil && field.Binding.Name != "" && field.Binding.Name != "_" {
			whole = field.Binding.Name
		}
		out = append(out, structBind{name: name, jvm: decl.name, typ: typ, skip: skip, at: local, nested: nested, whole: whole, check: check, narrow: narrow})
	}
	return out, nil
}

func structFieldLocal(field *ast.StructPatternField) (ast.Pattern, bool) {
	if field == nil {
		return nil, false
	}
	if field.Pattern != nil {
		return field.Pattern, true
	}
	if field.Binding != nil {
		return field.Binding, true
	}
	if field.FieldName != nil {
		return field.FieldName, true
	}
	return nil, false
}

const (
	typedAsIs = iota
	typedFail
	typedNarrow
)

type typedDecision struct {
	inner ast.Pattern
	typ   valType
	kind  int
}

func (g *gen) acceptTyped(pat ast.Pattern, expect valType) (typedDecision, error) {
	typed, ok := pat.(*ast.TypedPattern)
	if !ok || typed == nil {
		return typedDecision{inner: pat, typ: expect, kind: typedAsIs}, nil
	}
	if typed.TypeAnnotation == nil || typed.Pattern == nil {
		return typedDecision{}, g.fail(typed, "typed pattern is missing a type")
	}
	annotated, err := g.typeOf(typed.TypeAnnotation)
	annotated = valueType(annotated)
	if err != nil {
		return typedDecision{}, g.fail(typed, "%v", err)
	}
	if annotated.same(expect) {
		return typedDecision{inner: typed.Pattern, typ: expect, kind: typedAsIs}, nil
	}
	if g.canNarrow(expect, annotated) {
		return typedDecision{inner: typed.Pattern, typ: annotated, kind: typedNarrow}, nil
	}
	return typedDecision{inner: typed.Pattern, typ: annotated, kind: typedFail}, nil
}

func (g *gen) canNarrow(expect, annotated valType) bool {
	if expect.kind == kindFieldValue && primitivePatternType(annotated) {
		return true
	}
	if expect.kind == kindUnion && g.variantTag(expect, annotated) >= 0 {
		return true
	}
	if (expect.kind == kindOption || expect.kind == kindResult) && expect.elem != nil && annotated.same(*expect.elem) {
		return true
	}
	return expect.kind == kindInterface && typeImplementsClass(g.regionEvidence(annotated, expect), expect.class, g.structs)
}

func (g *gen) emitNarrowTest(expect, annotated valType, miss string) error {
	if expect.kind == kindFieldValue {
		return g.emitOpenPrimitivePatternTest(annotated, miss)
	}
	if expect.kind == kindInterface && expect.class != errorClass && annotated.kind != kindInterface {
		g.a.invokeInterface(interfaceViewClass, "$typeIdentity", "()Ljava/lang/String;")
		g.a.ldcString(typeIdentity(annotated))
		g.a.invoke(0xb6, "java/lang/String", "equals", "(Ljava/lang/Object;)Z", true)
		g.a.ifBranch(0x99, miss)
		return nil
	}
	if expect.kind == kindUnion {
		tag := g.variantTag(expect, annotated)
		if tag < 0 {
			return g.fail(nil, "pattern type does not match the subject")
		}
		g.a.getfield(expect.class, "tag", "I")
		g.a.iconst(tag)
		g.a.ifIcmp(0xa0, miss)
		return nil
	}
	if expect.kind == kindOption || expect.kind == kindResult {
		g.a.getfield(outcomeClass, "ok", "Z")
		g.a.ifBranch(0x99, miss)
		return nil
	}
	g.a.instanceof(annotated.class)
	g.a.ifBranch(0x99, miss)
	return nil
}

func (g *gen) emitNarrowValue(expect, annotated valType) error {
	if expect.kind == kindFieldValue {
		return g.projectSemanticValue(annotated, nil)
	}
	if expect.kind == kindInterface && expect.class != errorClass && annotated.kind != kindInterface {
		g.a.invokeInterface(interfaceViewClass, "$payload", "()Ljava/lang/Object;")
		g.unbox(annotated)
		return nil
	}
	if expect.kind == kindUnion {
		variant := g.loadUnionPayload(expect, g.variantTag(expect, annotated))
		if !variant.same(annotated) {
			return g.emitNarrowValue(variant, annotated)
		}
		return nil
	}
	if expect.kind == kindOption || expect.kind == kindResult {
		g.a.getfield(outcomeClass, "value", "Ljava/lang/Object;")
		g.unbox(annotated)
		return nil
	}
	g.a.checkcast(annotated.class)
	return nil
}

func (g *gen) classifyLocal(pat ast.Pattern) (string, bool, ast.Pattern, error) {
	switch p := pat.(type) {
	case *ast.WildcardPattern:
		return "", true, nil, nil
	case *ast.Identifier:
		if p == nil || p.Name == "" || p.Name == "_" {
			return "", true, nil, nil
		}
		return p.Name, false, nil, nil
	case *ast.StructPattern, *ast.ArrayPattern:
		return "", false, p, nil
	default:
		return "", false, nil, g.fail(pat, "this pattern is not lowered yet")
	}
}
