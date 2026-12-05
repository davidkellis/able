package flow

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

type placeholderFunctionSpec struct {
	parameterCount int
}

func placeholderFunctionPlan(
	expression ast.Expression,
) (placeholderFunctionSpec, bool, error) {
	if expression == nil {
		return placeholderFunctionSpec{}, false, nil
	}
	switch value := expression.(type) {
	case *ast.AssignmentExpression:
		return placeholderFunctionSpec{}, false, nil
	case *ast.LambdaExpression, *ast.IteratorLiteral,
		*ast.SpawnExpression, *ast.AwaitExpression:
		// These nodes establish their own expression scope. Placeholders in
		// their bodies belong to that scope and must not wrap the node itself.
		return placeholderFunctionSpec{}, false, nil
	case *ast.BinaryExpression:
		if value.Operator == "|>" || value.Operator == "|>>" {
			return placeholderFunctionSpec{}, false, nil
		}
	}
	highest := 0
	hasPlaceholder := false
	root := ast.Node(expression)
	pipeRHS := make(map[ast.Node]bool)
	ast.Walk(root, func(node ast.Node) bool {
		if node == root {
			return true
		}
		if pipe, ok := node.(*ast.BinaryExpression); ok &&
			(pipe.Operator == "|>" || pipe.Operator == "|>>") &&
			pipe.Right != nil {
			pipeRHS[pipe.Right] = true
		}
		return true
	})
	ast.Walk(root, func(node ast.Node) bool {
		if pipeRHS[node] {
			return false
		}
		if node != root {
			switch node.(type) {
			case *ast.LambdaExpression, *ast.IteratorLiteral, *ast.SpawnExpression,
				*ast.AwaitExpression:
				return false
			}
		}
		placeholder, ok := node.(*ast.PlaceholderExpression)
		if !ok {
			return true
		}
		hasPlaceholder = true
		index := 1
		if placeholder.Index != nil {
			index = *placeholder.Index
		}
		if index > highest {
			highest = index
		}
		return true
	})
	if !hasPlaceholder {
		return placeholderFunctionSpec{}, false, nil
	}
	if highest <= 0 {
		return placeholderFunctionSpec{}, false,
			fmt.Errorf("semanticabi flow: placeholder index must be positive")
	}
	if call, ok := expression.(*ast.FunctionCall); ok &&
		expressionHasPlaceholder(call.Callee) {
		argumentsHavePlaceholder := false
		for _, argument := range call.Arguments {
			if expressionHasPlaceholder(argument) {
				argumentsHavePlaceholder = true
				break
			}
		}
		if !argumentsHavePlaceholder {
			return placeholderFunctionSpec{}, false, nil
		}
	}
	return placeholderFunctionSpec{parameterCount: highest}, true, nil
}

func expressionHasPlaceholder(expression ast.Expression) bool {
	if expression == nil {
		return false
	}
	found := false
	root := ast.Node(expression)
	ast.Walk(root, func(node ast.Node) bool {
		if found {
			return false
		}
		if node != root {
			switch node.(type) {
			case *ast.LambdaExpression, *ast.IteratorLiteral,
				*ast.SpawnExpression, *ast.AwaitExpression:
				return false
			}
		}
		if _, ok := node.(*ast.PlaceholderExpression); ok {
			found = true
			return false
		}
		return true
	})
	return found
}

func (lower *lowerer) lowerPlaceholderCallable(
	expression ast.Expression,
	plan placeholderFunctionSpec,
) (uint32, error) {
	parameters := make([]*ast.FunctionParameter, plan.parameterCount)
	names := make([]string, plan.parameterCount)
	for index := range parameters {
		name := fmt.Sprintf("__able_placeholder_%d", index+1)
		names[index] = name
		parameters[index] = ast.Param(name, ast.Ty("dynamic"))
	}
	lambda := ast.Lam(parameters, expression)
	return lower.lowerLambdaWithPlaceholders(lambda, names)
}

func (lower *lowerer) lowerPlaceholder(
	placeholder *ast.PlaceholderExpression,
) (uint32, error) {
	index := 1
	if placeholder != nil && placeholder.Index != nil {
		index = *placeholder.Index
	}
	if index <= 0 || index > len(lower.placeholderParameters) {
		return 0, fmt.Errorf(
			"semanticabi flow: placeholder @%d is outside callable arity %d",
			index,
			len(lower.placeholderParameters),
		)
	}
	binding, ok := lower.lookup(lower.placeholderParameters[index-1])
	if !ok {
		return 0, fmt.Errorf(
			"semanticabi flow: placeholder @%d has no parameter binding",
			index,
		)
	}
	return binding.register, nil
}
