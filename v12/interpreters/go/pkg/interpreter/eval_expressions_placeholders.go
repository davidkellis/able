package interpreter

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

type placeholderPlan struct {
	paramCount int
}

type placeholderAnalyzer struct {
	highestExplicit int
	hasPlaceholder  bool
}

func expressionContainsPlaceholder(expr ast.Expression) bool {
	if expr == nil {
		return false
	}
	switch e := expr.(type) {
	case *ast.PlaceholderExpression:
		return true
	case *ast.BinaryExpression:
		return expressionContainsPlaceholder(e.Left) || expressionContainsPlaceholder(e.Right)
	case *ast.UnaryExpression:
		return expressionContainsPlaceholder(e.Operand)
	case *ast.TypeCastExpression:
		return expressionContainsPlaceholder(e.Expression)
	case *ast.FunctionCall:
		if expressionContainsPlaceholder(e.Callee) {
			return true
		}
		for _, arg := range e.Arguments {
			if expressionContainsPlaceholder(arg) {
				return true
			}
		}
		return false
	case *ast.MemberAccessExpression:
		if expressionContainsPlaceholder(e.Object) {
			return true
		}
		if memberExpr, ok := e.Member.(ast.Expression); ok {
			return expressionContainsPlaceholder(memberExpr)
		}
		return false
	case *ast.ImplicitMemberExpression:
		return false
	case *ast.IndexExpression:
		return expressionContainsPlaceholder(e.Object) || expressionContainsPlaceholder(e.Index)
	case *ast.BlockExpression:
		for _, stmt := range e.Body {
			if statementContainsPlaceholder(stmt) {
				return true
			}
		}
		return false
	case *ast.LoopExpression:
		if e.Body == nil {
			return false
		}
		return expressionContainsPlaceholder(e.Body)
	case *ast.AssignmentExpression:
		if expressionContainsPlaceholder(e.Right) {
			return true
		}
		if targetExpr, ok := e.Left.(ast.Expression); ok {
			return expressionContainsPlaceholder(targetExpr)
		}
		return false
	case *ast.StringInterpolation:
		for _, part := range e.Parts {
			if expressionContainsPlaceholder(part) {
				return true
			}
		}
		return false
	case *ast.StructLiteral:
		for _, field := range e.Fields {
			if field != nil && expressionContainsPlaceholder(field.Value) {
				return true
			}
		}
		for _, src := range e.FunctionalUpdateSources {
			if expressionContainsPlaceholder(src) {
				return true
			}
		}
		return false
	case *ast.ArrayLiteral:
		for _, el := range e.Elements {
			if expressionContainsPlaceholder(el) {
				return true
			}
		}
		return false
	case *ast.RangeExpression:
		return expressionContainsPlaceholder(e.Start) || expressionContainsPlaceholder(e.End)
	case *ast.MatchExpression:
		if expressionContainsPlaceholder(e.Subject) {
			return true
		}
		for _, clause := range e.Clauses {
			if clause == nil {
				continue
			}
			if clause.Guard != nil && expressionContainsPlaceholder(clause.Guard) {
				return true
			}
			if expressionContainsPlaceholder(clause.Body) {
				return true
			}
		}
		return false
	case *ast.OrElseExpression:
		return expressionContainsPlaceholder(e.Expression) || expressionContainsPlaceholder(e.Handler)
	case *ast.RescueExpression:
		if expressionContainsPlaceholder(e.MonitoredExpression) {
			return true
		}
		for _, clause := range e.Clauses {
			if clause == nil {
				continue
			}
			if clause.Guard != nil && expressionContainsPlaceholder(clause.Guard) {
				return true
			}
			if expressionContainsPlaceholder(clause.Body) {
				return true
			}
		}
		return false
	case *ast.EnsureExpression:
		return expressionContainsPlaceholder(e.TryExpression) || expressionContainsPlaceholder(e.EnsureBlock)
	case *ast.IfExpression:
		if expressionContainsPlaceholder(e.IfCondition) || expressionContainsPlaceholder(e.IfBody) {
			return true
		}
		for _, clause := range e.ElseIfClauses {
			if clause == nil {
				continue
			}
			if expressionContainsPlaceholder(clause.Condition) {
				return true
			}
			if expressionContainsPlaceholder(clause.Body) {
				return true
			}
		}
		if e.ElseBody != nil && expressionContainsPlaceholder(e.ElseBody) {
			return true
		}
		return false
	case *ast.IteratorLiteral:
		return false
	case *ast.LambdaExpression:
		return false
	case *ast.SpawnExpression, *ast.AwaitExpression:
		return false
	case *ast.Identifier,
		*ast.IntegerLiteral,
		*ast.FloatLiteral,
		*ast.BooleanLiteral,
		*ast.StringLiteral,
		*ast.CharLiteral,
		*ast.NilLiteral:
		return false
	default:
		return false
	}
}

