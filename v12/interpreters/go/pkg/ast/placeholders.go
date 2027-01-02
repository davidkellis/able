package ast

import "fmt"

// Placeholder lambda boundaries (spec 7.6.3). The smallest enclosing
// expression that expects a function becomes the lambda. A call argument whose
// parameter expects a function is such an expression: the typechecker records
// it in FunctionCall.PlaceholderCallableArgs, so `xs.filter(@ > 4)` passes
// `{ x => x > 4 }` while `f(@1, @2, @3)` is `{ x, y, z => f(x, y, z) }`. The
// Go runtimes read the same record, so both execution modes and the checker
// agree on where each lambda starts.

// PlaceholderCallableArgument reports whether argument index of call expects
// a function, making that argument its own placeholder lambda.
func (call *FunctionCall) PlaceholderCallableArgument(index int) bool {
	return call != nil && index < len(call.PlaceholderCallableArgs) && call.PlaceholderCallableArgs[index]
}

// PlaceholderCallableArguments lists the arguments of a call that are their
// own placeholder lambdas. Evaluating such an argument always builds a new
// lambda, even inside the body of an enclosing placeholder lambda
// (`count(@, @ > 2)` is `{ x => count(x, { y => y > 2 }) }`).
func PlaceholderCallableArguments(expr Expression) []Expression {
	call, ok := expr.(*FunctionCall)
	if !ok || call == nil || len(call.PlaceholderCallableArgs) == 0 {
		return nil
	}
	var found []Expression
	for index, arg := range call.Arguments {
		if call.PlaceholderCallableArgument(index) {
			found = append(found, arg)
		}
	}
	return found
}

// PlaceholderLambdaArity reports whether expr is the root of a placeholder
// lambda and, if so, its arity (the highest placeholder index, at least 1).
// Assignments and pipes are never roots; a nested call keeps its own boundary;
// a call whose placeholders are only in its callee leaves the callee as the
// lambda (`(@ > 2)(x)`) unless the callee is a member chain on `@`.
func PlaceholderLambdaArity(expr Expression) (int, bool, error) {
	return placeholderLambdaArity(expr, placeholderAnalyzer{})
}

// PlaceholderFunctionArity is PlaceholderLambdaArity for an expression whose
// position expects a function: that makes it the smallest one that does, so the
// placeholders of nested calls are its parameters too
// (`ps.map(@.name()!!)` is `{ x => x.name()!! }`).
func PlaceholderFunctionArity(expr Expression) (int, bool, error) {
	return placeholderLambdaArity(expr, placeholderAnalyzer{nested: true})
}

func placeholderLambdaArity(expr Expression, analyzer placeholderAnalyzer) (int, bool, error) {
	if expr == nil {
		return 0, false, nil
	}
	switch n := expr.(type) {
	case *AssignmentExpression:
		return 0, false, nil
	case *BinaryExpression:
		if n.Operator == "|>" || n.Operator == "|>>" {
			return 0, false, nil
		}
	case *FunctionCall:
		if placeholderCalleeOnly(n) && !(analyzer.nested && MemberChain(n.Callee)) {
			return 0, false, nil
		}
	}
	if err := analyzer.visitExpression(expr, true); err != nil {
		return 0, false, err
	}
	if !analyzer.hasPlaceholder {
		return 0, false, nil
	}
	if analyzer.highest == 0 {
		return 1, true, nil
	}
	return analyzer.highest, true, nil
}

// HasVisiblePlaceholder reports a placeholder in expr that belongs to an
// enclosing lambda rather than to a nested call of its own (`@.size` or
// `(@ + 1)`, but not `xs.filter(@ > 4)`).
func HasVisiblePlaceholder(expr Expression) bool {
	analyzer := placeholderAnalyzer{}
	_ = analyzer.visitExpression(expr, false)
	return analyzer.hasPlaceholder
}

// VisiblePlaceholders lists the placeholders that belong to expr when expr is
// a placeholder lambda; those of nested calls belong to the nested lambdas.
func VisiblePlaceholders(expr Expression) []*PlaceholderExpression {
	analyzer := placeholderAnalyzer{}
	_ = analyzer.visitExpression(expr, true)
	return analyzer.found
}

func placeholderCalleeOnly(call *FunctionCall) bool {
	if call == nil || !ContainsPlaceholder(call.Callee) || PlaceholderReceiver(call.Callee) {
		return false
	}
	for _, arg := range call.Arguments {
		if ContainsPlaceholder(arg) {
			return false
		}
	}
	return true
}

// MemberChain reports a callee that reads something of a value: that value
// expects no function, unlike the callee of `(@ + 1)(x)`.
func MemberChain(callee Expression) bool {
	switch callee.(type) {
	case *MemberAccessExpression, *IndexExpression:
		return true
	}
	return false
}

