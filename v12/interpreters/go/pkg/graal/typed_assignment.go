package graal

import "able/interpreter-go/pkg/ast"

// A refutable annotation uses the same staged bindings as a match arm. The
// destination is written only after the complete assertion has succeeded.
func (g *gen) scanTypedAssertion(expr *ast.AssignmentExpression, typed *ast.TypedPattern, subject, declared valType) error {
	id := typed.Pattern.(*ast.Identifier)
	g.typedConversions[typed] = g.allocSlot(declared)
	if _, exists := g.lookupBinding(id.Name); !exists {
		bound := binding{slot: g.nextSlot, typ: declared}
		g.nextSlot += declared.slots()
		g.bindings[id.Name] = bound
		g.undefinedSlots[bound.slot] = id.Name
		g.patBind[typed] = bound
	}
	g.patternSubjects[expr] = g.allocSlot(subject)
	g.patBind[id] = g.allocSlot(declared)
	if bound, ok := g.lookupBinding(id.Name); ok && !bound.typ.same(declared) {
		if !g.assignable(declared, bound.typ) {
			return g.fail(typed, "annotation is incompatible with declared binding type")
		}
		annotation, available := resolvedTypeExpression(bound.typ)
		if !available {
			annotation, available = typeExprOf(bound.typ)
		}
		if !available {
			return g.fail(typed, "assignment destination type is not available")
		}
		value := ast.NewIdentifier("$assignmentStored")
		stored := ast.NewTypedPattern(value, annotation)
		g.typedConversions[stored] = g.allocSlot(bound.typ)
		g.patBind[value] = g.allocSlot(bound.typ)
		g.typedStorePatterns[typed] = stored
	}
	return g.scanExpr(expr.Right)
}

// declareConverted plans a typed name or discard inside a destructuring
// pattern whose annotation converts or tests the value it receives. Staging
// uses the match machinery; the name is written only once the whole pattern
// has matched.
func (g *gen) declareConverted(typed *ast.TypedPattern, declared valType, seen map[string]bool) (int, error) {
	g.typedConversions[typed] = g.allocSlot(declared)
	switch id := typed.Pattern.(type) {
	case *ast.WildcardPattern, *ast.LiteralPattern:
		return 0, nil
	case *ast.Identifier:
		if id.Name == "" || id.Name == "_" {
			return 0, nil
		}
		g.patBind[id] = g.allocSlot(declared)
		return g.declareName(id.Name, declared, id, seen)
	}
	return 0, g.fail(typed, "this pattern is not lowered yet")
}

func (g *gen) initializeTypedAssertion(expr *ast.AssignmentExpression) {
	pattern, ok := expr.Left.(*ast.TypedPattern)
	if !ok {
		return
	}
	bound, introduced := g.patBind[pattern]
	if !introduced {
		return
	}
	// Re-entering the declaration (for example in a loop) creates a new
	// lexical cell. Escaped closures retain the preceding iteration's cell.
	g.freshHandlerCell(bound)
	cell, _ := g.cellSlot(bound.slot)
	g.a.aload(cell)
	g.a.ldcString("Undefined variable '" + sourceVariableName(g.undefinedSlots[bound.slot]) + "'")
	g.a.putfield(cellClass(bound.typ), "undefined", "Ljava/lang/String;")
}

func (g *gen) commitTypedAssertion(pattern *ast.TypedPattern) error {
	id, ok := pattern.Pattern.(*ast.Identifier)
	if !ok || id.Name == "_" {
		return nil // a discard only tests the value
	}
	staged, ok := g.patBind[id]
	if !ok {
		return g.fail(pattern, "missing typed assignment value")
	}
	if stored := g.typedStorePatterns[pattern]; stored != nil {
		staged = g.patBind[stored.Pattern.(*ast.Identifier)]
	}
	bound, ok := g.lookupBinding(id.Name)
	if !ok {
		return g.fail(pattern, "unknown name %s", id.Name)
	}
	g.load(staged.slot, staged.typ)
	return g.storePatternBinding(staged.typ, bound, pattern)
}

// A simple typed assignment supplies a required value context. The shared
// converter accepts handle alternatives first, then observes Future layers;
// raised task failures escape instead of becoming a failed type pattern.
func (g *gen) stageOpenTypedAssignment(pattern *ast.TypedPattern, source binding, miss string) error {
	converted := g.typedConversions[pattern]
	g.load(source.slot, source.typ)
	if err := g.emitAssignmentConversion(converted.typ); err != nil {
		return err
	}
	base := append([]vinfo(nil), g.a.stack[:len(g.a.stack)-1]...)
	present := g.fresh("typed_assignment_converted")
	g.a.dup()
	g.a.getfield(outcomeClass, "ok", "Z")
	g.a.ifBranch(0x9a, present)
	g.a.popCat1()
	g.a.gotoLabel(miss)
	g.a.setStack(append(base, outcomeType(kindResult, converted.typ).vinfo()))
	g.a.label(present)
	g.a.getfield(outcomeClass, "value", "Ljava/lang/Object;")
	g.unbox(converted.typ)
	g.store(converted.slot, converted.typ)
	return g.emitPatternOn(pattern.Pattern, converted.typ, miss, func() { g.load(converted.slot, converted.typ) })
}

func (g *gen) patternAssignmentType(expr *ast.AssignmentExpression) (valType, error) {
	subject := g.patternSubjects[expr]
	if typed, ok := expr.Left.(*ast.TypedPattern); ok {
		if id, ok := typed.Pattern.(*ast.Identifier); ok {
			subject, _ = g.lookupBinding(id.Name)
		}
	}
	if g.patternAssignmentRaises(expr) || g.checkedPatternAssignment(expr) {
		return subject.typ, nil
	}
	failure := valType{kind: kindStruct, class: g.structs["PatternMismatchError"].className}
	return g.unionOf([]valType{subject.typ, failure})
}

func (g *gen) storePatternBinding(source valType, destination binding, at ast.Node) error {
	if err := g.coerce(source, destination.typ, at); err != nil {
		return err
	}
	g.store(destination.slot, destination.typ)
	return nil
}

// sourceVariableName drops the `$N` suffix of a renamed local version, so
// runtime messages name the variable as written.
func sourceVariableName(name string) string {
	for idx := 1; idx < len(name); idx++ {
		if name[idx] == '$' {
			return name[:idx]
		}
	}
	return name
}

// checkedPatternAssignment reports an assignment that cannot fail, whose value
// is therefore its right-hand side (spec 5.3): its pattern is irrefutable, or a
// declaration `else` matched it before it runs (5.4).
func (g *gen) checkedPatternAssignment(expr *ast.AssignmentExpression) bool {
	if g.patternAssignments != nil && g.patternAssignments.irrefutable[expr] {
		return true
	}
	pattern, _ := expr.Left.(ast.Pattern)
	return expr.PatternChecked && (g.patternAssignments == nil || !g.patternAssignments.impossible[pattern])
}

func (g *gen) patternAssignmentRaises(expr *ast.AssignmentExpression) bool {
	return g.inDynamicRealm() && expr != g.conditionAssignment
}
