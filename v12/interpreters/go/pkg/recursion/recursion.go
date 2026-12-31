// Package recursion finds functions that can never return because every path
// through them calls them again (spec 7.4.5).
package recursion

import (
	"slices"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// Target gives the function that a call certainly reaches, or nil.
type Target func(call *ast.FunctionCall) *ast.FunctionDefinition

// Endless is a function that never returns: Cycle leads from it back to it,
// and Call is its first step.
type Endless struct {
	Function *ast.FunctionDefinition
	Call     *ast.FunctionCall
	Cycle    []*ast.FunctionDefinition
}

// Find reports one function of each cycle that has no way out, in the order of
// the declarations. It starts from the assumption that none returns and drops
// every function with a path on which it calls none of the others.
// written gives the call that an operator node stands for, or nil.
func Find(functions []*ast.FunctionDefinition, target Target, written func(ast.Node) *ast.FunctionCall) []Endless {
	endless := map[*ast.FunctionDefinition]bool{}
	for _, fn := range functions {
		if fn != nil && fn.Body != nil {
			endless[fn] = true
		}
	}
	calls := map[*ast.FunctionDefinition][]*ast.FunctionCall{}
	for changed := true; changed; {
		changed = false
		for _, fn := range functions {
			if !endless[fn] {
				continue
			}
			p := &paths{endless: endless, target: target, written: written}
			if p.eval(fn.Body) || p.left {
				delete(endless, fn)
				changed = true
			}
			calls[fn] = p.calls
		}
	}
	var found []Endless
	reported := map[*ast.FunctionDefinition]bool{}
	for _, fn := range functions {
		if !endless[fn] || reported[fn] {
			continue
		}
		reached, cycle := map[*ast.FunctionDefinition][]*ast.FunctionDefinition{}, []*ast.FunctionDefinition(nil)
		queue := []*ast.FunctionDefinition{fn}
		for len(queue) > 0 {
			next := queue[0]
			queue = queue[1:]
			for _, call := range calls[next] {
				callee, way := target(call), append(slices.Clone(reached[next]), next)
				if callee == fn && cycle == nil {
					cycle = append(way, fn)
				}
				if callee != fn && reached[callee] == nil {
					reached[callee] = way
					queue = append(queue, callee)
				}
			}
		}
		if cycle == nil || slices.ContainsFunc(queueOf(reached), func(other *ast.FunctionDefinition) bool { return !leadsTo(other, fn, calls, target) }) {
			continue // it only calls functions that do not return
		}
		for other := range reached {
			reported[other] = true
		}
		for _, call := range calls[fn] {
			if target(call) == cycle[1] {
				found = append(found, Endless{Function: fn, Call: call, Cycle: cycle})
				break
			}
		}
	}
	return found
}

func queueOf(reached map[*ast.FunctionDefinition][]*ast.FunctionDefinition) []*ast.FunctionDefinition {
	var all []*ast.FunctionDefinition
	for fn := range reached {
		all = append(all, fn)
	}
	return all
}

func leadsTo(from, to *ast.FunctionDefinition, calls map[*ast.FunctionDefinition][]*ast.FunctionCall, target Target) bool {
	seen, queue := map[*ast.FunctionDefinition]bool{from: true}, []*ast.FunctionDefinition{from}
	for len(queue) > 0 {
		next := queue[0]
		queue = queue[1:]
		for _, call := range calls[next] {
			callee := target(call)
			if callee == to {
				return true
			}
			if !seen[callee] {
				seen[callee] = true
				queue = append(queue, callee)
			}
		}
	}
	return false
}

// Describe writes a cycle as `ping -> pong -> ping`.
func (e Endless) Describe() string {
	names := make([]string, len(e.Cycle))
	for i, fn := range e.Cycle {
		if fn.ID != nil {
			names[i] = fn.ID.Name
		}
	}
	return strings.Join(names, " -> ")
}

// Functions lists the functions written in a module: those of the package, of
// its `methods` and `impl` blocks, and local ones. Generated ones are left out.
func Functions(module *ast.Module) []*ast.FunctionDefinition {
	var all []*ast.FunctionDefinition
	ast.Walk(module, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.DeriveRuleDefinition:
			return false
		case *ast.ImplementationDefinition:
			return len(n.DerivedFields) == 0 && len(n.DerivedBounds) == 0
		case *ast.FunctionDefinition:
			all = append(all, n)
		}
		return true
	})
	return all
}

