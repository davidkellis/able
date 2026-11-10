package interpreter

import "able/interpreter-go/pkg/runtime"

func (i *Interpreter) callIndexMethod(method runtime.Value, receiver runtime.Value, arguments ...runtime.Value) (runtime.Value, error) {
	var view *runtime.InterfaceValue
	switch value := receiver.(type) {
	case *runtime.InterfaceValue:
		view = value
	case runtime.InterfaceValue:
		view = &value
	}
	if view != nil {
		if interfaceValueMethodIsBound(method) {
			return i.CallFunction(method, arguments)
		}
		receiver = interfaceMethodReceiver(i, view, method)
		// Compiled interface dictionaries expose explicit-argument arity for
		// member binding. This unbound call supplies the receiver explicitly.
		switch native := method.(type) {
		case runtime.NativeFunctionValue:
			if native.Arity == len(arguments) {
				native.Arity++
				method = native
			}
		case *runtime.NativeFunctionValue:
			if native != nil && native.Arity == len(arguments) {
				copy := *native
				copy.Arity++
				method = &copy
			}
		}
	}
	actual := make([]runtime.Value, 1, len(arguments)+1)
	actual[0] = receiver
	actual = append(actual, arguments...)
	return i.CallFunction(method, actual)
}
