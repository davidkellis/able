package interpreter

import (
	"errors"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
	"able/interpreter-go/pkg/typechecker"
)

// MainOutcome applies spec §15.3 to the result of calling main: it returns the
// process exit code and the message to print on standard error ("" for
// none). A returned i32 is the exit code; a returned Error, or an exception no
// rescue handled, exits with the error's ExitStatus.exit_code() or 1;
// os.exit keeps its code; anything else exits 0.
func (i *Interpreter) MainOutcome(result runtime.Value, err error) (int, string) {
	if exit, ok := i.pendingTaskExit(); ok {
		if code, isExit := ExitCodeFromError(exit); isExit {
			return code, ""
		}
		return 1, DescribeRuntimeDiagnostic(i.BuildRuntimeDiagnostic(exit))
	}
	if err != nil {
		if code, ok := ExitCodeFromError(err); ok {
			return code, ""
		}
		message := DescribeRuntimeDiagnostic(i.BuildRuntimeDiagnostic(err))
		var signal raiseSignal
		if errors.As(err, &signal) {
			return i.errorExitStatus(signal.value), message
		}
		return 1, message
	}
	if result == nil {
		return 0, ""
	}
	if errVal, ok := i.propagationErrorValue(result, i.global); ok {
		return i.errorExitStatus(errVal), errVal.Message
	}
	if code, ok := mainExitCode(result); ok {
		return code, ""
	}
	return 0, ""
}

// errorExitStatus is the exit code for an error that ends the program:
// exit_code() when its type implements ExitStatus, otherwise 1.
func (i *Interpreter) errorExitStatus(value runtime.Value) int {
	receiver := value
	if errVal, ok := asErrorValue(value); ok {
		payload, found := errVal.Payload["value"]
		if !found || payload == nil {
			return 1
		}
		receiver = payload
	}
	for _, name := range []string{"ExitStatus", "able.core.interfaces.ExitStatus"} {
		view, err := i.coerceToInterfaceValue(name, receiver, nil)
		if err != nil {
			continue
		}
		member, err := i.memberAccessOnValue(view, ast.NewIdentifier("exit_code"), i.global)
		if err != nil {
			return 1
		}
		code, err := i.callCallableValue(member, nil, i.global, nil)
		if err != nil {
			return 1
		}
		if n, ok := mainExitCode(code); ok {
			return n
		}
		return 1
	}
	return 1
}

func mainExitCode(value runtime.Value) (int, bool) {
	switch v := value.(type) {
	case runtime.IntegerValue:
		n, ok := v.ToInt64()
		return int(n), ok
	case *runtime.IntegerValue:
		if v == nil {
			return 0, false
		}
		n, ok := v.ToInt64()
		return int(n), ok
	}
	return 0, false
}

// MainResult is main's result as MainOutcome should see it: nil when main's
// declaration discards it.
func MainResult(main runtime.Value, result runtime.Value) runtime.Value {
	var def *ast.FunctionDefinition
	switch fn := main.(type) {
	case *runtime.FunctionValue:
		def, _ = fn.Declaration.(*ast.FunctionDefinition)
	case *runtime.FunctionOverloadValue:
		if len(fn.Overloads) == 1 && fn.Overloads[0] != nil {
			def, _ = fn.Overloads[0].Declaration.(*ast.FunctionDefinition)
		}
	default:
		return result
	}
	if !typechecker.MainDeclaresResult(def) {
		return nil
	}
	return result
}
