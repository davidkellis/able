package interpreter

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func (i *Interpreter) stringifyValue(val runtime.Value, env *runtime.Environment) (string, error) {
	_ = env
	if inst, ok := val.(*runtime.StructInstanceValue); ok {
		if str, err := i.coerceStringValue(inst); err == nil {
			return str, nil
		}
		if str, ok := i.stringifyArrayStruct(inst); ok {
			return str, nil
		}
		if str, ok := i.invokeStructToString(inst); ok {
			return str, nil
		}
		if str, ok := i.errorMessageText(inst); ok {
			return str, nil
		}
	}
	if iface, ok := val.(*runtime.InterfaceValue); ok && iface != nil {
		if inst, ok := iface.Underlying.(*runtime.StructInstanceValue); ok {
			if str, ok := i.errorDisplayText(inst); ok {
				return str, nil
			}
		}
		if str, ok := i.singletonPrintText(iface.Underlying); ok {
			return str, nil
		}
	}
	if str, ok := i.singletonPrintText(val); ok {
		return str, nil
	}
	return valueToString(val), nil
}

// singletonPrintText prints a singleton struct value (`struct Done {}`) that
// implements Display through to_string, or one that implements Error through
// its message (spec print rules).
func (i *Interpreter) singletonPrintText(val runtime.Value) (string, bool) {
	var node *ast.StructDefinition
	switch def := val.(type) {
	case *runtime.StructDefinitionValue:
		if def != nil {
			node = def.Node
		}
	case runtime.StructDefinitionValue:
		node = def.Node
	}
	if node == nil || node.Kind != ast.StructKindSingleton {
		return "", false
	}
	call := func(view runtime.Value, method string) (string, bool) {
		member, err := i.memberAccessOnValue(view, ast.NewIdentifier(method), i.global)
		if err != nil {
			return "", false
		}
		out, err := i.callCallableValue(member, nil, i.global, nil)
		text, ok := out.(runtime.StringValue)
		return text.Val, ok && err == nil
	}
	for _, name := range []string{"Display", "able.core.interfaces.Display"} {
		if view, err := i.coerceToInterfaceValue(name, val, nil); err == nil {
			if text, ok := call(view, "to_string"); ok {
				return text, true
			}
		}
	}
	if view, err := i.coerceToErrorInterfaceValue(val); err == nil {
		return call(view, "message")
	}
	return "", false
}

// errorDisplayText prints an Error struct as print does: through Display when
// it has one, otherwise as its message.
func (i *Interpreter) errorDisplayText(inst *runtime.StructInstanceValue) (string, bool) {
	message, ok := i.errorMessageText(inst)
	if !ok {
		return "", false
	}
	if str, ok := i.invokeStructToString(inst); ok {
		return str, true
	}
	return message, true
}

// errorMessageText is how an Error without Display prints (spec print rules):
// its message().
func (i *Interpreter) errorMessageText(inst *runtime.StructInstanceValue) (string, bool) {
	if method, ok := i.ambientErrorMethod(inst, "message"); ok {
		if bound, ok := method.(*runtime.NativeBoundMethodValue); ok {
			if receiver, ok := bound.Receiver.(runtime.ErrorValue); ok {
				return receiver.Message, true
			}
		}
		return "", false
	}
	view, err := i.coerceToErrorInterfaceValue(inst)
	if err != nil {
		return "", false
	}
	member, err := i.memberAccessOnValue(view, ast.NewIdentifier("message"), i.global)
	if err != nil {
		return "", false
	}
	message, err := i.callCallableValue(member, nil, i.global, nil)
	if text, ok := message.(runtime.StringValue); ok && err == nil {
		return text.Val, true
	}
	return "", false
}

// Stringify is an exported wrapper for compiled interop.
func (i *Interpreter) Stringify(val runtime.Value, env *runtime.Environment) (string, error) {
	if i == nil {
		return "", fmt.Errorf("interpreter: nil interpreter")
	}
	if env == nil {
		env = i.GlobalEnvironment()
	}
	return i.stringifyValue(val, env)
}

