package ast

// EveryResultCalls reports whether every result fn's body can produce (its
// final expression through if, match and block tails, and each `return`
// value) is a direct call `name(...)` for which calls(name) holds. A `raise`
// produces no result. Return inference uses it to find the functions of a
// recursive cycle whose every path recurses (spec 7.1.1): their type is void.
func EveryResultCalls(fn *FunctionDefinition, calls func(name string) bool) bool {
	return EveryResultCallMatches(fn, func(call *FunctionCall) bool {
		callee, isName := call.Callee.(*Identifier)
		return isName && callee != nil && calls(callee.Name)
	})
}

// EveryResultCallMatches is EveryResultCalls for any call shape: every
// result is a call for which matches holds (a method call `self.name(...)`
// or `#name(...)`, for instance).
func EveryResultCallMatches(fn *FunctionDefinition, matches func(call *FunctionCall) bool) bool {
	if fn == nil || fn.Body == nil {
		return false
	}
	ok := true
	var leaf func(node Node)
	block := func(b *BlockExpression) {
		if b == nil || len(b.Body) == 0 {
			ok = false
			return
		}
		leaf(b.Body[len(b.Body)-1])
	}
	leaf = func(node Node) {
		switch n := node.(type) {
		case *BlockExpression:
			block(n)
		case *IfExpression:
			block(n.IfBody)
			for _, clause := range n.ElseIfClauses {
				if clause != nil {
					block(clause.Body)
				}
			}
			if n.ElseBody == nil {
				ok = false
				return
			}
			block(n.ElseBody)
		case *MatchExpression:
			for _, clause := range n.Clauses {
				if clause != nil {
					leaf(clause.Body)
				}
			}
		case *ReturnStatement:
			if n.Argument == nil {
				ok = false
				return
			}
			leaf(n.Argument)
		case *RaiseStatement:
		case *FunctionCall:
			if !matches(n) {
				ok = false
			}
		default:
			ok = false
		}
	}
	block(fn.Body)
	Walk(fn.Body, func(node Node) bool {
		switch n := node.(type) {
		case *FunctionDefinition, *LambdaExpression, *SpawnExpression, *IteratorLiteral:
			return false
		case *ReturnStatement:
			leaf(n)
			return false
		}
		return true
	})
	return ok
}
