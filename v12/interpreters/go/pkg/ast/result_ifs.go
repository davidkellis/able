package ast

// ResultIfs visits each `if` without `else` whose value is the result of the
// callable with this body: in its tail position, also inside other branching
// expressions, or as the operand of `return`.
func ResultIfs(body Expression, visit func(*IfExpression)) {
	ifs := func(value Node) {
		if expr, ok := value.(*IfExpression); ok {
			visit(expr)
		}
	}
	resultTails(body, ifs)
	if body == nil {
		return
	}
	Walk(body, func(node Node) bool {
		switch n := node.(type) {
		case *FunctionDefinition, *LambdaExpression, *IteratorLiteral, *SpawnExpression:
			return false
		case *ReturnStatement:
			resultTails(n.Argument, ifs)
		}
		return true
	})
}

// ResultAssignments visits each assignment that ends the callable with this
// body, also as the end of a branch.
func ResultAssignments(body Expression, visit func(*AssignmentExpression)) {
	resultTails(body, func(value Node) {
		if expr, ok := value.(*AssignmentExpression); ok {
			visit(expr)
		}
	})
}

// resultTails visits the `if`s without `else` and the assignments that give
// the value of a body.
func resultTails(value Node, visit func(Node)) {
	switch n := value.(type) {
	case *BlockExpression:
		if n != nil && len(n.Body) != 0 {
			resultTails(n.Body[len(n.Body)-1], visit)
		}
	case *IfExpression:
		resultTails(n.IfBody, visit)
		for _, clause := range n.ElseIfClauses {
			if clause != nil {
				resultTails(clause.Body, visit)
			}
		}
		if n.ElseBody != nil {
			resultTails(n.ElseBody, visit)
		} else {
			visit(n)
		}
	case *AssignmentExpression:
		visit(n)
	case *MatchExpression:
		for _, clause := range n.Clauses {
			if clause != nil {
				resultTails(clause.Body, visit)
			}
		}
	case *RescueExpression:
		resultTails(n.MonitoredExpression, visit)
		for _, clause := range n.Clauses {
			if clause != nil {
				resultTails(clause.Body, visit)
			}
		}
	case *EnsureExpression:
		resultTails(n.TryExpression, visit)
	}
}