// ContainsPlaceholder reports a placeholder anywhere in expr outside explicit
// lambdas, iterator literals, spawn and await, which scope their own.
func ContainsPlaceholder(expr Expression) bool {
	if expr == nil {
		return false
	}
	switch e := expr.(type) {
	case *PlaceholderExpression:
		return true
	case *BinaryExpression:
		return ContainsPlaceholder(e.Left) || ContainsPlaceholder(e.Right)
	case *UnaryExpression:
		return ContainsPlaceholder(e.Operand)
	case *TypeCastExpression:
		return ContainsPlaceholder(e.Expression)
	case *PropagationExpression:
		return ContainsPlaceholder(e.Expression)
	case *UnwrapExpression:
		return ContainsPlaceholder(e.Expression)
	case *FunctionCall:
		return ContainsPlaceholder(e.Callee) || anyContainsPlaceholder(e.Arguments)
	case *MemberAccessExpression:
		if ContainsPlaceholder(e.Object) {
			return true
		}
		member, ok := e.Member.(Expression)
		return ok && ContainsPlaceholder(member)
	case *IndexExpression:
		return ContainsPlaceholder(e.Object) || ContainsPlaceholder(e.Index)
	case *BlockExpression:
		if e == nil {
			return false
		}
		for _, stmt := range e.Body {
			if statementContainsPlaceholder(stmt) {
				return true
			}
		}
		return false
	case *LoopExpression:
		return e.Body != nil && ContainsPlaceholder(e.Body)
	case *AssignmentExpression:
		if ContainsPlaceholder(e.Right) {
			return true
		}
		target, ok := e.Left.(Expression)
		return ok && ContainsPlaceholder(target)
	case *StringInterpolation:
		return anyContainsPlaceholder(e.Parts)
	case *StructLiteral:
		for _, field := range e.Fields {
			if field != nil && ContainsPlaceholder(field.Value) {
				return true
			}
		}
		return anyContainsPlaceholder(e.FunctionalUpdateSources)
	case *ArrayLiteral:
		return anyContainsPlaceholder(e.Elements)
	case *RangeExpression:
		return ContainsPlaceholder(e.Start) || ContainsPlaceholder(e.End)
	case *MatchExpression:
		return ContainsPlaceholder(e.Subject) || clausesContainPlaceholder(e.Clauses)
	case *OrElseExpression:
		return ContainsPlaceholder(e.Expression) || (e.Handler != nil && ContainsPlaceholder(e.Handler))
	case *RescueExpression:
		return ContainsPlaceholder(e.MonitoredExpression) || clausesContainPlaceholder(e.Clauses)
	case *EnsureExpression:
		return ContainsPlaceholder(e.TryExpression) || (e.EnsureBlock != nil && ContainsPlaceholder(e.EnsureBlock))
	case *IfExpression:
		if ContainsPlaceholder(e.IfCondition) || (e.IfBody != nil && ContainsPlaceholder(e.IfBody)) {
			return true
		}
		for _, clause := range e.ElseIfClauses {
			if clause != nil && (ContainsPlaceholder(clause.Condition) || (clause.Body != nil && ContainsPlaceholder(clause.Body))) {
				return true
			}
		}
		return e.ElseBody != nil && ContainsPlaceholder(e.ElseBody)
	}
	return false
}

func anyContainsPlaceholder(exprs []Expression) bool {
	for _, expr := range exprs {
		if ContainsPlaceholder(expr) {
			return true
		}
	}
	return false
}

func clausesContainPlaceholder(clauses []*MatchClause) bool {
	for _, clause := range clauses {
		if clause != nil && (ContainsPlaceholder(clause.Guard) || ContainsPlaceholder(clause.Body)) {
			return true
		}
	}
	return false
}

func statementContainsPlaceholder(stmt Statement) bool {
	if expr, ok := stmt.(Expression); ok {
		return ContainsPlaceholder(expr)
	}
	switch s := stmt.(type) {
	case *ReturnStatement:
		return ContainsPlaceholder(s.Argument)
	case *RaiseStatement:
		return ContainsPlaceholder(s.Expression)
	case *ForLoop:
		return ContainsPlaceholder(s.Iterable) || (s.Body != nil && ContainsPlaceholder(s.Body))
	case *WhileLoop:
		return ContainsPlaceholder(s.Condition) || (s.Body != nil && ContainsPlaceholder(s.Body))
	case *BreakStatement:
		return ContainsPlaceholder(s.Value)
	case *YieldStatement:
		return ContainsPlaceholder(s.Expression)
	}
	return false
}

type placeholderAnalyzer struct {
	nested         bool // nested calls have no boundary of their own
	highest        int
	hasPlaceholder bool
	found          []*PlaceholderExpression
}

