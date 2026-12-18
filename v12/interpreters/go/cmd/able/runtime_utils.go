package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/interpreter"
	"able/interpreter-go/pkg/runtime"
)

func registerPrint(interp *interpreter.Interpreter) {
	printFn := runtime.NativeFunctionValue{
		Name:  "print",
		Arity: 1,
		Impl: func(_ *runtime.NativeCallContext, args []runtime.Value) (runtime.Value, error) {
			var parts []string
			for _, arg := range args {
				parts = append(parts, formatRuntimeValue(interp, arg))
			}
			fmt.Fprintln(os.Stdout, strings.Join(parts, " "))
			return runtime.VoidValue{}, nil
		},
	}
	interp.GlobalEnvironment().Define("print", printFn)
}

func isArrayStructInstance(v *runtime.StructInstanceValue) bool {
	if v == nil {
		return false
	}
	if v.Definition != nil && v.Definition.Node != nil && v.Definition.Node.ID != nil {
		name := v.Definition.Node.ID.Name
		if name == "Array" || strings.HasSuffix(name, ".Array") {
			return true
		}
	}
	_, hasHandle := v.Fields["storage_handle"]
	_, hasLength := v.Fields["length"]
	_, hasCapacity := v.Fields["capacity"]
	return hasHandle && hasLength && hasCapacity
}

func isCallableRuntimeValue(val runtime.Value) bool {
	if runtime.IsFunctionLike(val) {
		return true
	}
	switch val.(type) {
	case runtime.NativeFunctionValue, *runtime.NativeFunctionValue:
		return true
	case runtime.BoundMethodValue, *runtime.BoundMethodValue:
		return true
	case runtime.NativeBoundMethodValue, *runtime.NativeBoundMethodValue:
		return true
	case runtime.PartialFunctionValue, *runtime.PartialFunctionValue:
		return true
	default:
		return false
	}
}

func formatRuntimeValue(interp *interpreter.Interpreter, val runtime.Value) string {
	if val == nil {
		return "<nil>"
	}
	if isCallableRuntimeValue(val) {
		return "<function>"
	}
	switch v := val.(type) {
	case *runtime.HostHandleValue:
		return v.Display()
	case runtime.StringValue:
		return v.Val
	case runtime.BoolValue:
		if v.Val {
			return "true"
		}
		return "false"
	case runtime.IntegerValue:
		return v.String()
	case runtime.FloatValue:
		return runtime.FormatFloatDisplay(v.Val, v.TypeSuffix)
	case runtime.CharValue:
		return string(v.Val)
	case runtime.NilValue:
		return "nil"
	case runtime.StructDefinitionValue:
		if v.Node != nil && v.Node.Kind == ast.StructKindSingleton && v.Node.ID != nil {
			if interp != nil {
				if rendered, err := interp.Stringify(v, nil); err == nil && rendered != "" {
					return rendered
				}
			}
			return v.Node.ID.Name + " { }"
		}
		return fmt.Sprintf("<%s>", v.Kind())
	case *runtime.StructDefinitionValue:
		if v != nil && v.Node != nil && v.Node.Kind == ast.StructKindSingleton && v.Node.ID != nil {
			if interp != nil {
				if rendered, err := interp.Stringify(v, nil); err == nil && rendered != "" {
					return rendered
				}
			}
			return v.Node.ID.Name + " { }"
		}
		return fmt.Sprintf("<%s>", v.Kind())
	case *runtime.ArrayValue:
		elements := v.Elements
		if interp != nil {
			// An array built in the store (an extern result) has no element view yet.
			if values, err := interp.ArrayElements(v); err == nil {
				elements = values
			}
		}
		elems := make([]string, len(elements))
		for i, el := range elements {
			elems[i] = formatRuntimeValue(interp, el)
		}
		return "[" + strings.Join(elems, ", ") + "]"
	case *runtime.StructInstanceValue:
		if isArrayStructInstance(v) {
			if h, ok := v.Fields["storage_handle"]; ok {
				if hv, ok := h.(runtime.IntegerValue); ok {
					if handle, ok := hv.ToInt64(); ok {
						state, err := runtime.ArrayStoreState(handle)
						if err == nil {
							elems := make([]string, len(state.Values))
							for i, el := range state.Values {
								elems[i] = formatRuntimeValue(interp, el)
							}
							return "[" + strings.Join(elems, ", ") + "]"
						}
					}
				}
			}
		}
		if interp != nil {
			if rendered, err := interp.Stringify(v, nil); err == nil && rendered != "" {
				return rendered
			}
		}
		name := "Struct"
		if v.Definition != nil && v.Definition.Node != nil && v.Definition.Node.ID != nil {
			name = v.Definition.Node.ID.Name
		}
		keys := make([]string, 0, len(v.Fields))
		for k := range v.Fields {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		fields := make([]string, len(keys))
		for i, k := range keys {
			fields[i] = k + ": " + formatRuntimeValue(interp, v.Fields[k])
		}
		return name + " { " + strings.Join(fields, ", ") + " }"
	case runtime.ErrorValue:
		return v.Message
	case *runtime.InterfaceValue:
		if interp != nil {
			if rendered, err := interp.Stringify(v, nil); err == nil && rendered != "" {
				return rendered
			}
		}
		if v.Interface != nil && v.Interface.Node != nil && v.Interface.Node.ID != nil {
			return "<interface " + v.Interface.Node.ID.Name + ">"
		}
		return "<interface>"
	default:
		return fmt.Sprintf("<%s>", v.Kind())
	}
}