func statementContainsPlaceholder(stmt ast.Statement) bool {
	if stmt == nil {
		return false
	}
	if expr, ok := stmt.(ast.Expression); ok {
		return expressionContainsPlaceholder(expr)
	}
	switch s := stmt.(type) {
	case *ast.ReturnStatement:
		if s.Argument != nil {
			return expressionContainsPlaceholder(s.Argument)
		}
	case *ast.RaiseStatement:
		if s.Expression != nil {
			return expressionContainsPlaceholder(s.Expression)
		}
	case *ast.ForLoop:
		if expressionContainsPlaceholder(s.Iterable) {
			return true
		}
		return expressionContainsPlaceholder(s.Body)
	case *ast.WhileLoop:
		if expressionContainsPlaceholder(s.Condition) {
			return true
		}
		return expressionContainsPlaceholder(s.Body)
	case *ast.BreakStatement:
		if s.Value != nil {
			return expressionContainsPlaceholder(s.Value)
		}
	case *ast.ContinueStatement:
		return false
	case *ast.YieldStatement:
		if s.Expression != nil {
			return expressionContainsPlaceholder(s.Expression)
		}
	case *ast.PreludeStatement, *ast.ExternFunctionBody, *ast.ImportStatement, *ast.DynImportStatement, *ast.PackageStatement:
		return false
	default:
		return false
	}
	return false
}

func analyzePlaceholderExpression(expr ast.Expression) (placeholderPlan, bool, error) {
	analyzer := &placeholderAnalyzer{}
	if err := analyzer.visitExpression(expr, true); err != nil {
		return placeholderPlan{}, false, err
	}
	if !analyzer.hasPlaceholder {
		return placeholderPlan{}, false, nil
	}
	paramCount := analyzer.highestExplicit
	if paramCount == 0 {
		paramCount = 1
	}
	return placeholderPlan{
		paramCount: paramCount,
	}, true, nil
}

type placeholderClosure struct {
	interpreter *Interpreter
	expression  ast.Expression
	env         *runtime.Environment
	plan        placeholderPlan
	bytecode    *bytecodeProgram
}

func extractFunctionGenerics(funcNode ast.Node) ([]*ast.GenericParameter, []*ast.WhereClauseConstraint) {
	switch fn := funcNode.(type) {
	case *ast.FunctionDefinition:
		return fn.GenericParams, fn.WhereClause
	case *ast.LambdaExpression:
		return fn.GenericParams, fn.WhereClause
	default:
		return nil, nil
	}
}

func extractFunctionParams(funcNode ast.Node) []*ast.FunctionParameter {
	switch fn := funcNode.(type) {
	case *ast.FunctionDefinition:
		return fn.Params
	case *ast.LambdaExpression:
		return fn.Params
	default:
		return nil
	}
}

func functionNameForErrors(funcNode ast.Node) string {
	switch fn := funcNode.(type) {
	case *ast.FunctionDefinition:
		if fn.ID != nil && fn.ID.Name != "" {
			return fn.ID.Name
		}
	case *ast.LambdaExpression:
		return "(lambda)"
	}
	return "(lambda)"
}

func (i *Interpreter) evaluatePlaceholderExpression(expr *ast.PlaceholderExpression, env *runtime.Environment) (runtime.Value, error) {
	state := i.stateFromEnv(env)
	frame, ok := state.currentPlaceholderFrame()
	if !ok {
		return nil, fmt.Errorf("Expression placeholder used outside of placeholder lambda")
	}
	idx := 1
	if expr.Index != nil {
		idx = *expr.Index
	}
	val, err := frame.valueAt(idx)
	if err != nil {
		return nil, err
	}
	if val == nil {
		return runtime.NilValue{}, nil
	}
	return val, nil
}

func (i *Interpreter) tryBuildPlaceholderFunction(node ast.Expression, env *runtime.Environment) (runtime.Value, bool, error) {
	return i.tryBuildPlaceholderFunctionWithState(node, env, i.stateFromEnv(env))
}

