package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// Rescue/match/ensure expressions use cached subprograms, but their ! operators
// return from the enclosing callable. Keep that context on the VM, not in shared
// program metadata. A nested callable's own declaration takes precedence.
func (vm *bytecodeVM) propagationReturnType(program *bytecodeProgram) ast.TypeExpression {
	if program != nil && (program.returnTypeMetadataCached || program.returnType != nil) {
		return program.returnType
	}
	return vm.expressionReturnType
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
		if vm.interp.acceptsPropagationError(vm.propagationReturnType(*program), val, vm.env) {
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
