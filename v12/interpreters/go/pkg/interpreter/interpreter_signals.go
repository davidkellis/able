package interpreter

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

type breakSignal struct {
	label string
	value runtime.Value
}

func (b breakSignal) Error() string {
	if b.label != "" {
		return fmt.Sprintf("break %s", b.label)
	}
	return "break"
}

type continueSignal struct {
	label string
}

func (c continueSignal) Error() string {
	if c.label != "" {
		return fmt.Sprintf("continue %s", c.label)
	}
	return "continue"
}

type raiseSignal struct {
	value   runtime.Value
	context *runtimeDiagnosticContext
}

func (r raiseSignal) Error() string {
	if errVal, ok := r.value.(runtime.ErrorValue); ok {
		return errVal.Text()
	}
	return valueToString(r.value)
}

// RaisedValue exposes the payload to runtime boundaries without exporting the
// interpreter's control-signal representation.
func (r raiseSignal) RaisedValue() runtime.Value {
	return r.value
}

type returnSignal struct {
	value runtime.Value
	node  ast.Node
}

func (r returnSignal) Error() string {
	return "return"
}

// RaisedValue extracts the underlying value from a raised error signal.
func RaisedValue(err error) (runtime.Value, bool) {
	if err == nil {
		return nil, false
	}
	if rs, ok := err.(raiseSignal); ok {
		return rs.value, true
	}
	return nil, false
}

func (i *Interpreter) makeErrorValue(val runtime.Value, env *runtime.Environment) runtime.ErrorValue {
	if errVal, ok := asErrorValue(val); ok {
		return errVal
	}
	payload := map[string]runtime.Value{
		"value": val,
	}
	if i == nil {
		return runtime.ErrorValue{Message: valueToString(val), Payload: payload}
	}
	ifaceVal, err := i.coerceToErrorInterfaceValue(val)
	if err != nil {
		return runtime.ErrorValue{Message: valueToString(val), Payload: payload}
	}
	callEnv := env
	if callEnv == nil {
		callEnv = i.global
	}
	// message() and cause() run when the failure is reported or asked for,
	// not at the raise (a rescued raise never calls them).
	details := runtime.NewErrorDetails(func() string {
		if member, err := i.memberAccessOnValue(ifaceVal, ast.NewIdentifier("message"), callEnv); err == nil {
			if msgVal, err := i.callCallableValue(member, nil, callEnv, nil); err == nil {
				if msgStr, ok := msgVal.(runtime.StringValue); ok {
					return msgStr.Val
				}
			}
		}
		return valueToString(val)
	}, func() runtime.Value {
		if member, err := i.memberAccessOnValue(ifaceVal, ast.NewIdentifier("cause"), callEnv); err == nil {
			if causeVal, err := i.callCallableValue(member, nil, callEnv, nil); err == nil && !isNilRuntimeValue(causeVal) {
				return causeVal
			}
		}
		return nil
	})
	return runtime.ErrorValue{Payload: payload, Details: details}
}

// MakeErrorValue exposes error value construction for compiler interop helpers.
func (i *Interpreter) MakeErrorValue(val runtime.Value, env *runtime.Environment) runtime.ErrorValue {
	return i.makeErrorValue(val, env)
}
