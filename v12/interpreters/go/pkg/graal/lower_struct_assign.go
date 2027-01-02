package graal

import "able/interpreter-go/pkg/ast"

type structBind struct {
	name   string
	jvm    string
	typ    valType
	skip   bool
	at     ast.Node
	nested ast.Pattern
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
	if refutable && !impossible {
		accepted, err := g.arrayLiteralAccepts(pattern, expr.Right, typ)
		if err != nil {
			return err
		}
		refutable = !accepted
	}
	if !refutable {
		g.patternAssignmentState().irrefutable[expr] = true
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
	g.notePatternBindings(expr, start, refutable)
	if impossible {
		if err := g.resolveFailedPatternWriteTypes(); err != nil {
			return err
		}
	}
	if expr.Operator == ast.AssignmentDeclare && introduced == 0 && len(seen) > 0 && !g.globalDeclaration(expr) {
		return g.fail(expr, "%s", redeclaredMessage(sortedKeys(seen)))
	}
	return nil
}

func (g *gen) declareName(name string, typ valType, at ast.Node, seen map[string]bool) (int, error) {
	if name == "" || name == "_" {
		return 0, nil
	}
	if seen[name] {
		return 0, g.fail(at, "name %s is bound twice in one pattern", sourceVariableName(name))
	}
	seen[name] = true
	if g.pendingPatternBinding(name) != nil {
		return 0, g.resolvePendingPatternBinding(name, typ, ast.AssignmentAssign)
	}
	if existing, ok := g.lookupBinding(name); ok {
		if !g.assignable(typ, existing.typ) {
			return 0, g.fail(at, "%s expects %s", name, existing.typ.String())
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
		if plan := g.typedWholes[p]; plan != nil {
			return g.declarePattern(p.Pattern, plan.whole.typ, seen)
		}
		view, err := g.acceptTyped(p, typ)
		if err != nil {
			return 0, err
		}
		if view.kind == typedFail {
			return 0, nil
		}
		if view.kind == typedConvert {
			return g.declareConverted(p, view.typ, seen)
		}
		bindType := typ
		if view.kind == typedNarrow {
			bindType = view.typ
		}
		return g.declarePattern(view.inner, bindType, seen)
	case *ast.Identifier:
		return g.declareName(p.Name, typ, p, seen)
	case *ast.StructPattern:
		if g.matchedByClause(p, typ) {
			return g.declareMatched(p, typ, seen)
		}
		if plan, err := g.planUnionFields(p, typ); plan != nil || err != nil {
			if err != nil {
				return 0, err
			}
			return g.declareUnionFields(p, plan, seen)
		}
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
		if g.matchedByClause(p, typ) {
			return g.declareMatched(p, typ, seen)
		}
		if plan, err := g.planArrayMembers(p, typ); plan != nil || err != nil {
			if err != nil {
				return 0, err
			}
			return g.declareArrayMembers(p, plan, seen)
		}
		if added, narrowed, err := g.declareNarrowedPattern(p, typ, seen); narrowed || err != nil {
			return added, err
		}
		if typ.kind != kindArray || typ.elem == nil {
			return 0, g.fail(p, "array pattern requires an array")
		}
		g.trackArray(typ)
		return g.declareArrayParts(p, typ, typ, seen)
	default:
		return 0, g.fail(pat, "this pattern is not lowered yet")
	}
}

// declareArrayParts declares an array pattern's elements, read from an array
// of type typ, and its rest.
func (g *gen) declareArrayParts(p *ast.ArrayPattern, typ, restType valType, seen map[string]bool) (int, error) {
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
	switch rest := p.RestPattern.(type) {
	case nil, *ast.WildcardPattern:
		return total, nil
	case *ast.Identifier:
		added, err := g.declareName(rest.Name, restType, rest, seen)
		return total + added, err
	default:
		return 0, g.fail(p, "unsupported rest pattern type")
	}
}

func (g *gen) declareFields(fields []structBind, seen map[string]bool) (int, error) {
	total := 0
	for _, field := range fields {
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

// destructureUse says what a pattern assignment leaves on the stack.
type destructureUse int

const (
	destructureStatement destructureUse = iota // nothing
	destructureValue                           // the assigned value
	destructureCondition                       // whether it matched and is truthy
)

func (g *gen) emitDestructure(expr *ast.AssignmentExpression, asValue bool) error {
	if asValue {
		return g.emitDestructureAs(expr, destructureValue)
	}
	return g.emitDestructureAs(expr, destructureStatement)
}

func (g *gen) emitDestructureAs(expr *ast.AssignmentExpression, use destructureUse) error {
	previousExpected := g.dynamicGenericExpected
	defer func() { g.dynamicGenericExpected = previousExpected }()
	if pattern, ok := expr.Left.(*ast.TypedPattern); ok {
		if typ, err := g.testedType(pattern.TypeAnnotation); err == nil {
			g.dynamicGenericExpected = &typ
		}
	}
	pattern, fits := g.destructuredPattern(expr)
	if pattern == nil {
		return g.fail(expr, "assignment pattern is missing")
	}
	subject, ok := g.patternSubjects[expr]
	if !ok {
		return g.fail(expr, "missing pattern subject")
	}
	restoreArray := g.emptyArrayTarget(expr, pattern)
	var got valType
	var err error
	var flow *matchFlow
	if !fits && subject.typ.kind != kindFieldValue {
		flow = g.conditionFlow(expr, pattern, subject.typ, use)
	}
	if subject.typ.kind == kindFieldValue && g.directDynamicResult(expr.Right) {
		got, err = g.emitExpectedRaw(expr.Right, fieldValueType())
	} else if fits {
		if got, err = g.emitExpected(expr.Right, subject.typ); err == nil {
			err, got = g.coerce(got, subject.typ, expr.Right), subject.typ
		}
	} else if flow != nil {
		var taken bool
		if taken, err = g.enterFlow(flow, expr.Right, subject.typ); !taken {
			flow = nil
		}
		got = subject.typ
	} else {
		got, err = g.emitExpr(expr.Right)
	}
	restoreArray()
	g.dynamicGenericExpected = previousExpected
	if err != nil {
		return err
	}
	if !got.same(subject.typ) {
		return g.fail(expr.Right, "pattern expects %s", subject.typ.String())
	}
	if flow == nil {
		g.store(subject.slot, subject.typ)
		g.initializeTypedAssertion(expr)
		g.initializePatternBindings(expr)
	}
	prefix := append([]vinfo(nil), g.a.stack...)
	miss, done := g.fresh("pmiss"), g.fresh("pend")
	g.patternDoomed = false
	var staged error
	if flow != nil {
		staged = g.stageCondition(flow, expr, pattern.(*ast.TypedPattern), miss)
	} else if typed, simple := pattern.(*ast.TypedPattern); simple && !compositePattern(typed.Pattern) && subject.typ.kind == kindFieldValue && !typed.Tests {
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
	base := append([]vinfo(nil), g.a.locals...)
	joined := append([]vinfo(nil), prefix...)
	doomed := g.patternDoomed
	if !doomed {
		if err := g.commitPattern(pattern, subject); err != nil {
			return err
		}
		if use != destructureStatement {
			assigned := g.assignedPatternValue(expr)
			g.load(assigned.slot, assigned.typ)
			if use == destructureCondition {
				g.truthy(assigned.typ)
			}
		}
		g.a.gotoLabel(done)
	}
	switch use {
	case destructureValue:
		joined = append(joined, g.assignedPatternValue(expr).typ.vinfo())
	case destructureCondition:
		joined = append(joined, boolType().vinfo())
	}
	g.a.setStack(prefix)
	g.a.locals = append([]vinfo(nil), base...)
	g.a.label(miss)
	switch {
	case g.checkedPatternAssignment(expr) && !doomed:
		emitStateThrow(g.a, "a pattern known to match failed")
	case use == destructureCondition:
		g.a.iconst(0)
	default:
		if err := g.emitAssignmentMismatch(pattern, subject); err != nil {
			return err
		}
	}
	g.a.setStack(joined)
	g.a.locals = base
	g.a.label(done)
	return nil
}

// emitAssignmentMismatch raises the error of a failed declaration or
// assignment (spec 5.3).
func (g *gen) emitAssignmentMismatch(pattern ast.Pattern, subject binding) error {
	if typed, ok := pattern.(*ast.TypedPattern); ok && !compositePattern(typed.Pattern) {
		return g.emitTypedMatchError(g.typedConversions[typed].typ, subject)
	}
	return g.emitPatternMatchError(ast.PatternShape(pattern), subject)
}

func (g *gen) stagePattern(pat ast.Pattern, src binding, miss string) error {
	if g.patternAssignments != nil && g.patternAssignments.impossible[pat] {
		g.patternDoomed = true
		g.a.gotoLabel(miss)
		return nil
	}
	switch p := pat.(type) {
	case *ast.TypedPattern:
		if plan := g.typedWholes[p]; plan != nil {
			return g.stageTypedWhole(p, plan, src, miss)
		}
		if err := g.emitPattern(p, src, miss); err != nil {
			return err
		}
		if stored := g.typedStorePatterns[p]; stored != nil {
			return g.emitPattern(stored, g.patBind[p.Pattern.(*ast.Identifier)], miss)
		}
		return nil
	case *ast.StructPattern:
		if _, matched := g.matchedPatterns[p]; matched {
			return g.emitPattern(p, src, miss)
		}
		if plan := g.unionFields[p]; plan != nil {
			return g.stageUnionFields(p, plan, src, miss)
		}
		src, err := g.stageNarrowedSubject(p, src, miss)
		if err != nil {
			return err
		}
		return g.stageStruct(p, src, miss)
	case *ast.ArrayPattern:
		if _, matched := g.matchedPatterns[p]; matched {
			return g.emitPattern(p, src, miss)
		}
		if plan := g.arrayMembers[p]; plan != nil {
			return g.stageArrayMembers(p, plan, src, miss)
		}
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
	return g.stageFields(fields, g.structFieldLoader(layout, src), miss)
}

// structFieldLoader pushes a field of the struct src holds.
func (g *gen) structFieldLoader(layout *structLayout, src binding) func(structBind) {
	return func(field structBind) {
		g.load(src.slot, src.typ)
		g.getStructField(layout.className, field.jvm, field.typ)
	}
}

func (g *gen) stageFields(fields []structBind, load func(structBind), miss string) error {
	for _, field := range fields {
		if field.fail {
			g.patternDoomed = true
			g.a.gotoLabel(miss)
			return nil
		}
		if field.check {
			load(field)
			if err := g.emitNarrowTest(field.typ, field.narrow, miss); err != nil {
				return err
			}
		}
		if field.lit != nil {
			if err := g.stageLiteral(field.lit, field.typ, miss, func() { load(field) }); err != nil {
				return err
			}
			if g.patternDoomed {
				return nil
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
		load(field)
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
		if plan := g.typedWholes[p]; plan != nil {
			return g.commitPattern(p.Pattern, plan.whole)
		}
		return g.commitTypedAssertion(p)
	case *ast.StructPattern:
		if names, matched := g.matchedPatterns[p]; matched {
			return g.commitMatched(names)
		}
		if plan := g.unionFields[p]; plan != nil {
			return g.commitUnionFields(plan)
		}
		return g.commitStruct(p, g.narrowedSubject(p, src))
	case *ast.ArrayPattern:
		if names, matched := g.matchedPatterns[p]; matched {
			return g.commitMatched(names)
		}
		if plan := g.arrayMembers[p]; plan != nil {
			return g.commitArrayMembers(p, plan)
		}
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
	return g.commitFields(fields, g.structFieldLoader(layout, src))
}

func (g *gen) commitFields(fields []structBind, load func(structBind)) error {
	for _, field := range fields {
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
			load(field)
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
		load(field)
		if err := g.storePatternBinding(field.typ, b, field.at); err != nil {
			return err
		}
	}
	return nil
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

func (g *gen) canNarrow(expect, annotated valType) bool {
	if expect.kind == kindFieldValue && primitivePatternType(annotated) {
		return true
	}
	if expect.kind == kindUnion && g.variantTag(expect, annotated) >= 0 {
		return true
	}
	if (expect.kind == kindOption || expect.kind == kindResult) && expect.elem != nil && (annotated.same(*expect.elem) || g.outcomeOfUnion(expect) && g.canNarrow(*expect.elem, annotated)) {
		return true
	}
	return expect.kind == kindInterface && typeImplementsClass(g.regionEvidence(annotated, expect), expect.class, g.structs)
}

// outcomeOfUnion reports `?U` or `!U` of a union U, whose members a pattern
// names directly.
func (g *gen) outcomeOfUnion(typ valType) bool {
	return (typ.kind == kindOption || typ.kind == kindResult) && typ.elem != nil && typ.elem.kind == kindUnion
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
	if g.outcomeOfUnion(expect) && !annotated.same(*expect.elem) {
		payload := g.fresh("narrow_payload")
		g.a.dup()
		g.a.getfield(outcomeClass, "ok", "Z")
		g.a.ifBranch(0x9a, payload)
		below := append([]vinfo(nil), g.a.stack...)
		g.a.popCat1()
		g.a.gotoLabel(miss)
		g.a.setStack(below)
		g.a.label(payload)
		g.a.getfield(outcomeClass, "value", "Ljava/lang/Object;")
		g.unbox(*expect.elem)
		return g.emitNarrowTest(*expect.elem, annotated, miss)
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
		if g.outcomeOfUnion(expect) && !annotated.same(*expect.elem) {
			g.unbox(*expect.elem)
			return g.emitNarrowValue(*expect.elem, annotated)
		}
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