// paths follows a body as far as it can run without a call to a function in
// endless. eval reports whether a node can complete normally on such a path;
// left says that one leaves the function or stays in it for ever.
type paths struct {
	endless map[*ast.FunctionDefinition]bool
	target  Target
	written func(ast.Node) *ast.FunctionCall
	calls   []*ast.FunctionCall // the calls at which paths end
	left    bool
	jumps   []*jump // the enclosing loops and breakpoints
}

type jump struct {
	label              string // of a breakpoint
	broken, continuing bool
}

func (p *paths) all(nodes ...ast.Node) bool {
	for _, node := range nodes {
		if !p.eval(node) {
			return false
		}
	}
	return true
}

func (p *paths) block(body []ast.Statement) bool {
	for _, stmt := range body {
		if !p.eval(stmt) {
			return false
		}
	}
	return true
}

func (p *paths) within(j *jump, body *ast.BlockExpression) bool {
	p.jumps = append(p.jumps, j)
	completes := p.eval(body)
	p.jumps = p.jumps[:len(p.jumps)-1]
	return completes
}

func (p *paths) clauses(clauses []*ast.MatchClause) bool {
	completes := len(clauses) == 0
	for _, clause := range clauses {
		if clause == nil || clause.Guard != nil && !p.eval(clause.Guard) {
			continue
		}
		completes = p.eval(clause.Body) || completes
	}
	return completes
}

func (p *paths) eval(node ast.Node) bool {
	switch n := node.(type) {
	case nil:
		return true
	case *ast.BlockExpression:
		return n == nil || p.block(n.Body)
	case *ast.FunctionDefinition, *ast.LambdaExpression, *ast.IteratorLiteral, *ast.SpawnExpression, ast.TypeExpression:
		return true // runs later, or not at all
	case *ast.FunctionCall:
		return p.call(n)
	case *ast.ReturnStatement:
		p.left = p.optional(n.Argument) || p.left
		return false
	case *ast.RaiseStatement:
		p.left = p.optional(n.Expression) || p.left
		return false
	case *ast.RethrowStatement:
		p.left = true
		return false
	case *ast.PropagationExpression:
		completes := p.eval(n.Expression)
		p.left = p.left || completes
		return completes
	case *ast.UnwrapExpression:
		completes := p.eval(n.Expression)
		p.left = p.left || completes
		return completes
	case *ast.BreakStatement:
		if p.optional(n.Value) {
			p.jumpTo(n.Label, func(j *jump) { j.broken = true })
		}
		return false
	case *ast.ContinueStatement:
		p.jumpTo(n.Label, func(j *jump) { j.continuing = true })
		return false
	case *ast.IfExpression:
		if !p.eval(n.IfCondition) {
			return false
		}
		completes := p.eval(n.IfBody)
		for _, clause := range n.ElseIfClauses {
			if !p.eval(clause.Condition) {
				return completes
			}
			completes = p.eval(clause.Body) || completes
		}
		return n.ElseBody == nil || p.eval(n.ElseBody) || completes
	case *ast.MatchExpression:
		if !p.eval(n.Subject) {
			return false
		}
		return p.clauses(n.Clauses) || n.Optional
	case *ast.OrElseExpression:
		if !p.eval(n.Expression) {
			return false
		}
		p.eval(n.Handler)
		return true
	case *ast.BinaryExpression:
		if p.written != nil {
			if call := p.written(n); call != nil {
				return p.eval(call)
			}
		}
		if n.Operator == "&&" || n.Operator == "||" {
			if !p.eval(n.Left) {
				return false
			}
			p.eval(n.Right)
			return true
		}
		return p.all(n.Left, n.Right)
	case *ast.WhileLoop:
		if !p.eval(n.Condition) {
			return false
		}
		p.within(&jump{}, n.Body)
		return true
	case *ast.ForLoop:
		if !p.eval(n.Iterable) {
			return false
		}
		p.within(&jump{}, n.Body)
		return true
	case *ast.LoopExpression:
		loop := &jump{}
		if p.within(loop, n.Body) || loop.continuing {
			p.left = true // it can repeat for ever
		}
		return loop.broken
	case *ast.BreakpointExpression:
		point := &jump{label: "\x00"}
		if n.Label != nil {
			point.label = n.Label.Name
		}
		// A closure can leave it from inside the call that has the closure.
		return p.within(point, n.Body) || point.broken || leftByClosure(n)
	case *ast.RescueExpression:
		completes := p.eval(n.MonitoredExpression)
		if completes || p.left {
			p.clauses(n.Clauses)
		}
		return completes
	case *ast.EnsureExpression:
		left := p.left
		completes := p.eval(n.TryExpression)
		if !p.eval(n.EnsureBlock) {
			p.left = left
			return false
		}
		return completes
	case *ast.MemberAccessExpression:
		return p.eval(n.Object)
	}
	return p.children(node)
}

