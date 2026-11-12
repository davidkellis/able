package graal

import "able/interpreter-go/pkg/ast"

// Incoming captures and mutable captured locals may change outside this
// sequence. Stable read-only captures keep their existing refinement.
func (g *gen) initNonNilFacts(body *ast.BlockExpression) {
	g.nonNilReads = nil
	g.unstableCaptures = map[string]bool{}
	for _, name := range g.fn.captureNames {
		g.unstableCaptures[name] = true
	}
	writes := g.reassignedBindings(body)
	noteCapture := func(name string) {
		if writes[name] {
			g.unstableCaptures[name] = true
		}
	}
	for _, body := range factBodies(body) {
		for _, lambda := range directLambdas(body) {
			for _, name := range lambdaFree(lambda) {
				noteCapture(name)
			}
		}
		for _, name := range append(placeholderFrees(body), spawnFrees(body)...) {
			noteCapture(name)
		}
		for _, literal := range directGenerators(body) {
			for _, name := range lambdaFree(generatorLambda(literal, valType{kind: kindIter, class: "able/prog/GeneratorInference"})) {
				noteCapture(name)
			}
		}
	}
}

func (g *gen) refinedReadType(name string, bound binding) valType {
	if bound.slot >= 0 && g.nonNilReads[name] && !g.unstableCaptures[name] && bound.typ.kind == kindOption && bound.typ.elem != nil {
		return *bound.typ.elem
	}
	return bound.typ
}

func (g *gen) noteNonNilCondition(condition ast.Expression, truth bool) {
	g.forgetWrittenFacts(condition, false)
	if id, ok := condition.(*ast.Identifier); ok && truth {
		g.nonNilReads[id.Name] = true
		return
	}
	if unary, ok := condition.(*ast.UnaryExpression); ok && unary.Operator == ast.UnaryOperatorNot {
		g.noteNonNilCondition(unary.Operand, !truth)
		return
	}
	comparison, ok := condition.(*ast.BinaryExpression)
	if !ok || comparison.Operator != "==" && comparison.Operator != "!=" {
		return
	}
	id, named := comparison.Left.(*ast.Identifier)
	_, nilValue := comparison.Right.(*ast.NilLiteral)
	if !named || !nilValue {
		id, named = comparison.Right.(*ast.Identifier)
		_, nilValue = comparison.Left.(*ast.NilLiteral)
	}
	if !named || !nilValue {
		return
	}
	if truth == (comparison.Operator == "!=") {
		g.nonNilReads[id.Name] = true
	} else {
		delete(g.nonNilReads, id.Name)
	}
}

// Conditions of earlier arms are false; a selected arm's own condition is true.
func (g *gen) enterIfFacts(expression *ast.IfExpression, arm int, body bool) func() {
	previous := g.nonNilReads
	g.nonNilReads = make(map[string]bool, len(previous)+1)
	for name, known := range previous {
		g.nonNilReads[name] = known
	}
	conditions := []ast.Expression{expression.IfCondition}
	for _, clause := range expression.ElseIfClauses {
		conditions = append(conditions, clause.Condition)
	}
	for i, condition := range conditions {
		if i < arm {
			g.noteNonNilCondition(condition, false)
		} else if i == arm && body {
			g.noteNonNilCondition(condition, true)
		}
	}
	return func() { g.nonNilReads = previous }
}

func (g *gen) scanIfArm(expression *ast.IfExpression, arm int, block *ast.BlockExpression) error {
	defer g.enterIfFacts(expression, arm, true)()
	if block == nil {
		return nil
	}
	return g.scanStmts(block.Body)
}

func (g *gen) ifArmType(expression *ast.IfExpression, arm int, block *ast.BlockExpression) (valType, error) {
	defer g.enterIfFacts(expression, arm, true)()
	return g.blockValueType(block)
}
