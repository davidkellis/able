package interpreter

import (
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// Match the CLI's recursive Array rendering in shared source/AST fixture runs.
// Reuse the runtime's Array conversion for native and kernel-backed views.
func (i *Interpreter) fixturePrintText(value runtime.Value) string {
	if runtime.IsFunctionLike(value) {
		return "<function>"
	}
	switch v := value.(type) {
	case runtime.NativeFunctionValue, *runtime.NativeFunctionValue, runtime.BoundMethodValue, *runtime.BoundMethodValue, runtime.NativeBoundMethodValue, *runtime.NativeBoundMethodValue, runtime.PartialFunctionValue, *runtime.PartialFunctionValue:
		return "<function>"
	case runtime.CharValue:
		return string(v.Val)
	case runtime.ErrorValue:
		return v.Message
	case runtime.StructDefinitionValue:
		if v.Node != nil && v.Node.Kind == ast.StructKindSingleton {
			if text, ok := i.singletonPrintText(v); ok {
				return text
			}
			return valueToString(v)
		}
	case *runtime.StructDefinitionValue:
		if v != nil && v.Node != nil && v.Node.Kind == ast.StructKindSingleton {
			if text, ok := i.singletonPrintText(v); ok {
				return text
			}
			return valueToString(v)
		}
	case *runtime.ArrayValue, *runtime.StructInstanceValue:
		if array, err := i.toArrayValue(value); err == nil {
			if elements, err := i.ArrayElements(array); err == nil {
				parts := make([]string, len(elements))
				for index, element := range elements {
					parts[index] = i.fixturePrintText(element)
				}
				return "[" + strings.Join(parts, ", ") + "]"
			}
		}
		if instance, ok := value.(*runtime.StructInstanceValue); ok {
			if text, ok := i.errorDisplayText(instance); ok {
				return text
			}
			return structInstanceToString(instance)
		}
	case *runtime.InterfaceValue:
		if instance, ok := v.Underlying.(*runtime.StructInstanceValue); ok {
			if text, ok := i.errorDisplayText(instance); ok {
				return text
			}
		}
		if text, ok := i.singletonPrintText(v.Underlying); ok {
			return text
		}
	}
	return formatRuntimeValue(value)
}