func (p *placeholderAnalyzer) visitExpression(expr Expression, root bool) error {
	if expr == nil {
		return nil
	}
	switch e := expr.(type) {
	case *PlaceholderExpression:
		p.hasPlaceholder = true
		p.found = append(p.found, e)
		index := 1
		if e.Index != nil {
			index = *e.Index
		}
		if index <= 0 {
			return fmt.Errorf("Placeholder index must be positive, found @%d", index)
		}
		if index > p.highest {
			p.highest = index
		}
		return nil
	case *BinaryExpression:
		if e.Operator == "|>" || e.Operator == "|>>" {
			return nil
		}
		return p.visitAll(false, e.Left, e.Right)
	case *UnaryExpression:
		return p.visitExpression(e.Operand, false)
	case *TypeCastExpression:
		return p.visitExpression(e.Expression, false)
	case *PropagationExpression:
		return p.visitExpression(e.Expression, false)
	case *UnwrapExpression:
		return p.visitExpression(e.Expression, false)
	case *FunctionCall:
		if !root && !p.nested || p.nested && placeholderCalleeOnly(e) && !MemberChain(e.Callee) {
			return nil
		}
		if err := p.visitExpression(e.Callee, false); err != nil {
			return err
		}
		for index, arg := range e.Arguments {
			if e.PlaceholderCallableArgument(index) {
				continue
			}
			if err := p.visitExpression(arg, false); err != nil {
				return err
			}
		}
		return nil
	case *MemberAccessExpression:
		if err := p.visitExpression(e.Object, false); err != nil {
			return err
		}
		if member, ok := e.Member.(Expression); ok {
			return p.visitExpression(member, false)
		}
		return nil
	case *IndexExpression:
		if e.PlaceholderCallableKey {
			return p.visitExpression(e.Object, false)
		}
		return p.visitAll(false, e.Object, e.Index)
	case *BlockExpression:
		if e == nil {
			return nil
		}
		for _, stmt := range e.Body {
			if err := p.visitStatement(stmt); err != nil {
				return err
			}
		}
		return nil
	case *AssignmentExpression:
		if err := p.visitExpression(e.Right, false); err != nil {
			return err
		}
		if target, ok := e.Left.(Expression); ok {
			return p.visitExpression(target, false)
		}
		return nil
	case *StringInterpolation:
		return p.visitAll(false, e.Parts...)
	case *StructLiteral:
		for _, field := range e.Fields {
			if field != nil {
				if err := p.visitExpression(field.Value, false); err != nil {
					return err
				}
			}
		}
		return p.visitAll(false, e.FunctionalUpdateSources...)
	case *ArrayLiteral:
		return p.visitAll(false, e.Elements...)
	case *RangeExpression:
		return p.visitAll(false, e.Start, e.End)
	case *MatchExpression:
		if err := p.visitExpression(e.Subject, false); err != nil {
			return err
		}
		return p.visitClauses(e.Clauses)
	case *OrElseExpression:
		if err := p.visitExpression(e.Expression, false); err != nil {
			return err
		}
		if e.Handler == nil {
			return nil
		}
		return p.visitExpression(e.Handler, false)
	case *RescueExpression:
		if err := p.visitExpression(e.MonitoredExpression, false); err != nil {
			return err
		}
		return p.visitClauses(e.Clauses)
	case *EnsureExpression:
		if err := p.visitExpression(e.TryExpression, false); err != nil {
			return err
		}
		if e.EnsureBlock == nil {
			return nil
		}
		return p.visitExpression(e.EnsureBlock, false)
	case *IfExpression:
		if err := p.visitExpression(e.IfCondition, false); err != nil {
			return err
		}
		if e.IfBody != nil {
			if err := p.visitExpression(e.IfBody, false); err != nil {
				return err
			}
		}
		for _, clause := range e.ElseIfClauses {
			if clause == nil {
				continue
			}
			if err := p.visitExpression(clause.Condition, false); err != nil {
				return err
			}
			if clause.Body != nil {
				if err := p.visitExpression(clause.Body, false); err != nil {
					return err
				}
			}
		}
		if e.ElseBody != nil {
			return p.visitExpression(e.ElseBody, false)
		}
		return nil
	}
	return nil
}

func (p *placeholderAnalyzer) visitAll(root bool, exprs ...Expression) error {
	for _, expr := range exprs {
		if err := p.visitExpression(expr, root); err != nil {
			return err
		}
	}
	return nil
}

func (p *placeholderAnalyzer) visitClauses(clauses []*MatchClause) error {
	for _, clause := range clauses {
		if clause == nil {
			continue
		}
		if err := p.visitAll(false, clause.Guard, clause.Body); err != nil {
			return err
		}
	}
	return nil
}

func (p *placeholderAnalyzer) visitStatement(stmt Statement) error {
	if stmt == nil {
		return nil
	}
	if expr, ok := stmt.(Expression); ok {
		return p.visitExpression(expr, false)
	}
	switch s := stmt.(type) {
	case *ReturnStatement:
		return p.visitExpression(s.Argument, false)
	case *RaiseStatement:
		return p.visitExpression(s.Expression, false)
	case *ForLoop:
		if err := p.visitExpression(s.Iterable, false); err != nil {
			return err
		}
		if s.Body == nil {
			return nil
		}
		return p.visitExpression(s.Body, false)
	case *WhileLoop:
		if err := p.visitExpression(s.Condition, false); err != nil {
			return err
		}
		if s.Body == nil {
			return nil
		}
		return p.visitExpression(s.Body, false)
	case *BreakStatement:
		return p.visitExpression(s.Value, false)
	case *YieldStatement:
		return p.visitExpression(s.Expression, false)
	}
	return nil
}
