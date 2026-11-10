package interpreter

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func (vm *bytecodeVM) execConvertAssignment(instr *bytecodeInstruction) error {
	if vm.stackDepth() == 0 {
		return fmt.Errorf("bytecode stack underflow")
	}
	expected := instr.typeExpr
	if expected == nil {
		if assignment, ok := instr.node.(*ast.AssignmentExpression); ok {
			expected = vm.interp.assignmentDestinationType(assignment.Left, vm.env)
		}
		if expected == nil {
			vm.ip++
			return nil
		}
	}
	value := vm.materializePrimitiveValue(bytecodeMaterializationCandidateStatic, bytecodeMaterializationReasonPattern, vm.stackValue(vm.stackDepth()-1))
	converted, err := vm.interp.assignmentTypedPatternValue(vm.canonicalRuntimeTypeExpression(expected), value, vm.env)
	if err != nil {
		if message, mismatch := asPatternMismatch(err); mismatch {
			vm.setStackValue(vm.stackDepth()-1, runtime.ErrorValue{Message: message})
			vm.ip = instr.target
			return nil
		}
		return vm.interp.attachRuntimeContext(err, instr.node, vm.interp.stateFromEnv(vm.env))
	}
	vm.setStackValue(vm.stackDepth()-1, converted)
	vm.ip++
	return nil
}
