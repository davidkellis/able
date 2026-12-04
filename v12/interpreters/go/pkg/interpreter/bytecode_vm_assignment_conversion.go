package interpreter

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

func (vm *bytecodeVM) execConvertAssignment(instr *bytecodeInstruction) error {
	if vm.stackDepth() == 0 {
		return fmt.Errorf("bytecode stack underflow")
	}
	if instr.receiverConverted {
		return vm.execIndexReceiverConversion(instr)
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
		soft := instr.softAssignment
		if assignment, ok := instr.node.(*ast.AssignmentExpression); ok {
			soft = soft || vm.interp.assignmentConversionIsSoft(assignment.Left)
		}
		result, err := vm.interp.assignmentMatchFailure(err, soft)
		if err != nil {
			return vm.interp.attachRuntimeContext(err, instr.node, vm.interp.stateFromEnv(vm.env))
		}
		vm.setStackValue(vm.stackDepth()-1, result)
		vm.ip = instr.target
		return nil
	}
	vm.setStackValue(vm.stackDepth()-1, converted)
	vm.ip++
	return nil
}
