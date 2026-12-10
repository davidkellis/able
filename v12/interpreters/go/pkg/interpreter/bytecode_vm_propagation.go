package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// Rescue/match/ensure expressions use cached subprograms, but their ! operators
// return from the enclosing callable. Keep that context on the VM, not in shared
// program metadata. A nested callable's own declaration takes precedence.
func (vm *bytecodeVM) propagationReturnType(program *bytecodeProgram) ast.TypeExpression {
	rt, _ := vm.propagationContext(program)
	return rt
}

// propagationContext reports the enclosing callable's return type and whether
// there is an enclosing callable at all. Outside any callable (package level,
// or a program run without a function frame) `!` raises the Error, as in the
// tree-walker; inside a callable with an omitted return type it returns it.
func (vm *bytecodeVM) propagationContext(program *bytecodeProgram) (ast.TypeExpression, bool) {
	if program != nil && (program.returnTypeMetadataCached || program.returnType != nil) {
		return program.returnType, true
	}
	return vm.expressionReturnType, vm.expressionInCallable
}

func (vm *bytecodeVM) propagationAcceptsError(program *bytecodeProgram, val runtime.Value) bool {
	rt, inCallable := vm.propagationContext(program)
	return inCallable && vm.interp.acceptsPropagationError(rt, val, vm.env)
}

func (vm *bytecodeVM) execPropagation(program **bytecodeProgram, instructions *[]bytecodeInstruction, validatedIntConsts *[]bool, slotConstIntImmTable **bytecodeSlotConstIntImmediateTable, instr *bytecodeInstruction) (bool, error) {
	val, err := vm.pop()
	if err != nil {
		return false, err
	}
	if isNilRuntimeValue(val) {
		val = runtime.NilValue{}
		if vm.hasCallFrames() {
			if err := vm.finishInlineReturn(program, instructions, validatedIntConsts, slotConstIntImmTable, instr, val, bytecodeSimpleTypeCheckUnknown); err != nil {
				return false, err
			}
			return true, nil
		}
		return false, returnSignal{value: val, node: instr.node}
	}
	if errVal, ok := vm.interp.propagationErrorValue(val, vm.env); ok {
		if vm.propagationAcceptsError(*program, val) {
			if vm.hasCallFrames() {
				if err := vm.finishInlineReturn(program, instructions, validatedIntConsts, slotConstIntImmTable, instr, val, bytecodeSimpleTypeCheckUnknown); err != nil {
					return false, err
				}
				return true, nil
			}
			return false, returnSignal{value: val, node: instr.node}
		}
		return false, raiseSignal{value: errVal}
	}
	vm.appendStackValue(val)
	vm.ip++
	return false, nil
}
