package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// A completed store dominates subsequent pure reads at the identical index.
// Restrict index expressions to immutable, uncaptured primitive parameters;
// other writes/control effects invalidate the fact. The original store still
// performs full bounds/error checks before a read can reuse its RHS value.
func (g *gen) planScalarForwards(state *scalarArrayState) {
	readonly := map[string]bool{}
	for name, bound := range g.bindings {
		_, captured := g.cellSlot(bound.slot)
		if !captured && bound.slot >= 0 && bound.slot < g.paramSlots && bound.typ.kind == kindLong {
			readonly[name] = true
		}
	}
	deferred := false
	walkScalarArrayAST(g.fn.fn.Body, nil, false, func(node ast.Node, _ ast.Node, _ bool) {
		switch n := node.(type) {
		case *ast.LambdaExpression, *ast.SpawnExpression, *ast.PlaceholderExpression, *ast.FunctionDefinition:
			deferred = true
		case *ast.AssignmentExpression:
			if pattern, ok := n.Left.(ast.Pattern); ok {
				walkScalarArrayAST(pattern, nil, false, func(child ast.Node, _ ast.Node, _ bool) {
					if id, ok := child.(*ast.Identifier); ok {
						delete(readonly, id.Name)
					}
				})
			}
		}
	})
	if deferred {
		return
	}
	type fact struct {
		array *scalarArray
		key   string
		value binding
	}
	var latest *fact
	state.forwards = map[*ast.IndexExpression]binding{}
	for _, statement := range g.fn.fn.Body.Body {
		if assign, ok := statement.(*ast.AssignmentExpression); ok {
			latest = nil
			if target, ok := assign.Left.(*ast.IndexExpression); ok && assign.Operator == ast.AssignmentAssign {
				if site, ok := state.indexes[target]; ok && site.write && len(site.array.byteSizes) == 0 {
					if key, ok := g.scalarIndexKey(target.Index, readonly); ok {
						latest = &fact{site.array, key, site.value}
					}
				}
			}
			continue
		}
		if latest == nil {
			continue
		}
		var reads []*ast.IndexExpression
		pure := true
		walkScalarArrayAST(statement, nil, false, func(node ast.Node, _ ast.Node, _ bool) {
			switch n := node.(type) {
			case *ast.IndexExpression:
				if site, ok := state.indexes[n]; !ok || site.write {
					pure = false
				} else {
					reads = append(reads, n)
				}
			case *ast.Identifier, *ast.IntegerLiteral, *ast.FloatLiteral, *ast.BooleanLiteral, *ast.StringLiteral, *ast.NilLiteral, *ast.UnaryExpression, *ast.BinaryExpression, *ast.BlockExpression, *ast.IfExpression, *ast.ElseIfClause, *ast.ReturnStatement:
			default:
				pure = false
			}
		})
		if !pure {
			latest = nil
			continue
		}
		for _, read := range reads {
			site := state.indexes[read]
			if key, ok := g.scalarIndexKey(read.Index, readonly); ok && site.array == latest.array && key == latest.key {
				state.forwards[read] = latest.value
			}
		}
	}
}

func (g *gen) scalarIndexKey(expr ast.Expression, readonly map[string]bool) (string, bool) {
	switch n := expr.(type) {
	case *ast.Identifier:
		if !readonly[n.Name] {
			return "", false
		}
		bound, ok := g.lookupBinding(n.Name)
		if !ok {
			return "", false
		}
		return fmt.Sprintf("p%d:%s", bound.slot, typeIdentity(bound.typ)), true
	case *ast.IntegerLiteral:
		if n.Value == nil {
			return "", false
		}
		suffix := ""
		if n.IntegerType != nil {
			suffix = string(*n.IntegerType)
		}
		return n.Value.String() + "_" + suffix, true
	case *ast.UnaryExpression:
		if n.Operator != ast.UnaryOperatorNegate && n.Operator != ast.UnaryOperatorBitNot {
			return "", false
		}
		key, ok := g.scalarIndexKey(n.Operand, readonly)
		return string(n.Operator) + "(" + key + ")", ok
	case *ast.BinaryExpression:
		if !arithmetic(n.Operator) {
			return "", false
		}
		left, ok := g.scalarIndexKey(n.Left, readonly)
		if !ok {
			return "", false
		}
		right, ok := g.scalarIndexKey(n.Right, readonly)
		return "(" + left + n.Operator + right + ")", ok
	}
	return "", false
}
