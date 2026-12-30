package ast

// ResultIfs visits each `if` without `else` whose value is the result of the
// callable with this body: in its tail position, also inside other branching
// expressions, or as the operand of `return`.
func ResultIfs(body Expression, visit func(*IfExpression)) {
	resultIfs(body, visit)
	if body == nil {
		return
	}
	Walk(body, func(node Node) bool {
		switch n := node.(type) {
		case *FunctionDefinition, *LambdaExpression, *IteratorLiteral, *SpawnExpression:
			return false
		case *ReturnStatement:
			resultIfs(n.Argument, visit)
		}
		return true
	})
}

func resultIfs(value Node, visit func(*IfExpression)) {
	switch n := value.(type) {
	case *BlockExpression:
		if n != nil && len(n.Body) != 0 {
			resultIfs(n.Body[len(n.Body)-1], visit)
		}
	case *IfExpression:
		resultIfs(n.IfBody, visit)
		for _, clause := range n.ElseIfClauses {
			if clause != nil {
				resultIfs(clause.Body, visit)
			}
		}
		if n.ElseBody != nil {
			resultIfs(n.ElseBody, visit)
		} else {
			visit(n)
		}
	case *MatchExpression:
		for _, clause := range n.Clauses {
			if clause != nil {
				resultIfs(clause.Body, visit)
			}
		}
	case *RescueExpression:
		resultIfs(n.MonitoredExpression, visit)
		for _, clause := range n.Clauses {
			if clause != nil {
				resultIfs(clause.Body, visit)
			}
		}
	case *EnsureExpression:
		resultIfs(n.TryExpression, visit)
	}
}