func (i *Interpreter) invokeStructToString(inst *runtime.StructInstanceValue) (string, bool) {
	if inst == nil {
		return "", false
	}
	typeName := structTypeName(inst)
	if typeName == "" {
		return "", false
	}
	for _, candidate := range structTypeNameCandidates(typeName) {
		if bucket, ok := i.inherentMethods[candidate]; ok {
			if method := bucket["to_string"]; method != nil {
				if str, ok := i.callStringMethod(method, inst); ok {
					return str, true
				}
			}
		}
	}
	if method, err := i.selectStructMethod(inst, "to_string"); err == nil && method != nil {
		if str, ok := i.callStringMethod(method, inst); ok {
			return str, true
		}
	}
	if i.interfaceMethodResolver != nil {
		if method, ok := i.interfaceMethodResolver(inst, "Display", "to_string"); ok && method != nil {
			if str, strOk := i.callStringMethod(method, inst); strOk {
				return str, true
			}
		}
	}
	if i.compiledInstanceMethodFn != nil {
		for _, candidate := range structTypeNameCandidates(typeName) {
			if method, ok := i.compiledInstanceMethodFn(candidate, "to_string"); ok && method != nil {
				if str, strOk := i.callStringMethod(method, inst); strOk {
					return str, true
				}
			}
		}
	}
	return "", false
}

func structTypeNameCandidates(typeName string) []string {
	candidates := make([]string, 0, 2)
	if typeName == "" {
		return candidates
	}
	candidates = append(candidates, typeName)
	if idx := strings.LastIndex(typeName, "."); idx >= 0 && idx+1 < len(typeName) {
		short := typeName[idx+1:]
		if short != "" && short != typeName {
			candidates = append(candidates, short)
		}
	}
	return candidates
}

func isArrayStructInstance(inst *runtime.StructInstanceValue) bool {
	if inst == nil {
		return false
	}
	if inst.Definition != nil && inst.Definition.Node != nil && inst.Definition.Node.ID != nil {
		name := inst.Definition.Node.ID.Name
		if name == "Array" || strings.HasSuffix(name, ".Array") {
			return true
		}
	}
	_, hasHandle := inst.Fields["storage_handle"]
	_, hasLength := inst.Fields["length"]
	_, hasCapacity := inst.Fields["capacity"]
	return hasHandle && hasLength && hasCapacity
}

func (i *Interpreter) stringifyArrayStruct(inst *runtime.StructInstanceValue) (string, bool) {
	if !isArrayStructInstance(inst) {
		return "", false
	}
	handleValue, ok := inst.Fields["storage_handle"]
	if !ok {
		return "", false
	}
	handleInt, ok := handleValue.(runtime.IntegerValue)
	if !ok {
		return "", false
	}
	handle := handleInt.BigInt().Int64()
	if err := runtime.ArrayStoreTrackStructInstanceLease(inst, handle); err != nil {
		return "", false
	}
	state, err := runtime.ArrayStoreState(handle)
	if err != nil {
		return "", false
	}
	parts := make([]string, 0, len(state.Values))
	for _, item := range state.Values {
		rendered, renderErr := i.stringifyValue(item, nil)
		if renderErr != nil {
			rendered = valueToString(item)
		}
		parts = append(parts, rendered)
	}
	return "[" + strings.Join(parts, ", ") + "]", true
}

