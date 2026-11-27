package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func arrayAssignmentElementType(annotation ast.TypeExpression) ast.TypeExpression {
	array, ok := annotation.(*ast.GenericTypeExpression)
	if !ok || len(array.Arguments) != 1 || normalizeKernelAliasName(cachedSimpleTypeName(array.Base)) != "Array" {
		return nil
	}
	return array.Arguments[0]
}

func (i *Interpreter) assignmentDestinationType(target ast.AssignmentTarget, env *runtime.Environment) ast.TypeExpression {
	if checked := i.staticAssignmentDestinationType(target); checked != nil {
		return checked
	}
	indexed, ok := target.(*ast.IndexExpression)
	if !ok || env == nil {
		return nil
	}
	name, ok := indexed.Object.(*ast.Identifier)
	if !ok {
		return nil
	}
	return arrayAssignmentElementType(env.BindingType(name.Name))
}

// An unchecked index conversion inferred from a binding annotation is an
// Array element check. Checked destinations retain the existing conversion.
func (i *Interpreter) assignmentConversionIsSoft(target ast.AssignmentTarget) bool {
	if _, pattern := target.(ast.Pattern); pattern {
		return false
	}
	return i.staticAssignmentDestinationType(target) != nil
}
