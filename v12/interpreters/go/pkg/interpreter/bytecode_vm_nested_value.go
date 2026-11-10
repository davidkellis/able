package interpreter

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func (vm *bytecodeVM) execNestedValue(instr bytecodeInstruction) error {
	var value runtime.Value
	var err error
	switch instr.op {
	case bytecodeOpMatch:
		expr, ok := instr.node.(*ast.MatchExpression)
		if !ok || expr == nil {
			return fmt.Errorf("bytecode match expects node")
		}
		subject, popErr := vm.pop()
		if popErr != nil {
			return popErr
		}
		value, err = vm.runMatchExpression(expr, subject)
		if err != nil {
			return vm.interp.attachRuntimeContext(err, expr, vm.interp.stateFromEnv(vm.env))
		}
	case bytecodeOpBreakpoint:
		expr, ok := instr.node.(*ast.BreakpointExpression)
		if !ok || expr == nil {
			return fmt.Errorf("bytecode breakpoint expects node")
		}
		value, err = vm.runBreakpointExpression(expr)
		if err != nil {
			return err
		}
	}
	if value == nil {
		value = runtime.NilValue{}
	}
	vm.appendStackValue(value)
	vm.ip++
	return nil
}
