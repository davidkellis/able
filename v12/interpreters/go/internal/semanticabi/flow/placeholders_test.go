package flow

import (
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestPlaceholderFunctionPlanPreservesNestedCallFrameAndScopeBoundaries(
	t *testing.T,
) {
	nestedCall := ast.Call(
		"combine",
		ast.Call("mark", ast.Str("first"), ast.PlaceholderN(2)),
		ast.Int(3),
	)
	plan, ok, err := placeholderFunctionPlan(nestedCall)
	if err != nil {
		t.Fatal(err)
	}
	if !ok || plan.parameterCount != 2 {
		t.Fatalf("nested-call placeholder plan = %+v, %v", plan, ok)
	}

	for name, expression := range map[string]ast.Expression{
		"lambda":   ast.Lam(nil, ast.Placeholder()),
		"iterator": ast.NewIteratorLiteral([]ast.Statement{ast.Placeholder()}),
		"spawn":    ast.Spawn(ast.Placeholder()),
		"await":    ast.NewAwaitExpression(ast.Placeholder()),
	} {
		t.Run(name, func(t *testing.T) {
			if plan, ok, err := placeholderFunctionPlan(expression); err != nil || ok {
				t.Fatalf("scope-boundary plan = %+v, %v, %v", plan, ok, err)
			}
		})
	}

	pipe := ast.Bin("|>", ast.Int(5), ast.Bin("+", ast.Placeholder(), ast.Int(1)))
	if plan, ok, err := placeholderFunctionPlan(pipe); err != nil || ok {
		t.Fatalf("root-pipe plan = %+v, %v, %v", plan, ok, err)
	}
	nestedPipe := ast.Call("print", pipe)
	if plan, ok, err := placeholderFunctionPlan(nestedPipe); err != nil || ok {
		t.Fatalf("nested-pipe plan = %+v, %v, %v", plan, ok, err)
	}
}
