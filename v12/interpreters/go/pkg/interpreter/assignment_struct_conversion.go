package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func assignmentMismatchResult(err error) (runtime.Value, error) {
	if message, mismatch := asPatternMismatch(err); mismatch {
		return runtime.ErrorValue{Message: message}, nil
	}
	return nil, err
}

func (i *Interpreter) convertStructFieldAssignment(inst *runtime.StructInstanceValue, member ast.Expression, value runtime.Value, env *runtime.Environment) (runtime.Value, error) {
	if inst.Definition == nil || inst.Definition.Node == nil {
		return value, nil
	}
	definition := inst.Definition.Node
	index := -1
	switch field := member.(type) {
	case *ast.IntegerLiteral:
		if field.Value != nil && field.Value.IsInt64() {
			index = int(field.Value.Int64())
		}
	case *ast.Identifier:
		for position, declared := range definition.Fields {
			if declared != nil && declared.Name != nil && declared.Name.Name == field.Name {
				index = position
				break
			}
		}
	}
	if index < 0 || index >= len(definition.Fields) || definition.Fields[index] == nil {
		return value, nil
	}
	annotation := definition.Fields[index].FieldType
	if annotation == nil {
		return value, nil
	}
	if len(definition.GenericParams) != 0 {
		arguments := i.resolvedStructInstanceTypeArguments(inst)
		bindings := make(map[string]ast.TypeExpression, len(arguments))
		for index, param := range definition.GenericParams {
			if index < len(arguments) && param != nil && param.Name != nil {
				bindings[param.Name.Name] = arguments[index]
			}
		}
		annotation = substituteTypeParamsWithMap(annotation, bindings)
	}
	if !assignmentTypeIsConcrete(annotation) {
		return value, nil
	}
	return i.assignmentTypedPatternValue(annotation, bytecodeMaterializeRawValue(bytecodeSlotReadValue(value)), env)
}