func (i *Interpreter) callStringMethod(fn runtime.Value, receiver runtime.Value) (string, bool) {
	if fn == nil {
		return "", false
	}
	var result runtime.Value
	var err error
	if native, ok := fn.(*runtime.NativeFunctionValue); ok && native != nil {
		bound := runtime.NativeBoundMethodValue{Receiver: receiver, Method: *native}
		result, err = i.callCallableValue(bound, nil, nil, nil)
		// The compiled interface method resolver returns arity = N+1 (includes self).
		// NativeBoundMethodValue subtracts injected from provided, producing a partial
		// instead of calling the method. Detect this and retry with self as an explicit arg.
		if err == nil && result != nil {
			if _, isPartial := result.(*runtime.PartialFunctionValue); isPartial {
				result, err = i.callCallableValue(native, []runtime.Value{receiver}, nil, nil)
			}
		}
	} else {
		bound := runtime.BoundMethodValue{Receiver: receiver, Method: fn}
		result, err = i.callCallableValue(bound, nil, nil, nil)
	}
	if err != nil {
		return "", false
	}
	if result == nil {
		return "", false
	}
	if strVal, ok := result.(runtime.StringValue); ok {
		return strVal.Val, true
	}
	return "", false
}

func structTypeName(inst *runtime.StructInstanceValue) string {
	if inst == nil {
		return ""
	}
	if inst.Definition != nil && inst.Definition.Node != nil && inst.Definition.Node.ID != nil {
		return inst.Definition.Node.ID.Name
	}
	return ""
}

func simpleTypeName(expr ast.TypeExpression) (string, bool) {
	switch t := expr.(type) {
	case *ast.SimpleTypeExpression:
		if t.Name != nil {
			return t.Name.Name, true
		}
	case *ast.GenericTypeExpression:
		if base, ok := t.Base.(*ast.SimpleTypeExpression); ok && base != nil && base.Name != nil {
			return base.Name.Name, true
		}
	}
	return "", false
}

func valueToString(val runtime.Value) string {
	val = bytecodeMaterializeRawValue(val)
	switch v := val.(type) {
	case runtime.StringValue:
		return v.Val
	case runtime.BoolValue:
		if v.Val {
			return "true"
		}
		return "false"
	case runtime.CharValue:
		return string(v.Val)
	case runtime.IntegerValue:
		return v.String()
	case runtime.FloatValue:
		return formatFloatDisplay(v.Val)
	case runtime.NilValue:
		return "nil"
	case *runtime.ArrayValue:
		parts := make([]string, 0, len(v.Elements))
		for _, el := range v.Elements {
			parts = append(parts, valueToString(el))
		}
		return fmt.Sprintf("[%s]", strings.Join(parts, ", "))
	case *runtime.StructInstanceValue:
		return structInstanceToString(v)
	case runtime.StructDefinitionValue:
		name := "struct"
		if v.Node != nil && v.Node.ID != nil {
			name = v.Node.ID.Name
			if v.Node.Kind == ast.StructKindSingleton {
				return name + " { }"
			}
		}
		return fmt.Sprintf("<struct %s>", name)
	case *runtime.StructDefinitionValue:
		name := "struct"
		if v != nil && v.Node != nil && v.Node.ID != nil {
			name = v.Node.ID.Name
			if v.Node.Kind == ast.StructKindSingleton {
				return name + " { }"
			}
		}
		return fmt.Sprintf("<struct %s>", name)
	case *runtime.InterfaceDefinitionValue:
		name := "interface"
		if v.Node != nil && v.Node.ID != nil {
			name = v.Node.ID.Name
		}
		return fmt.Sprintf("<interface %s>", name)
	case runtime.InterfaceDefinitionValue:
		name := "interface"
		if v.Node != nil && v.Node.ID != nil {
			name = v.Node.ID.Name
		}
		return fmt.Sprintf("<interface %s>", name)
	case *runtime.InterfaceValue:
		name := "interface"
		if v.Interface != nil && v.Interface.Node != nil && v.Interface.Node.ID != nil {
			name = v.Interface.Node.ID.Name
		}
		return fmt.Sprintf("<interface %s>", name)
	case *runtime.FunctionValue:
		return "<function>"
	case *runtime.FunctionOverloadValue:
		return "<function overload>"
	case runtime.NativeFunctionValue:
		return fmt.Sprintf("<native %s>", v.Name)
	case *runtime.NativeFunctionValue:
		return fmt.Sprintf("<native %s>", v.Name)
	case runtime.BoundMethodValue:
		methodStr := valueToString(v.Method)
		if methodStr == "" {
			return "<bound method>"
		}
		return fmt.Sprintf("<bound method %s>", methodStr)
	case *runtime.BoundMethodValue:
		if v == nil {
			return "<bound method>"
		}
		target := valueToString(v.Method)
		if target == "" {
			return "<bound method>"
		}
		return fmt.Sprintf("<bound method %s>", target)
	case runtime.NativeBoundMethodValue:
		return fmt.Sprintf("<native bound %s>", v.Method.Name)
	case *runtime.NativeBoundMethodValue:
		return fmt.Sprintf("<native bound %s>", v.Method.Name)
	case runtime.PartialFunctionValue, *runtime.PartialFunctionValue:
		return "<partial>"
	case runtime.PackageValue:
		name := v.Name
		if name == "" {
			name = strings.Join(v.NamePath, "::")
		}
		if name == "" {
			name = "<package>"
		}
		return fmt.Sprintf("<package %s>", name)
	case runtime.ErrorValue:
		return v.Message
	case *runtime.IteratorValue:
		return "<iterator>"
	case *runtime.HostHandleValue:
		return v.Display()
	case runtime.IteratorEndValue:
		return "IteratorEnd"
	case *runtime.IteratorEndValue:
		return "IteratorEnd"
	default:
		if val == nil {
			return "<nil>"
		}
		return fmt.Sprintf("[%s]", val.Kind())
	}
}

