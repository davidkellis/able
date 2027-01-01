package graal

import (
	"errors"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

// checkUnusedError refuses a statement of run-time code that drops a possible
// error (spec 11.2.5); the checker does it for static code.
func (g *gen) checkUnusedError(expr ast.Expression) error {
	if !g.inDynamicRealm() || g.fn.subst != nil || g.indexFailures[expr] {
		return nil
	}
	switch e := expr.(type) {
	case *ast.AssignmentExpression, *ast.BlockExpression, *ast.IfExpression, *ast.MatchExpression:
		return nil // an assignment raises its own; the others are looked at from inside
	case *ast.RescueExpression, *ast.EnsureExpression:
		if typechecker.EndsInAssignment(expr) {
			return nil
		}
	case *ast.PropagationExpression:
		if g.certainError(e.Expression) {
			return nil // it always returns
		}
	case *ast.UnwrapExpression:
		if g.certainError(e.Expression) {
			return nil
		}
	}
	wait := ""
	if object, form := typechecker.TaskWait(expr); object != nil {
		if held, err := g.inferType(object); err == nil && held.kind == kindFuture {
			wait = form
		}
	}
	typ := g.uncontextedType(expr, valType{kind: kindNever})
	if _, failure := g.outcomeFailures(typ); !failure || wait == "" && typ.kind != kindResult && hasOpenOutcome(typ) {
		return nil
	}
	// The definition fails; this is no operation that raises when it is evaluated.
	return errors.New(g.fail(expr, "%s", typechecker.UnusedErrorMessage(typ.String(), wait)).Error())
}

func (g *gen) certainError(expr ast.Expression) bool {
	typ, err := g.inferType(expr)
	return err == nil && typ.kind != kindOption && typ.kind != kindResult && (typ.kind != kindUnion || valueError(typ, g.structs)) && isError(typ, g.structs)
}
