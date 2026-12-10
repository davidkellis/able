package interpreter

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

type placeholderPlan struct {
	paramCount int
	// callableArgs are arguments of the lambda's root call that are lambdas of
	// their own; evaluating one inside the body builds a new lambda.
	callableArgs []ast.Expression
}

func analyzePlaceholderExpression(expr ast.Expression) (placeholderPlan, bool, error) {
	arity, ok, err := ast.PlaceholderLambdaArity(expr)
	if err != nil || !ok {
		return placeholderPlan{}, false, err
	}
	return placeholderPlan{paramCount: arity, callableArgs: ast.PlaceholderCallableArguments(expr)}, true, nil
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
	frame, ok := state.activePlaceholderFrame(env)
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
	if _, active := state.activePlaceholderFrame(env); active {
		return nil, false, nil
	}
	return i.buildPlaceholderFunction(node, env)
}

// placeholderCallableArgument builds the lambda for an argument of the current
// placeholder lambda's root call whose parameter expects a function.
func (i *Interpreter) placeholderCallableArgument(node ast.Expression, env *runtime.Environment, state *evalState) (runtime.Value, bool, error) {
	frame, ok := state.activePlaceholderFrame(env)
	if !ok || len(frame.callableArgs) == 0 {
		return nil, false, nil
	}
	for _, arg := range frame.callableArgs {
		if arg == node {
			return i.buildPlaceholderFunction(node, env)
		}
	}
	return nil, false, nil
}

func (i *Interpreter) buildPlaceholderFunction(node ast.Expression, env *runtime.Environment) (runtime.Value, bool, error) {
	plan, ok, err := analyzePlaceholderExpression(node)
	if err != nil || !ok {
		return nil, false, err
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

func (p *placeholderClosure) invoke(args []runtime.Value) (runtime.Value, error) {
	if len(args) != p.plan.paramCount {
		return nil, fmt.Errorf("Placeholder lambda expects %d arguments, got %d", p.plan.paramCount, len(args))
	}
	callEnv := runtime.NewEnvironment(p.env)
	state := p.interpreter.stateFromEnv(callEnv)
	state.pushPlaceholderFrame(p.plan.paramCount, args, p.plan.callableArgs, callEnv)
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

// activePlaceholderFrame is the placeholder lambda whose body env is
// evaluating in. A function called from that body runs in its own scope, so
// the lambda's parameters are not in effect there (spec 7.6.3) and `@` in the
// function's body starts a lambda of its own.
func (s *evalState) activePlaceholderFrame(env *runtime.Environment) (*placeholderFrame, bool) {
	frame, ok := s.currentPlaceholderFrame()
	if !ok || frame.env == nil {
		return frame, ok
	}
	for scope := env; scope != nil; scope = scope.Parent() {
		if scope == frame.env {
			return frame, true
		}
	}
	return nil, false
}