func (i *Interpreter) tryBuildPlaceholderFunctionWithState(node ast.Expression, env *runtime.Environment, state *evalState) (runtime.Value, bool, error) {
	if state.hasPlaceholderFrame() {
		return nil, false, nil
	}
	switch expr := node.(type) {
	case *ast.AssignmentExpression:
		return nil, false, nil
	case *ast.BinaryExpression:
		if expr.Operator == "|>" || expr.Operator == "|>>" {
			return nil, false, nil
		}
	}
	plan, ok, err := analyzePlaceholderExpression(node)
	if err != nil {
		return nil, false, err
	}
	if !ok {
		return nil, false, nil
	}
	if call, isCall := node.(*ast.FunctionCall); isCall {
		calleeHas := expressionContainsPlaceholder(call.Callee)
		argsHave := false
		for _, arg := range call.Arguments {
			if expressionContainsPlaceholder(arg) {
				argsHave = true
				break
			}
		}
		if calleeHas && !argsHave && !ast.PlaceholderReceiver(call.Callee) {
			return nil, false, nil
		}
	}
	closure := &placeholderClosure{
		interpreter: i,
		expression:  node,
		env:         env,
		plan:        plan,
	}
	fn := runtime.NativeFunctionValue{
		Name:  "<placeholder>",
		Arity: plan.paramCount,
		Impl: func(_ *runtime.NativeCallContext, args []runtime.Value) (runtime.Value, error) {
			return closure.invoke(args)
		},
	}
	return fn, true, nil
}

func (p *placeholderAnalyzer) visitExpression(expr ast.Expression, root bool) error {
	if expr == nil {
		return nil
	}
	switch e := expr.(type) {
	case *ast.PlaceholderExpression:
		p.hasPlaceholder = true
		idx := 1
		if e.Index != nil {
			idx = *e.Index
		}
		if idx <= 0 {
			return fmt.Errorf("Placeholder index must be positive, found @%d", idx)
		}
		if idx > p.highestExplicit {
			p.highestExplicit = idx
		}
	case *ast.BinaryExpression:
		if e.Operator == "|>" || e.Operator == "|>>" {
			return nil
		}
		if err := p.visitExpression(e.Left, false); err != nil {
			return err
		}
		return p.visitExpression(e.Right, false)
	case *ast.UnaryExpression:
		return p.visitExpression(e.Operand, false)
	case *ast.FunctionCall:
		if !root {
			return nil
		}
		if err := p.visitExpression(e.Callee, false); err != nil {
			return err
		}
		for _, arg := range e.Arguments {
			if err := p.visitExpression(arg, false); err != nil {
				return err
			}
		}
		return nil
	case *ast.MemberAccessExpression:
		if err := p.visitExpression(e.Object, false); err != nil {
			return err
		}
		if memberExpr, ok := e.Member.(ast.Expression); ok {
			return p.visitExpression(memberExpr, false)
		}
		return nil
	case *ast.ImplicitMemberExpression:
		return nil
	case *ast.IndexExpression:
		if err := p.visitExpression(e.Object, false); err != nil {
			return err
		}
		return p.visitExpression(e.Index, false)
	case *ast.BlockExpression:
		for _, stmt := range e.Body {
			if err := p.visitStatement(stmt); err != nil {
				return err
			}
		}
		return nil
	case *ast.AssignmentExpression:
		if err := p.visitExpression(e.Right, false); err != nil {
			return err
		}
		if targetExpr, ok := e.Left.(ast.Expression); ok {
			return p.visitExpression(targetExpr, false)
		}
		return nil
	case *ast.StringInterpolation:
		for _, part := range e.Parts {
			if err := p.visitExpression(part, false); err != nil {
				return err
			}
		}
		return nil
	case *ast.StructLiteral:
		for _, field := range e.Fields {
			if field != nil {
				if err := p.visitExpression(field.Value, false); err != nil {
					return err
				}
			}
		}
		for _, src := range e.FunctionalUpdateSources {
			if err := p.visitExpression(src, false); err != nil {
				return err
			}
		}
		return nil
	case *ast.ArrayLiteral:
		for _, el := range e.Elements {
			if err := p.visitExpression(el, false); err != nil {
				return err
			}
		}
		return nil
	case *ast.RangeExpression:
		if err := p.visitExpression(e.Start, false); err != nil {
			return err
		}
		return p.visitExpression(e.End, false)
	case *ast.MatchExpression:
		if err := p.visitExpression(e.Subject, false); err != nil {
			return err
		}
		for _, clause := range e.Clauses {
			if clause == nil {
				continue
			}
			if clause.Guard != nil {
				if err := p.visitExpression(clause.Guard, false); err != nil {
					return err
				}
			}
			if err := p.visitExpression(clause.Body, false); err != nil {
				return err
			}
		}
		return nil
	case *ast.OrElseExpression:
		if err := p.visitExpression(e.Expression, false); err != nil {
			return err
		}
		return p.visitExpression(e.Handler, false)
	case *ast.RescueExpression:
		if err := p.visitExpression(e.MonitoredExpression, false); err != nil {
			return err
		}
		for _, clause := range e.Clauses {
			if clause == nil {
				continue
			}
			if clause.Guard != nil {
				if err := p.visitExpression(clause.Guard, false); err != nil {
					return err
				}
			}
			if err := p.visitExpression(clause.Body, false); err != nil {
				return err
			}
		}
		return nil
	case *ast.EnsureExpression:
		if err := p.visitExpression(e.TryExpression, false); err != nil {
			return err
		}
		return p.visitExpression(e.EnsureBlock, false)
	case *ast.IfExpression:
		if err := p.visitExpression(e.IfCondition, false); err != nil {
			return err
		}
		if err := p.visitExpression(e.IfBody, false); err != nil {
			return err
		}
		for _, clause := range e.ElseIfClauses {
			if clause == nil {
				continue
			}
			if err := p.visitExpression(clause.Condition, false); err != nil {
				return err
			}
			if err := p.visitExpression(clause.Body, false); err != nil {
				return err
			}
		}
		if e.ElseBody != nil {
			if err := p.visitExpression(e.ElseBody, false); err != nil {
				return err
			}
		}
		return nil
	case *ast.IteratorLiteral:
		return nil
	case *ast.LambdaExpression:
		return nil
	case *ast.SpawnExpression, *ast.AwaitExpression:
		return nil
	case *ast.Identifier,
		*ast.IntegerLiteral,
		*ast.FloatLiteral,
		*ast.BooleanLiteral,
		*ast.StringLiteral,
		*ast.CharLiteral,
		*ast.NilLiteral:
		return nil
	default:
		return nil
	}
	return nil
}

