package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) scanTypedDecl(expr *ast.AssignmentExpression, typed *ast.TypedPattern) error {
	id, ok := typed.Pattern.(*ast.Identifier)
	if _, discard := typed.Pattern.(*ast.WildcardPattern); discard {
		id, ok = ast.ID("_"), true // `_: T` only tests the value (spec 5.2.7)
	}
	if compositePattern(typed.Pattern) {
		return g.scanTypedDestructure(expr, typed)
	}
	if !ok {
		return g.fail(expr, "declaration target must be a name")
	}
	declared, err := g.typeOf(typed.TypeAnnotation)
	declared = valueType(declared)
	if err != nil {
		return g.fail(expr, "%v", err)
	}
	if err := g.resolvePendingPatternBinding(id.Name, declared, expr.Operator); err != nil {
		return err
	}
	g.noteExpectedChannel(expr.Right, declared)
	if _, exists := g.bindings[id.Name]; exists {
		if expr.Operator == ast.AssignmentDeclare && !g.globalDeclaration(expr) {
			return g.fail(expr, "%s is already declared", sourceVariableName(id.Name))
		}
	}
	if err := g.noteExpectedLambda(expr.Right, declared); err != nil {
		return err
	}
	prev, had := g.hint, g.hinted
	_, iteratorContext := iteratorElement(declared)
	_, mapContext := expr.Right.(*ast.MapLiteral)
	if mapContext || declared.kind == kindNil || declared.kind == kindUnit || declared.kind == kindString || declared.kind == kindBool || declared.kind == kindLong || declared.kind == kindWide || declared.floating() || declared.kind == kindUnion || declared.kind == kindOption || declared.kind == kindResult || declared.kind == kindStruct || declared.kind == kindInterface || declared.kind == kindFunc || declared.kind == kindFuture || iteratorContext || (declared.kind == kindArray && declared.elem != nil) {
		g.hint = declared
		g.hinted = true
	}
	raw := g.rawFuture
	g.rawFuture = keepsFutureHandle(declared)
	leaveFutureContext := g.expectFutureValue(declared)
	typ, err := g.inferType(expr.Right)
	leaveFutureContext()
	g.rawFuture = raw
	g.hint, g.hinted = prev, had
	if err != nil {
		return err
	}
	if id.Name == "_" {
		if g.inDynamicRealm() && g.directDynamicResult(expr.Right) && !assignmentContainsVoid(declared) {
			typ = dynamicValueType()
		}
		g.patternSubjects[expr] = g.allocSlot(typ)
		g.typedConversions[typed] = g.allocSlot(declared)
		return g.scanExpr(expr.Right)
	}
	if g.inDynamicRealm() && g.directDynamicResult(expr.Right) && !assignmentContainsVoid(declared) {
		return g.scanTypedAssertion(expr, typed, dynamicValueType(), declared)
	}
	if existing, exists := g.lookupBinding(id.Name); exists && !existing.typ.same(declared) {
		return g.scanTypedAssertion(expr, typed, typ, declared)
	}
	if !g.assignable(typ, declared) {
		if !g.inDynamicRealm() && closedScalarType(typ) && closedScalarType(declared) {
			// Spec 5.2.8: no value of the static type can have the annotation's
			// type (`x: f32 := wide` with `wide: f64`); static code never defers
			// this to a run-time match.
			return g.fail(expr, "a value of type %s can never have type %s (spec 5.2.8)", scalarTypeName(typ), scalarTypeName(declared))
		}
		return g.scanTypedAssertion(expr, typed, typ, declared)
	}
	if _, exists := g.lookupBinding(id.Name); !exists {
		g.bindings[id.Name] = binding{slot: g.nextSlot, typ: declared}
		g.nextSlot += declared.slots()
	}
	g.hint, g.hinted = declared, true
	err = g.scanExpr(expr.Right)
	g.hint, g.hinted = prev, had
	return err
}

// closedScalarType is a primitive value type with no other runtime shape: a
// typed pattern on it either fits statically or can never match.
func closedScalarType(t valType) bool {
	if t.openValue {
		return false
	}
	switch t.kind {
	case kindLong, kindWide, kindFloat, kindDouble, kindBool, kindString:
		return true
	}
	return false
}

func scalarTypeName(t valType) string {
	switch {
	case t.character:
		return "char"
	case t.kind == kindBool:
		return "bool"
	case t.kind == kindString:
		return "String"
	}
	return t.String()
}