func structInstanceToString(inst *runtime.StructInstanceValue) string {
	if inst == nil {
		return "<struct> {}"
	}
	name := structTypeName(inst)
	if name == "" {
		name = "<struct>"
	}
	if inst.Positional != nil {
		if structUsesNamedFieldStorage(inst) {
			def := inst.Definition
			if def != nil && def.Node != nil && len(def.Node.Fields) == len(inst.Positional) {
				order := make([]int, len(inst.Positional))
				for idx := range order {
					order[idx] = idx
				}
				sort.SliceStable(order, func(a, b int) bool {
					left, right := def.Node.Fields[order[a]], def.Node.Fields[order[b]]
					var leftName, rightName string
					if left != nil && left.Name != nil {
						leftName = left.Name.Name
					}
					if right != nil && right.Name != nil {
						rightName = right.Name.Name
					}
					return leftName < rightName
				})
				parts := make([]string, 0, len(inst.Positional))
				for _, idx := range order {
					el := inst.Positional[idx]
					field := def.Node.Fields[idx]
					if field != nil && field.Name != nil {
						parts = append(parts, fmt.Sprintf("%s: %s", field.Name.Name, valueToString(el)))
					} else {
						parts = append(parts, valueToString(el))
					}
				}
				return fmt.Sprintf("%s { %s }", name, strings.Join(parts, ", "))
			}
		}
		parts := make([]string, 0, len(inst.Positional))
		for _, el := range inst.Positional {
			parts = append(parts, valueToString(el))
		}
		return fmt.Sprintf("%s { %s }", name, strings.Join(parts, ", "))
	}
	if inst.Fields != nil {
		keys := make([]string, 0, len(inst.Fields))
		for k := range inst.Fields {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			parts = append(parts, fmt.Sprintf("%s: %s", k, valueToString(inst.Fields[k])))
		}
		return fmt.Sprintf("%s { %s }", name, strings.Join(parts, ", "))
	}
	return fmt.Sprintf("%s { }", name)
}

// formatFloatDisplay prints non-finite floats as inf, -inf and NaN (spec
// §6.3.2 and the print rules); finite values keep the shortest %g form.
func formatFloatDisplay(value float64) string {
	switch {
	case math.IsNaN(value):
		return "NaN"
	case math.IsInf(value, 1):
		return "inf"
	case math.IsInf(value, -1):
		return "-inf"
	}
	return fmt.Sprintf("%g", value)
}