func (p *paths) optional(value ast.Expression) bool { return value == nil || p.eval(value) }

// children evaluates what a node holds, in its order.
func (p *paths) children(node ast.Node) bool {
	completes, first := true, true
	ast.Walk(node, func(child ast.Node) bool {
		if first {
			first = false
			return true
		}
		completes = completes && p.eval(child)
		return false
	})
	return completes
}

func (p *paths) jumpTo(label *ast.Identifier, note func(*jump)) {
	for i := len(p.jumps) - 1; i >= 0; i-- {
		if j := p.jumps[i]; label == nil && j.label == "" || label != nil && j.label == label.Name {
			note(j)
			return
		}
	}
	p.left = true
}

func (p *paths) call(call *ast.FunctionCall) bool {
	if ast.ContainsPlaceholder(call) {
		return true // a function value
	}
	var callee ast.Node = call.Callee
	safe := false
	if member, ok := callee.(*ast.MemberAccessExpression); ok {
		callee, safe = member.Object, member.Safe
	}
	if !p.eval(callee) {
		return false
	}
	for _, argument := range call.Arguments {
		if !p.eval(argument) {
			return safe
		}
	}
	if target := p.target(call); target != nil && p.endless[target] {
		p.calls = append(p.calls, call)
		return safe
	}
	return true
}

// Message explains the error. method is the call that reaches the method which
// a forwarder of the same name meant, or "".
func (e Endless) Message(method string) string {
	name := e.Cycle[0].ID.Name
	if len(e.Cycle) > 2 {
		return "function '" + name + "' never returns: every path calls it again (" + e.Describe() + ")"
	}
	message := "function '" + name + "' never returns: every path calls '" + name + "' again"
	if method != "" {
		message += "; '" + method + "' calls the method"
	}
	return message
}

// leftByClosure reports a `break` to point in a nested function.
func leftByClosure(point *ast.BreakpointExpression) bool {
	found := false
	var search func(node ast.Node, nested bool)
	search = func(root ast.Node, nested bool) {
		ast.Walk(root, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.LambdaExpression, *ast.FunctionDefinition, *ast.IteratorLiteral:
				if node != root {
					search(node, true)
					return false
				}
			case *ast.BreakStatement:
				found = found || nested && n.Label != nil && point.Label != nil && n.Label.Name == point.Label.Name
			}
			return !found
		})
	}
	search(point.Body, false)
	return found
}
