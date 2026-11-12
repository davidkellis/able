package graal

import "able/interpreter-go/pkg/ast"

// A successful read keeps its selected String through propagation or a handler
// that cannot produce a replacement. Returning fallbacks use ordinary lengths.
func scalarTextIndex(expr ast.Expression) *ast.IndexExpression {
	switch value := expr.(type) {
	case *ast.IndexExpression:
		return value
	case *ast.PropagationExpression:
		return scalarTextIndex(value.Expression)
	case *ast.OrElseExpression:
		if value.Handler != nil && len(value.Handler.Body) > 0 {
			if _, raises := value.Handler.Body[len(value.Handler.Body)-1].(*ast.RaiseStatement); raises {
				return scalarTextIndex(value.Expression)
			}
		}
	}
	return nil
}

// Snapshot the RHS length before evaluating the destination key. Bounds Error
// writes never update element/length storage; failed RHS projections leave here
// before any size is consumed. No source expression is evaluated again.
func (g *gen) stageScalarTextSize(site scalarArrayIndex, value ast.Expression) error {
	if len(site.array.byteSizes) == 0 {
		return nil
	}
	if text, ok := value.(*ast.StringLiteral); ok {
		g.a.lconst(int64(len(text.Value)))
	} else {
		index := scalarTextIndex(value)
		source, found := g.scalarArrays.indexes[index]
		if !found || source.array != site.array {
			return g.fail(value, "missing proven scalar text source")
		}
		g.load(source.byteSize.slot, longType())
	}
	g.store(site.byteSize.slot, longType())
	return nil
}
