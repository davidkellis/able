package graal

import "able/interpreter-go/pkg/ast"

func (r *bindingResolver) expression(expression *ast.Expression) error {
	if expression == nil || *expression == nil {
		return nil
	}
	if liftedPlaceholderForm(*expression) {
		defer r.enterFunction()()
	}
	switch n := (*expression).(type) {
	case *ast.Identifier:
		if n.Name == awaitName && r.builtinAwait() {
			*expression = awaitFunctionValue(n)
			return nil
		}
		*expression = resolvedID(n, r.lookup(n.Name))
	case *ast.ImplicitMemberExpression:
		member, err := r.implicitMember(n)
		if err != nil {
			return err
		}
		*expression = member
	case *ast.AssignmentExpression:
		if op, ok := compoundOp(n.Operator); ok {
			lowered := r.compound(n, op)
			if lowered != n {
				*expression = lowered
				return r.expression(expression)
			}
		}
		return r.assignment(n)
	case *ast.UnaryExpression:
		return r.expression(&n.Operand)
	case *ast.BinaryExpression:
		if err := r.expression(&n.Left); err != nil {
			return err
		}
		return r.expression(&n.Right)
	case *ast.TypeCastExpression:
		return r.expression(&n.Expression)
	case *ast.FunctionCall:
		if awaited := r.awaitCall(n); awaited != nil {
			if err := r.expression(&awaited.Expression); err != nil {
				return err
			}
			member, method := n.Callee.(*ast.MemberAccessExpression)
			if !method {
				*expression = awaited
				return nil
			}
			member.Object = awaited.Expression
			awaitMemberCalls[n] = awaited
			return nil
		}
		for i, reference := range n.Using {
			if local := r.lookup(reference.Name); local != "" {
				n.Using[i] = resolvedID(reference, local)
			}
		}
		if err := r.expression(&n.Callee); err != nil {
			return err
		}
		for i := range n.Arguments {
			if err := r.expression(&n.Arguments[i]); err != nil {
				return err
			}
		}
	case *ast.BlockExpression:
		return r.block(n)
	case *ast.IfExpression:
		r.push()
		err := r.expression(&n.IfCondition)
		if err == nil {
			err = r.block(n.IfBody)
		}
		r.pop()
		if err != nil {
			return err
		}
		for _, arm := range n.ElseIfClauses {
			r.push()
			err := r.expression(&arm.Condition)
			if err == nil {
				err = r.block(arm.Body)
			}
			r.pop()
			if err != nil {
				return err
			}
		}
		return r.block(n.ElseBody)
	case *ast.LambdaExpression:
		r.push()
		defer r.pop()
		defer r.enterFunction()()
		receiver := r.receiver
		defer func() { r.receiver = receiver }()
		for _, p := range n.Params {
			if id, ok := p.Name.(*ast.Identifier); ok {
				p.Name = r.bind(id, true)
			}
			if typed, ok := p.Name.(*ast.TypedPattern); ok {
				typed.Pattern = r.pattern(typed.Pattern, true)
			}
		}
		r.receiver = firstParameterID(n.Params)
		return r.expression(&n.Body)
	case *ast.StructLiteral:
		for i := range n.FunctionalUpdateSources {
			if err := r.expression(&n.FunctionalUpdateSources[i]); err != nil {
				return err
			}
		}
		for _, field := range n.Fields {
			if field.IsShorthand && field.Value == nil && field.Name != nil {
				field.Value = resolvedID(field.Name, r.lookup(field.Name.Name))
			}
			if err := r.expression(&field.Value); err != nil {
				return err
			}
		}
		if call := r.dynamicStructLiteral(n); call != nil {
			*expression = call
		}
	case *ast.MemberAccessExpression:
		if name, ok := n.Member.(*ast.Identifier); ok {
			if local := r.lookup(n.FreeFunctionName(name.Name)); local != "" {
				lexicalUFCSNames[name] = local
			} else if n.FreeName != "" {
				ruleFunctionNames[name] = n.FreeName
			}
		}
		if !r.importedSingletonTypeFunction(n) {
			if err := r.expression(&n.Object); err != nil {
				return err
			}
		}
		return r.namespaceType(expression, n)
	case *ast.IndexExpression:
		if err := r.expression(&n.Object); err != nil {
			return err
		}
		return r.expression(&n.Index)
	case *ast.ArrayLiteral:
		for i := range n.Elements {
			if err := r.expression(&n.Elements[i]); err != nil {
				return err
			}
		}
	case *ast.MapLiteral:
		for _, item := range n.Elements {
			switch entry := item.(type) {
			case *ast.MapLiteralEntry:
				if err := r.expression(&entry.Key); err != nil {
					return err
				}
				if err := r.expression(&entry.Value); err != nil {
					return err
				}
			case *ast.MapLiteralSpread:
				if err := r.expression(&entry.Expression); err != nil {
					return err
				}
			}
		}
	case *ast.StringInterpolation:
		for i := range n.Parts {
			if err := r.expression(&n.Parts[i]); err != nil {
				return err
			}
		}
	case *ast.RangeExpression:
		if err := r.expression(&n.Start); err != nil {
			return err
		}
		return r.expression(&n.End)
	case *ast.MatchExpression:
		if err := r.expression(&n.Subject); err != nil {
			return err
		}
		return r.clauses(n.Clauses)
	case *ast.RescueExpression:
		if err := r.expression(&n.MonitoredExpression); err != nil {
			return err
		}
		return r.clauses(n.Clauses)
	case *ast.EnsureExpression:
		if err := r.expression(&n.TryExpression); err != nil {
			return err
		}
		return r.block(n.EnsureBlock)
	case *ast.OrElseExpression:
		return r.resolveOrElse(n)
	case *ast.SpawnExpression:
		defer r.enterTask()()
		return r.expression(&n.Expression)
	case *ast.AwaitExpression:
		return r.expression(&n.Expression)
	case *ast.PropagationExpression:
		return r.expression(&n.Expression)
	case *ast.UnwrapExpression:
		return r.expression(&n.Expression)
	case *ast.BreakpointExpression:
		return r.breakpoint(n)
	case *ast.LoopExpression:
		return r.block(n.Body)
	case *ast.IteratorLiteral:
		r.push()
		defer r.pop()
		defer r.enterFunction()()
		n.Binding = r.bind(n.Binding, true)
		return r.statements(n.Body)
	}
	return nil
}

func (r *bindingResolver) clauses(clauses []*ast.MatchClause) error {
	for _, arm := range clauses {
		r.push()
		arm.Pattern = r.pattern(arm.Pattern, true)
		err := r.expression(&arm.Guard)
		if err == nil {
			err = r.expression(&arm.Body)
		}
		r.pop()
		if err != nil {
			return err
		}
	}
	return nil
}
