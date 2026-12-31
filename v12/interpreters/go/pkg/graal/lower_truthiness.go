package graal

import "able/interpreter-go/pkg/ast"

const truthClass = "able/prog/Truth"

func (g *gen) knownTruth(typ valType) (bool, bool) {
	switch typ.kind {
	case kindFieldValue, kindBool, kindOption, kindResult, kindUnion:
		return false, false
	case kindNil:
		return false, true
	case kindInterface:
		return true, typ.class == errorClass
	default:
		return true, true
	}
}

func (g *gen) expressionTruth(expr ast.Expression, typ valType) (bool, bool) {
	if literal, ok := expr.(*ast.BooleanLiteral); ok {
		return literal.Value, true
	}
	return g.knownTruth(typ)
}

func (g *gen) truthy(typ valType) {
	if typ.kind == kindBool {
		return
	}
	if truth, known := g.knownTruth(typ); known {
		g.discard(typ)
		if truth {
			g.a.iconst(1)
		} else {
			g.a.iconst(0)
		}
		return
	}
	switch typ.kind {
	case kindFieldValue:
		g.a.invoke(0xb6, fieldValueClass, "valueView", "()"+fieldValueType().descriptor(), true)
		g.a.getfield(fieldValueClass, "truth", "Z")
	case kindOption, kindResult:
		g.truthyOutcome(typ)
	case kindUnion:
		g.truthyUnion(typ)
	default:
		g.a.invoke(0xb8, truthClass, "of", "(Ljava/lang/Object;)Z", false)
	}
}

func (g *gen) emitCondition(expr ast.Expression) error {
	defer g.withoutValueContext()()
	if call, ok := expr.(*ast.FunctionCall); ok {
		if _, found, err := g.emitDynScalarCall(call, "truth"); found || err != nil {
			return err
		}
	}
	assignment, _ := expr.(*ast.AssignmentExpression)
	if assignment != nil {
		if _, planned := g.patternSubjects[assignment]; planned {
			return g.emitDestructureAs(assignment, destructureCondition)
		}
	}
	previous := g.conditionAssignment
	g.conditionAssignment = assignment
	defer func() { g.conditionAssignment = previous }()
	typ, err := g.emitExpr(expr)
	if err == nil {
		err = g.emitTruthValue(typ, expr)
	}
	return err
}

func (g *gen) emitTruthValue(typ valType, at ast.Node) error {
	value, err := g.emitBooleanValueView(typ, at)
	if err == nil {
		g.truthy(value)
	}
	return err
}

func (g *gen) emitBooleanValueView(typ valType, at ast.Node) (valType, error) {
	for {
		view, err := g.emitFutureValueView(typ, at)
		if err != nil {
			return valType{}, err
		}
		if view.same(typ) {
			return typ, nil
		}
		typ = view
	}
}

func (g *gen) booleanOperandType(expr ast.Expression) (valType, error) {
	typ, err := g.inferType(expr)
	for err == nil {
		view, viewErr := g.futureValueViewType(typ)
		if viewErr != nil || view.same(typ) {
			return view, viewErr
		}
		typ = view
	}
	return typ, err
}

func (g *gen) emitBooleanOperand(expr ast.Expression) (valType, error) {
	typ, err := g.emitExpr(expr)
	if err != nil {
		return valType{}, err
	}
	return g.emitBooleanValueView(typ, expr)
}

func emitTruthClass() ([]byte, error) {
	pool := newConstPool()
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: "java/lang/Object"})
	a.aload(0)
	a.ifNull("false")
	a.aload(0)
	a.instanceof("java/lang/Boolean")
	a.ifBranch(0x99, "outcome")
	a.aload(0)
	a.checkcast("java/lang/Boolean")
	a.invoke(0xb6, "java/lang/Boolean", "booleanValue", "()Z", true)
	a.ireturn()
	a.label("outcome")
	a.aload(0)
	a.instanceof(outcomeClass)
	a.ifBranch(0x99, "leaf")
	a.aload(0)
	a.checkcast(outcomeClass)
	a.getfield(outcomeClass, "ok", "Z")
	a.ifBranch(0x99, "failure")
	a.aload(0)
	a.checkcast(outcomeClass)
	a.getfield(outcomeClass, "value", "Ljava/lang/Object;")
	a.invoke(0xb8, truthClass, "of", "(Ljava/lang/Object;)Z", false)
	a.ireturn()
	a.label("failure") // nil, or an error, which is truthy
	a.aload(0)
	a.checkcast(outcomeClass)
	a.getfield(outcomeClass, "error", "Ljava/lang/Object;")
	a.ifNull("false")
	a.iconst(1)
	a.ireturn()
	a.label("leaf")
	a.aload(0)
	a.instanceof(fieldValueClass)
	a.ifBranch(0x99, "true")
	a.aload(0)
	a.checkcast(fieldValueClass)
	a.getfield(fieldValueClass, "truth", "Z")
	a.ireturn()
	a.label("true")
	a.iconst(1)
	a.ireturn()
	a.label("false")
	a.iconst(0)
	a.ireturn()
	method, err := a.finish(0x0009, "of", "(Ljava/lang/Object;)Z")
	if err != nil {
		return nil, err
	}
	return (&classImage{name: truthClass, super: "java/lang/Object", pool: pool, methods: []methodInfo{method}}).bytes(), nil
}

// Outcome carriers are representation only: an absent value is nil, or an error,
// which is truthy; a present one has its own truth. An option of an always-true
// payload needs only ok.
func (g *gen) truthyOutcome(value valType) {
	failed := value.kind == kindResult
	if truth, known := g.knownTruth(*value.elem); known && truth == failed {
		g.discard(value)
		g.a.iconst(boolInt(failed))
		return
	} else if known && !failed {
		g.a.getfield(outcomeClass, "ok", "Z")
		return
	}
	prefix := append([]vinfo(nil), g.a.stack[:len(g.a.stack)-1]...)
	absent, done := g.fresh("truth_absent"), g.fresh("truth_done")
	g.a.dup()
	g.a.getfield(outcomeClass, "ok", "Z")
	g.a.ifBranch(0x99, absent)
	g.a.getfield(outcomeClass, "value", "Ljava/lang/Object;")
	g.unbox(*value.elem)
	g.truthy(*value.elem)
	g.a.gotoLabel(done)
	g.a.setStack(append(append([]vinfo(nil), prefix...), value.vinfo()))
	g.a.label(absent)
	g.a.popCat1()
	g.a.iconst(boolInt(failed))
	g.a.setStack(append(prefix, boolType().vinfo()))
	g.a.label(done)
}
