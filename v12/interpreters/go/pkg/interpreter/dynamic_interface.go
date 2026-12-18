package interpreter

import (
	"fmt"
	"sort"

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
				// The public impls of the value's own dynamic package count
				// too, with no dynimport (owner decision 2026-12-16).
				if owner := i.dynamicPackageDeclaring(value); owner != "" && owner != packageName {
					conforms, err = i.typeImplementsInterfaceForPackage(info, name, bound, make(map[interfaceImplCacheKey]struct{}), owner)
					if err != nil {
						return nil, raiseSignal{value: runtime.ErrorValue{Message: err.Error()}}
					}
					if conforms {
						entry, err := i.lookupImplEntryForPackage(info, name, bound, owner)
						if err != nil {
							return nil, raiseSignal{value: runtime.ErrorValue{Message: err.Error()}}
						}
						conforms = entry == nil || entry.entry == nil || entry.entry.definition == nil || !entry.entry.definition.IsPrivate
					}
					packageName = owner
				}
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

// dynamicPackageDeclaring names the dynamic package that declares a struct
// value's type, or "" for other values.
func (i *Interpreter) dynamicPackageDeclaring(value runtime.Value) string {
	instance, ok := value.(*runtime.StructInstanceValue)
	if !ok || instance == nil || instance.Definition == nil || instance.Definition.Node == nil || instance.Definition.Node.ID == nil {
		return ""
	}
	names := make([]string, 0, len(i.dynamicPackageEnvs))
	for name := range i.dynamicPackageEnvs {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		declared, found := i.dynamicPackageEnvs[name].LookupInCurrentScope(instance.Definition.Node.ID.Name)
		if !found {
			continue
		}
		switch definition := declared.(type) {
		case *runtime.StructDefinitionValue:
			if definition.Node == instance.Definition.Node {
				return name
			}
		case runtime.StructDefinitionValue:
			if definition.Node == instance.Definition.Node {
				return name
			}
		}
	}
	return ""
}
