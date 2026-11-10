package interpreter

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// Assignments and match clauses must inspect the same concrete payload of an
// interface value and retain the same numeric compatibility rules.
func (i *Interpreter) assignmentTypedPatternValue(annotation ast.TypeExpression, value runtime.Value, env *runtime.Environment) (runtime.Value, error) {
	typeExpr := i.canonicalizeTypeExpressionCached(annotation, env, i.typeExpressionReferencesAliasCached(annotation))
	typeExpr = resolveRuntimeTypeBindings(typeExpr, env, make(map[string]struct{}))
	value, err := i.futureValueForExpectedType(typeExpr, value, env)
	if err != nil {
		return nil, err
	}
	if cachedSimpleTypeName(typeExpr) == "void" {
		return runtime.VoidValue{}, nil
	}
	if converted, handled, err := i.assignmentUnionValue(typeExpr, value, env); handled {
		return converted, err
	}
	if coerced, ok := i.matchTypedPatternValueInEnv(typeExpr, value, env); ok {
		return coerced, nil
	}
	actual := value.Kind().String()
	if actualExpr := i.typeExpressionFromValue(value); actualExpr != nil {
		actual = typeExpressionToString(actualExpr)
	}
	return nil, patternMismatchError{message: fmt.Sprintf("Typed pattern mismatch in assignment: expected %s, got %s", typeExpressionToString(typeExpr), actual)}
}

// Wildcards in runtime inference describe missing evidence. They cannot supply
// a conversion target for a dynamically inferred field or setter argument.
func assignmentTypeIsConcrete(expression ast.TypeExpression) bool {
	switch expression := expression.(type) {
	case nil, *ast.WildcardTypeExpression:
		return false
	case *ast.GenericTypeExpression:
		if !assignmentTypeIsConcrete(expression.Base) {
			return false
		}
		for _, argument := range expression.Arguments {
			if !assignmentTypeIsConcrete(argument) {
				return false
			}
		}
	case *ast.NullableTypeExpression:
		return assignmentTypeIsConcrete(expression.InnerType)
	case *ast.ResultTypeExpression:
		return assignmentTypeIsConcrete(expression.InnerType)
	case *ast.UnionTypeExpression:
		for _, member := range expression.Members {
			if !assignmentTypeIsConcrete(member) {
				return false
			}
		}
	case *ast.FunctionTypeExpression:
		if !assignmentTypeIsConcrete(expression.ReturnType) {
			return false
		}
		for _, parameter := range expression.ParamTypes {
			if !assignmentTypeIsConcrete(parameter) {
				return false
			}
		}
	}
	return true
}