func (p *placeholderAnalyzer) visitStatement(stmt ast.Statement) error {
	if stmt == nil {
		return nil
	}
	if expr, ok := stmt.(ast.Expression); ok {
		return p.visitExpression(expr, false)
	}
	switch s := stmt.(type) {
	case *ast.ReturnStatement:
		if s.Argument != nil {
			return p.visitExpression(s.Argument, false)
		}
	case *ast.RaiseStatement:
		if s.Expression != nil {
			return p.visitExpression(s.Expression, false)
		}
	case *ast.ForLoop:
		if err := p.visitExpression(s.Iterable, false); err != nil {
			return err
		}
		return p.visitExpression(s.Body, false)
	case *ast.WhileLoop:
		if err := p.visitExpression(s.Condition, false); err != nil {
			return err
		}
		return p.visitExpression(s.Body, false)
	case *ast.BreakStatement:
		if s.Value != nil {
			return p.visitExpression(s.Value, false)
		}
	case *ast.ContinueStatement:
		return nil
	case *ast.YieldStatement:
		if s.Expression != nil {
			return p.visitExpression(s.Expression, false)
		}
	case *ast.PreludeStatement, *ast.ExternFunctionBody, *ast.ImportStatement, *ast.DynImportStatement, *ast.PackageStatement:
		return nil
	default:
		return nil
	}
	return nil
}

func (p *placeholderClosure) invoke(args []runtime.Value) (runtime.Value, error) {
	if len(args) != p.plan.paramCount {
		return nil, fmt.Errorf("Placeholder lambda expects %d arguments, got %d", p.plan.paramCount, len(args))
	}
	callEnv := runtime.NewEnvironment(p.env)
	state := p.interpreter.stateFromEnv(callEnv)
	state.pushPlaceholderFrame(p.plan.paramCount, args)
	defer state.popPlaceholderFrame()
	var result runtime.Value
	var err error
	if p.bytecode != nil {
		vm := p.interpreter.acquireBytecodeVM(callEnv)
		defer p.interpreter.releaseBytecodeVM(vm)
		result, err = vm.run(p.bytecode)
	} else {
		result, err = p.interpreter.evaluateExpression(p.expression, callEnv)
	}
	if err != nil {
		return nil, err
	}
	if result == nil {
		return runtime.NilValue{}, nil
	}
	return result, nil
}
