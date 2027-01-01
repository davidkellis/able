package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) indexReadMethod(expr *ast.IndexExpression) (*callableCandidate, valType, bool, error) {
	// What the element is expected to be says nothing about the container.
	defer g.withoutValueContext()()
	value, err := g.inferType(expr.Object)
	if err != nil {
		return nil, value, true, err
	}
	if value.kind == kindArray && value.elem != nil {
		return nil, value, false, nil
	}
	candidate, err := g.protocolMethod(value, "Index", "get", []ast.Expression{expr.Index}, expr)
	if err != nil {
		return nil, value, true, err
	}
	if candidate == nil {
		return nil, value, true, g.fail(expr, "indexing requires an applicable Index implementation%s", taskHint(value))
	}
	if candidate.ret.kind != kindResult || candidate.ret.elem == nil {
		return nil, value, true, g.fail(expr, "Index.get must return !Value")
	}
	return candidate, value, true, nil
}

func (g *gen) scanIndexRead(expr *ast.IndexExpression) error {
	if g.openIndexReceiver(expr) {
		return g.scanExpr(expr.Index)
	}
	if g.ownsPlaceholder(expr) {
		return g.scanExpr(expr.Index)
	}
	candidate, _, found, err := g.indexReadMethod(expr)
	if err != nil {
		return err
	}
	if !found {
		return g.scanExpr(expr.Index)
	}
	want := candidate.params[1]
	if err := g.noteExpectedLambda(expr.Index, want); err != nil {
		return err
	}
	saved, hinted := g.hint, g.hinted
	g.hint, g.hinted = want, true
	err = g.scanExpr(expr.Index)
	g.hint, g.hinted = saved, hinted
	return err
}

func (g *gen) indexExpectsCallable(expr ast.Expression) bool {
	index, ok := expr.(*ast.IndexExpression)
	if !ok || containsPlaceholder(index.Object) || !containsPlaceholder(index.Index) {
		return false
	}
	candidate, _, found, err := g.indexReadMethod(index)
	return err == nil && found && candidate.params[1].kind == kindFunc
}
