package interpreter

import (
	"sync"

	"able/interpreter-go/pkg/ast"
)

// designationReturnCasts marks the casts that wrap return positions written
// in designation regions. Such a cast performs only a designated upcast to
// the declared return type (§10.3.5) and otherwise leaves the value to the
// ordinary return coercion.
var designationReturnCasts sync.Map

func isDesignationReturnCast(node ast.Node) bool {
	if node == nil {
		return false
	}
	_, marked := designationReturnCasts.Load(node)
	return marked
}

// markDesignatedReturns wraps the return positions of functions with a
// declared nominal return type whose returned expressions lie in a region.
func (r designationRegions) markDesignatedReturns(module *ast.Module) {
	ast.Walk(module, func(node ast.Node) bool {
		switch fn := node.(type) {
		case *ast.FunctionDefinition:
			if fn.Body != nil && designationReturnType(fn.ReturnType) {
				r.wrapReturns(fn.Body, fn.ReturnType)
				r.wrapTail(fn.Body, fn.ReturnType)
			}
		case *ast.LambdaExpression:
			if fn.Body != nil && designationReturnType(fn.ReturnType) {
				r.wrapReturns(fn.Body, fn.ReturnType)
				if block, ok := fn.Body.(*ast.BlockExpression); ok {
					r.wrapTail(block, fn.ReturnType)
				} else if cast := r.returnCast(fn.Body, fn.ReturnType); cast != nil {
					fn.Body = cast
				}
			}
		}
		return true
	})
}

func designationReturnType(typ ast.TypeExpression) bool {
	switch typ.(type) {
	case *ast.SimpleTypeExpression, *ast.GenericTypeExpression:
		return true
	}
	return false
}

func (r designationRegions) wrapTail(body *ast.BlockExpression, target ast.TypeExpression) {
	if body == nil || len(body.Body) == 0 {
		return
	}
	last := len(body.Body) - 1
	expr, ok := body.Body[last].(ast.Expression)
	if !ok {
		return
	}
	if cast := r.returnCast(expr, target); cast != nil {
		body.Body[last] = cast
	}
}

func (r designationRegions) wrapReturns(root ast.Node, target ast.TypeExpression) {
	ast.Walk(root, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FunctionDefinition, *ast.LambdaExpression:
			return node == root
		case *ast.ReturnStatement:
			if n.Argument != nil {
				if cast := r.returnCast(n.Argument, target); cast != nil {
					n.Argument = cast
				}
			}
			return false
		}
		return true
	})
}

func (r designationRegions) returnCast(expr ast.Expression, target ast.TypeExpression) *ast.TypeCastExpression {
	scope := r[expr]
	if scope == nil || isDesignationReturnCast(expr) {
		return nil
	}
	cast := ast.NewTypeCastExpression(expr, target)
	ast.SetSpan(cast, expr.Span())
	r[cast] = scope
	designationReturnCasts.Store(cast, struct{}{})
	return cast
}
