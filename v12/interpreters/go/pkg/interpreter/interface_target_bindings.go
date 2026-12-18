package interpreter

import (
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// bindInterfaceTargetArgs binds the parameters of an implementation whose
// target is an interface type (`impl Iterable T for Iterator T`) from the
// arguments at which the receiver implements that interface: those of the
// receiver's interface view, else the statically known receiver type, else
// the arguments of the receiver's own implementation of the interface. It
// reports false when the target is not an interface type.
func (i *Interpreter) bindInterfaceTargetArgs(target ast.TypeExpression, receiver runtime.Value, hint ast.TypeExpression, generics map[string]struct{}, bindings map[string]ast.TypeExpression) bool {
	targetInfo, ok := parseTypeExpression(target)
	if !ok || targetInfo.name == "" {
		return false
	}
	name := i.canonicalInterfaceName(targetInfo.name)
	if i.interfaces[name] == nil {
		return false
	}
	args := i.receiverInterfaceArgs(name, receiver, hint)
	if len(args) != len(targetInfo.typeArgs) {
		return true
	}
	for idx, template := range targetInfo.typeArgs {
		matchTypeExpressionTemplate(template, args[idx], generics, bindings)
	}
	return true
}

func (i *Interpreter) receiverInterfaceArgs(name string, receiver runtime.Value, hint ast.TypeExpression) []ast.TypeExpression {
	if view := interfaceViewOf(receiver); view != nil && view.Interface != nil && interfaceDefinitionIdentity(view.Interface) == name {
		if concreteTypeArgs(view.InterfaceArgs) {
			return view.InterfaceArgs
		}
	}
	if hint != nil {
		if info, ok := parseTypeExpression(hint); ok && i.canonicalInterfaceName(info.name) == name && concreteTypeArgs(info.typeArgs) {
			return info.typeArgs
		}
	}
	underlying := receiver
	for view := interfaceViewOf(underlying); view != nil; view = interfaceViewOf(underlying) {
		underlying = view.Underlying
	}
	if args := i.capturedInterfaceArgs(name, underlying, i.currentPackage); concreteTypeArgs(args) {
		return args
	}
	return nil
}

func interfaceViewOf(value runtime.Value) *runtime.InterfaceValue {
	switch v := value.(type) {
	case *runtime.InterfaceValue:
		return v
	case runtime.InterfaceValue:
		return &v
	}
	return nil
}

func concreteTypeArgs(args []ast.TypeExpression) bool {
	if len(args) == 0 {
		return false
	}
	for _, arg := range args {
		if arg == nil || strings.Contains(typeExpressionToString(arg), "<?>") {
			return false
		}
	}
	return true
}
