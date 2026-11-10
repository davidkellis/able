package interpreter

import "able/interpreter-go/pkg/runtime"

// Capture the Apply target along with the field value, before arguments run.
// Ordinary function fields retain their direct call path.
func (i *Interpreter) callableFieldValue(value runtime.Value) (runtime.Value, bool, error) {
	if isCallableRuntimeValue(value) {
		return value, true, nil
	}
	if value == nil {
		return value, false, nil
	}
	method, err := i.findApplyMethod(value)
	if err != nil || method == nil {
		return value, false, err
	}
	return i.bindApplyMethod(value, method), true, nil
}

func (i *Interpreter) bindApplyMethod(receiver, method runtime.Value) runtime.Value {
	if interfaceValueMethodIsBound(method) {
		return method
	}
	switch view := receiver.(type) {
	case *runtime.InterfaceValue:
		receiver = interfaceMethodReceiver(i, view, method)
	case runtime.InterfaceValue:
		receiver = interfaceMethodReceiver(i, &view, method)
	}
	return &runtime.BoundMethodValue{Receiver: receiver, Method: method}
}

func (i *Interpreter) structCallableField(receiver runtime.Value, name string) (runtime.Value, bool, error) {
	if instance, ok := receiver.(*runtime.StructInstanceValue); ok && instance != nil {
		if value, field := structNamedFieldValue(instance, name); field {
			return i.callableFieldValue(value)
		}
	}
	return nil, false, nil
}
