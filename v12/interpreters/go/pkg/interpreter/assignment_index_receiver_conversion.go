package interpreter

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// convertIndexValueForReceiver converts the RHS of `receiver[key] = value`
// against the receiver's IndexMut value type when no destination type was
// known before the receiver was evaluated (dynamic code, §14.1.1). It runs
// after the receiver and before the key, so a mismatch raises MatchError
// without evaluating the key. converted reports that the setter's value type
// has been applied and must not be applied again.
func (i *Interpreter) convertIndexValueForReceiver(obj, value runtime.Value, context indexAssignmentContext) (runtime.Value, bool, error) {
	if _, ok := bytecodeArrayReceiverForIndexCache(obj); ok {
		return value, false, nil
	}
	setMethod, err := i.findIndexMethod(obj, "set", "IndexMut")
	if err != nil || setMethod == nil {
		// Lookup failures surface where the write is performed.
		return value, false, nil
	}
	converted, err := i.convertIndexSetterValue(setMethod, obj, value, context)
	if err != nil {
		_, err = i.assignmentMatchFailure(err, false)
		return nil, false, err
	}
	return converted, true, nil
}

// execIndexReceiverConversion is the bytecode form of
// convertIndexValueForReceiver: the stack holds [value, receiver].
func (vm *bytecodeVM) execIndexReceiverConversion(instr *bytecodeInstruction) error {
	depth := vm.stackDepth()
	if depth < 2 {
		return fmt.Errorf("bytecode stack underflow")
	}
	if assignment, ok := instr.node.(*ast.AssignmentExpression); ok && vm.interp.assignmentDestinationType(assignment.Left, vm.env) != nil {
		// A runtime binding annotation already converted the value.
		vm.ip++
		return nil
	}
	obj := vm.stackValue(depth - 1)
	value := vm.materializePrimitiveValue(bytecodeMaterializationRequiredDynamic, bytecodeMaterializationReasonInterfaceUnion, vm.stackValue(depth-2))
	converted, _, err := vm.interp.convertIndexValueForReceiver(obj, value, indexAssignmentContext{env: vm.env})
	if err != nil {
		return vm.interp.attachRuntimeContext(err, instr.node, vm.interp.stateFromEnv(vm.env))
	}
	vm.setStackValue(depth-2, converted)
	vm.ip++
	return nil
}
