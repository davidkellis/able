package graal

import "able/interpreter-go/pkg/ast"

// recursiveBodies holds the bodies of the functions that lie on a cycle of
// the program's call graph (a function calling itself, or f calling g
// calling f). Only these functions get a stack-overflow handler. A call by
// name or method name, or a function name passed as an argument, is an
// edge to every function or method of that name, so the graph
// over-approximates the cycles; an extra handler costs nothing on the
// normal path. Bodies identify functions because lowering copies
// definitions.
var recursiveBodies map[*ast.BlockExpression]bool

func noteRecursiveFunctions(fns []*fnSig, generics map[string]*fnSig) {
	seen := map[*ast.Module]bool{}
	var modules []*ast.Module
	var loose []*ast.FunctionDefinition
	add := func(fn *fnSig) {
		if fn == nil {
			return
		}
		if fn.home != nil && fn.home.ast != nil {
			if !seen[fn.home.ast] {
				seen[fn.home.ast] = true
				modules = append(modules, fn.home.ast)
			}
			return
		}
		if fn.fn != nil {
			loose = append(loose, fn.fn)
		}
	}
	for _, fn := range fns {
		add(fn)
	}
	for _, fn := range generics {
		add(fn)
	}
	var bodies []*ast.BlockExpression
	var calls [][]string
	index := map[*ast.BlockExpression]int{}
	named := map[string][]int{}
	note := func(functions []functionCalls) {
		for _, function := range functions {
			if _, done := index[function.body]; done {
				continue
			}
			id := len(bodies)
			index[function.body] = id
			bodies = append(bodies, function.body)
			named[function.name] = append(named[function.name], id)
			calls = append(calls, function.calls)
		}
	}
	for _, module := range modules {
		functions, known := libraryCallGraph[module]
		if !known {
			functions = callsOfFunctions(module)
		}
		note(functions)
	}
	for _, def := range loose {
		if def.ID != nil && def.Body != nil {
			note([]functionCalls{{def.ID.Name, def.Body, calledNames(def.Body)}})
		}
	}
	edges := make([][]int, len(bodies))
	for id, names := range calls {
		for _, name := range names {
			edges[id] = append(edges[id], named[name]...)
		}
	}
	recursiveBodies = map[*ast.BlockExpression]bool{}
	callingLambdas = map[*ast.BlockExpression]bool{}
	for _, id := range cyclicNodes(edges) {
		recursiveBodies[bodies[id]] = true
	}
}

// functionCalls has the names that the body of a function calls.
type functionCalls struct {
	name  string
	body  *ast.BlockExpression
	calls []string
}

// libraryCallGraph has the functions of the modules that were lowered before
// the unit (kept_library.go).
var libraryCallGraph map[*ast.Module][]functionCalls

func callsOfFunctions(module *ast.Module) []functionCalls {
	var functions []functionCalls
	ast.Walk(module, func(node ast.Node) bool {
		if def, ok := node.(*ast.FunctionDefinition); ok && def != nil && def.ID != nil && def.Body != nil {
			functions = append(functions, functionCalls{def.ID.Name, def.Body, calledNames(def.Body)})
		}
		return true
	})
	return functions
}

func calledNames(body *ast.BlockExpression) []string {
	names := map[string]bool{}
	ast.Walk(body, func(node ast.Node) bool {
		call, ok := node.(*ast.FunctionCall)
		if !ok || call == nil {
			return true
		}
		switch callee := call.Callee.(type) {
		case *ast.Identifier:
			names[callee.Name] = true
		case *ast.MemberAccessExpression:
			if member, ok := callee.Member.(*ast.Identifier); ok && member != nil {
				names[member.Name] = true
			}
		}
		// A function passed as a callback may be called back.
		for _, arg := range call.Arguments {
			if id, ok := arg.(*ast.Identifier); ok && id != nil {
				names[id.Name] = true
			}
		}
		return true
	})
	return sortedKeys(names)
}

// cyclicNodes returns the nodes that lie on a cycle: members of a strongly
// connected component with more than one node, or with an edge to itself
// (Tarjan's algorithm, iteratively).
func cyclicNodes(edges [][]int) []int {
	n := len(edges)
	index := make([]int, n)
	low := make([]int, n)
	onStack := make([]bool, n)
	for i := range index {
		index[i] = -1
	}
	var stack, out []int
	next := 0
	type frame struct{ node, at int }
	for root := 0; root < n; root++ {
		if index[root] >= 0 {
			continue
		}
		work := []frame{{node: root}}
		index[root], low[root] = next, next
		next++
		stack = append(stack, root)
		onStack[root] = true
		for len(work) > 0 {
			top := &work[len(work)-1]
			if top.at < len(edges[top.node]) {
				target := edges[top.node][top.at]
				top.at++
				if index[target] < 0 {
					index[target], low[target] = next, next
					next++
					stack = append(stack, target)
					onStack[target] = true
					work = append(work, frame{node: target})
				} else if onStack[target] && index[target] < low[top.node] {
					low[top.node] = index[target]
				}
				continue
			}
			node := top.node
			work = work[:len(work)-1]
			if len(work) > 0 {
				parent := work[len(work)-1].node
				if low[node] < low[parent] {
					low[parent] = low[node]
				}
			}
			if low[node] != index[node] {
				continue
			}
			var component []int
			for {
				member := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				onStack[member] = false
				component = append(component, member)
				if member == node {
					break
				}
			}
			cyclic := len(component) > 1
			for _, target := range edges[node] {
				cyclic = cyclic || target == node
			}
			if cyclic {
				out = append(out, component...)
			}
		}
	}
	return out
}
