package interpreter

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func (i *Interpreter) dynamicInterfaceBuiltin() runtime.NativeFunctionValue {
	return runtime.NativeFunctionValue{Name: "dyn.as_interface", Arity: 2,
		Impl: func(ctx *runtime.NativeCallContext, args []runtime.Value) (runtime.Value, error) {
			if len(args) != 2 {
				return nil, raiseSignal{value: runtime.ErrorValue{Message: "dyn.as_interface expects a value and an interface definition"}}
			}
			definition, bound, err := i.dynamicInterfaceDefinition(args[1])
			if err != nil {
				return nil, raiseSignal{value: runtime.ErrorValue{Message: err.Error()}}
			}
			name := interfaceDefinitionIdentity(definition)
			value := bytecodeMaterializeRawValue(bytecodeSlotReadValue(args[0]))
			for {
				var view *runtime.InterfaceValue
				switch typed := value.(type) {
				case runtime.InterfaceValue:
					view = &typed
				case *runtime.InterfaceValue:
					view = typed
				}
				if view == nil {
					break
				}
				if (interfaceDefinitionIdentity(view.Interface) == name && interfaceArgsEqual(i, view.InterfaceArgs, bound)) || i.capturedInterfaceExtends(view, name, bound) {
					return value, nil
				}
				value = view.Underlying
			}
			info, known := i.getTypeInfoForValue(value)
			if !known {
				return runtime.NilValue{}, nil
			}
			packageName := i.currentPackage
			if ctx != nil && ctx.Env != nil {
				packageName = i.packageNameForEnvironment(ctx.Env)
			}
			conforms, err := i.typeImplementsInterfaceForPackage(info, name, bound, make(map[interfaceImplCacheKey]struct{}), packageName)
			if err != nil {
				return nil, raiseSignal{value: runtime.ErrorValue{Message: err.Error()}}
			}
			if !conforms {
				return runtime.NilValue{}, nil
			}
			view, err := i.coerceToInterfaceValueForPackage(name, value, bound, packageName)
			if err != nil {
				return nil, raiseSignal{value: runtime.ErrorValue{Message: err.Error()}}
			}
			return view, nil
		}}
}

func (i *Interpreter) dynamicInterfaceDefinition(value runtime.Value) (*runtime.InterfaceDefinitionValue, []ast.TypeExpression, error) {
	var definition *runtime.InterfaceDefinitionValue
	var bound []ast.TypeExpression
	switch target := value.(type) {
	case *runtime.InterfaceDefinitionValue:
		definition = target
	case runtime.InterfaceDefinitionValue:
		definition = &target
	default:
		if expression, ok := runtimeTypeRefExpression(value); ok {
			if info, ok := parseTypeExpression(expression); ok {
				definition = i.interfaces[i.canonicalInterfaceName(info.name)]
				bound = info.typeArgs
			}
		}
	}
	if definition == nil || definition.Node == nil || len(bound) != len(definition.Node.GenericParams) {
		return nil, nil, fmt.Errorf("dyn.as_interface expects a fully bound interface definition")
	}
	return definition, bound, nil
}
