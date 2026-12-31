package graal

import "able/interpreter-go/pkg/ast"

// Only pure primitive bodies with a small, closed, acyclic call graph qualify.
// Captures, globals, unknown calls, context operations, and nominal dispatch
// reject the proof. Eager child-first execution cannot expose partial state.
func (g *gen) canInlineSpawn(root *fnSig) bool {
	return g.proveBoundedSpawn(root, false)
}

func (g *gen) canRunBoundedSpawn(root *fnSig) bool {
	return g.proveBoundedSpawn(root, true)
}

func (g *gen) proveBoundedSpawn(root *fnSig, contextHelpers bool, kernels ...map[*ast.FunctionCall]bool) bool {
	if len(replacedIn) != 0 {
		return false
	}
	active := map[*fnSig]bool{}
	costs := map[*fnSig]int{}
	var prove func(*fnSig) bool
	prove = func(fn *fnSig) bool {
		if cost, checked := costs[fn]; checked {
			return cost > 0
		}
		if fn == nil || fn.importedProducer != nil || fn.fn == nil || fn.fn.Body == nil || fn.extern != nil || active[fn] || fn.inferReturn {
			return false
		}
		primitive := func(typ valType) bool {
			return typ.numeric() || typ.character || typ.kind == kindBool || typ.kind == kindVoid || typ.kind == kindUnit
		}
		if !primitive(fn.ret) || fn.self.class != "" {
			return false
		}
		for _, typ := range fn.params {
			if !primitive(typ) {
				return false
			}
		}
		if len(fn.captureNames) != 0 || len(fn.captureTypes) != 0 {
			return false
		}
		functions := g.fns
		globals := activeGlobals
		if fn.home != nil {
			functions = fn.home.fnByName
			globals = fn.home.types.globals
		}
		active[fn] = true
		defer delete(active, fn)
		safe := true
		cost := 0
		var visit func(ast.Node) bool
		visit = func(node ast.Node) bool {
			if !safe {
				return false
			}
			if _, ok := node.(ast.TypeExpression); ok {
				return false
			}
			cost++
			if cost > schedulerQuantum {
				safe = false
				return false
			}
			switch n := node.(type) {
			case *ast.BlockExpression, *ast.AssignmentExpression, *ast.IntegerLiteral, *ast.FloatLiteral, *ast.BooleanLiteral, *ast.NilLiteral,
				*ast.UnaryExpression, *ast.BinaryExpression, *ast.TypeCastExpression, *ast.IfExpression, *ast.ElseIfClause, *ast.ReturnStatement, *ast.TypedPattern:
				return true
			case *ast.Identifier:
				if globals != nil {
					if field := globals.byID[n.Name]; field != nil {
						safe = false
					}
				}
				return true
			case *ast.FunctionCall:
				if fn == root && len(kernels) != 0 && kernels[0][n] {
					// The callable proof checked the native receiver and reserved
					// operation. Charge the skipped member/name nodes too.
					cost += 2
					if cost > schedulerQuantum {
						safe = false
						return false
					}
					ast.Walk(n.Callee.(*ast.MemberAccessExpression).Object, visit)
					for _, argument := range n.Arguments {
						ast.Walk(argument, visit)
					}
					return false
				}
				if isPrint(n) {
					safe = false
					return false
				}
				id, ok := n.Callee.(*ast.Identifier)
				if ok && contextHelpers && functions[id.Name] == nil && (globals == nil || globals.byID[id.Name] == nil) && len(n.Arguments) == 0 && len(n.TypeArguments) == 0 && (id.Name == "future_yield" || id.Name == "future_cancelled") {
					return false // Intrinsic; it cannot call source code or block.
				}
				if !ok || len(n.TypeArguments) != 0 || !prove(functions[id.Name]) {
					safe = false
					return false
				}
				// Charge each call, including repeated calls to the same callee.
				// A loop-free DAG can still expand to exponential execution.
				cost += costs[functions[id.Name]]
				if cost > schedulerQuantum {
					safe = false
					return false
				}
				return true
			default:
				safe = false
				return false
			}
		}
		ast.Walk(fn.fn.Body, visit)
		if safe {
			costs[fn] = cost
		} else {
			costs[fn] = 0
		}
		return safe
	}
	return prove(root)
}
