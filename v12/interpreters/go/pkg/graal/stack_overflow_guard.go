package graal

import "able/interpreter-go/pkg/ast"

const stackOverflowClass = "java/lang/StackOverflowError"

// recursiveFunction reports a function on a cycle of the call graph (see
// recursion_graph.go). Deep Able stacks come from recursion, so only these
// functions are guarded.
func recursiveFunction(fn *ast.FunctionDefinition) bool {
	if fn == nil || fn.ID == nil || fn.Body == nil {
		return false
	}
	return recursiveBodies[fn.Body] || callingLambdas[fn.Body] || selfRecursive(fn)
}

// callingLambdas holds the bodies of lambdas that make a call. A lambda has
// no name, so the call graph cannot see recursion through it
// (`f = fn(n) { g(n) }` with `g = fn(n) { f(n) }`); every lambda that calls
// something is guarded instead, at no cost on the normal path.
var callingLambdas = map[*ast.BlockExpression]bool{}

func noteLambdaBody(body *ast.BlockExpression) {
	if body == nil {
		return
	}
	calls := false
	ast.Walk(body, func(node ast.Node) bool {
		switch node.(type) {
		case *ast.FunctionCall:
			calls = true
		case *ast.LambdaExpression:
			return false // guarded on its own
		}
		return !calls
	})
	if calls {
		callingLambdas[body] = true
	}
}

// selfRecursive reports a function whose body names itself in a call.
func selfRecursive(fn *ast.FunctionDefinition) bool {
	name := fn.ID.Name
	found := false
	ast.Walk(fn.Body, func(node ast.Node) bool {
		if found {
			return false
		}
		if call, ok := node.(*ast.FunctionCall); ok && call != nil {
			switch callee := call.Callee.(type) {
			case *ast.Identifier:
				found = callee != nil && callee.Name == name
			case *ast.MemberAccessExpression:
				member, ok := callee.Member.(*ast.Identifier)
				found = ok && member != nil && member.Name == name
			}
		}
		return !found
	})
	return found
}

// beginStackOverflowGuard starts the range of a recursive function's
// StackOverflowError handler. Unwinding a JVM exception through a million
// compiled frames can take minutes, so the deepest recursive frame ends the
// program with an Able diagnostic instead (stack exhaustion is fatal, as in
// a Go program). The handler adds no work to the normal path.
func (g *gen) beginStackOverflowGuard() string {
	if netTarget || !recursiveFunction(g.fn.fn) { // .NET cannot catch it
		return ""
	}
	start := g.fresh("stack_guard")
	g.a.label(start)
	return start
}

func (g *gen) endStackOverflowGuard(start string) {
	if start == "" {
		return
	}
	if len(g.a.locals) > g.a.maxLocal {
		g.a.maxLocal = len(g.a.locals)
	}
	// Locals differ across the body (parameters move into cells), so the
	// handler frame claims none of them.
	for i := range g.a.locals {
		g.a.locals[i] = vinfo{kind: vtTop}
	}
	g.a.setStack([]vinfo{{kind: vtObject, class: stackOverflowClass}})
	handler := g.fresh("stack_overflow")
	g.a.label(handler)
	g.a.ldcClass(programClass)
	g.a.invoke(0xb8, "able/prog/Diagnostics", "stackOverflow", "(Ljava/lang/StackOverflowError;Ljava/lang/Class;)Ljava/lang/Error;", false)
	g.a.athrow()
	g.a.catchRange(start, handler, handler, stackOverflowClass)
}
