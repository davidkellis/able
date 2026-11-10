package interpreter

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func (i *Interpreter) assignmentUnionMembers(expr ast.TypeExpression) []ast.TypeExpression {
	switch target := expr.(type) {
	case *ast.UnionTypeExpression:
		return target.Members
	case *ast.NullableTypeExpression:
		return []ast.TypeExpression{ast.Ty("nil"), target.InnerType}
	case *ast.ResultTypeExpression:
		return []ast.TypeExpression{ast.Ty("Error"), target.InnerType}
	case *ast.SimpleTypeExpression:
		if target.Name != nil {
			if definition := i.unionDefinitions[target.Name.Name]; definition != nil && definition.Node != nil && len(definition.Node.GenericParams) == 0 {
				return definition.Node.Variants
			}
		}
	case *ast.GenericTypeExpression:
		if expanded, ok := i.expandGenericNamedUnionType(target); ok {
			return expanded.(*ast.UnionTypeExpression).Members
		}
	}
	return nil
}

func (i *Interpreter) assignmentUnionValue(target ast.TypeExpression, value runtime.Value, env *runtime.Environment) (runtime.Value, bool, error) {
	if !assignmentTypeIsConcrete(target) {
		return nil, false, nil
	}
	members := i.assignmentUnionMembers(target)
	if len(members) == 0 {
		return nil, false, nil
	}
	members = i.flattenAssignmentUnionMembers(members, make(map[string]bool), nil)
	actual := i.typeExpressionFromValue(unwrapInterfaceValue(value))
	for _, member := range members {
		if actual != nil && typeExpressionsEqual(actual, member) {
			converted, err := i.assignmentTypedPatternValue(member, value, env)
			return converted, true, err
		}
	}
	var selected ast.TypeExpression
	for _, member := range members {
		if _, matched := i.matchTypedPatternValueInEnv(member, value, env); matched {
			if selected != nil {
				return nil, true, patternMismatchError{message: fmt.Sprintf("Ambiguous assignment conversion to %s", typeExpressionToString(target))}
			}
			selected = member
		}
	}
	if selected == nil {
		return nil, true, patternMismatchError{message: fmt.Sprintf("Typed pattern mismatch in assignment: expected %s, got %s", typeExpressionToString(target), typeExpressionToString(actual))}
	}
	converted, err := i.assignmentTypedPatternValue(selected, value, env)
	return converted, true, err
}

func (i *Interpreter) flattenAssignmentUnionMembers(members []ast.TypeExpression, seen map[string]bool, flat []ast.TypeExpression) []ast.TypeExpression {
	for _, member := range members {
		name := typeExpressionToString(member)
		if seen[name] {
			continue
		}
		seen[name] = true
		if nested := i.assignmentUnionMembers(member); len(nested) != 0 {
			flat = i.flattenAssignmentUnionMembers(nested, seen, flat)
		} else {
			flat = append(flat, member)
		}
	}
	return flat
}
