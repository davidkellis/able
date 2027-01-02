package graal

import "able/interpreter-go/pkg/ast"

// typedDestructuring is a declaration or assignment whose whole target is a
// struct or array pattern with an annotation (`{ x }: Point := v`, spec 5.2.7).
type typedDestructuring struct {
	// probe tests the value against the annotation and keeps it in whole. It is
	// nil when the static type already fits: the value is then of that type.
	probe *ast.TypedPattern
	whole binding
}

func typedComposite(expr *ast.AssignmentExpression) (*ast.TypedPattern, bool) {
	typed, ok := expr.Left.(*ast.TypedPattern)
	return typed, ok && compositePattern(typed.Pattern)
}

func (g *gen) scanTypedDestructure(expr *ast.AssignmentExpression, typed *ast.TypedPattern) error {
	declared, err := g.testedType(typed.TypeAnnotation)
	declared = valueType(declared)
	if err != nil {
		return g.fail(typed, "%v", err)
	}
	previous, hinted := g.hint, g.hinted
	g.hint, g.hinted = declared, true
	typ, err := g.inferType(expr.Right)
	if err == nil {
		err = g.scanExpr(expr.Right)
	}
	g.hint, g.hinted = previous, hinted
	if err != nil {
		return err
	}
	if g.inDynamicRealm() && g.directDynamicResult(expr.Right) {
		typ = dynamicValueType()
	} else if g.assignable(typ, declared) {
		g.typedWholes[typed] = &typedDestructuring{}
		return g.scanDestructure(expr, typed.Pattern, declared)
	}
	whole := ast.NewIdentifier("$whole")
	probe := ast.NewTypedPattern(whole, typed.TypeAnnotation)
	probe.Tests = typed.Tests
	plan := &typedDestructuring{probe: probe, whole: g.allocSlot(declared)}
	g.typedConversions[probe], g.patBind[whole] = g.allocSlot(declared), plan.whole
	g.typedWholes[typed] = plan
	return g.scanDestructure(expr, typed, typ)
}

// typedWholeFacts is assignmentPatternFacts for a planned annotation.
func (g *gen) typedWholeFacts(typed *ast.TypedPattern, plan *typedDestructuring, subject valType) (impossible, refutable bool, err error) {
	if some, _ := g.typedPatternOverlap(subject, plan.whole.typ, typed.Tests); !some {
		return true, true, nil
	}
	impossible, _, err = g.assignmentPatternFacts(typed.Pattern, plan.whole.typ)
	return impossible, true, err
}

func (g *gen) stageTypedWhole(typed *ast.TypedPattern, plan *typedDestructuring, src binding, miss string) error {
	if err := g.emitPattern(plan.probe, src, miss); err != nil {
		return err
	}
	return g.stagePattern(typed.Pattern, plan.whole, miss)
}

// destructuredPattern is the pattern that takes the assigned value apart: an
// annotation that the value is known to fit has nothing left to test.
func (g *gen) destructuredPattern(expr *ast.AssignmentExpression) (pattern ast.Pattern, fits bool) {
	pattern, _ = expr.Left.(ast.Pattern)
	if typed, ok := typedComposite(expr); ok {
		if plan := g.typedWholes[typed]; plan != nil && plan.probe == nil {
			return typed.Pattern, true
		}
	}
	return pattern, false
}
