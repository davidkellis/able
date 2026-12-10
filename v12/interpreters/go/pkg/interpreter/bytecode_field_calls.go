package interpreter

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// This private call operand never escapes the VM. Fields and lexical free
// functions retain the callee selected before argument evaluation.
type bytecodePreparedFieldCall struct {
	callee   runtime.Value
	receiver runtime.Value
}

func (*bytecodePreparedFieldCall) Kind() runtime.Kind { return runtime.KindFunction }

func (vm *bytecodeVM) execPrepareFieldCall(instr bytecodeInstruction) error {
	if vm.stackDepth() == 0 {
		return fmt.Errorf("bytecode stack underflow")
	}
	receiver := vm.stackValue(vm.stackDepth() - 1)
	if instance, ok := receiver.(*runtime.StructInstanceValue); ok && instance != nil {
		if callee, field := structNamedFieldValue(instance, instr.name); field {
			selected, callable, err := vm.interp.callableFieldValue(callee)
			if err != nil {
				return vm.attachBytecodeRuntimeContext(err, instr.node, nil)
			}
			if !callable {
				method, err := vm.interp.resolveMethodFromPool(vm.env, instr.name, receiver, "")
				if err != nil {
					return vm.attachBytecodeRuntimeContext(err, instr.node, nil)
				}
				if method != nil {
					vm.replaceTop1Unchecked(&bytecodePreparedFieldCall{callee: method, receiver: receiver})
					vm.ip++
					return nil
				}
				if method, ok := vm.interp.ambientErrorMethod(instance, instr.name); ok {
					vm.replaceTop1Unchecked(&bytecodePreparedFieldCall{callee: method})
					vm.ip++
					return nil
				}
			}
			vm.replaceTop1Unchecked(&bytecodePreparedFieldCall{callee: selected})
			vm.ip++
			return nil
		}
	}
	// An interface value's method needs the receiver the ordinary member call
	// derives from the underlying value; binding the interface value itself
	// here would hand the impl the wrong `self`.
	if iface, ok := receiver.(*runtime.InterfaceValue); ok && iface != nil {
		vm.ip++
		return nil
	}
	if callable, _, found := vm.interp.lookupMethodScopeCallableBinding(vm.env, instr.name); found && bytecodeUFCSValueReceiver(receiver) && bytecodeHasFreeUFCSFunction(callable) {
		method, err := vm.interp.resolveMethodFromPool(vm.env, instr.name, receiver, "")
		if err != nil {
			return vm.attachBytecodeRuntimeContext(err, instr.node, nil)
		}
		if method != nil {
			vm.replaceTop1Unchecked(&bytecodePreparedFieldCall{callee: method, receiver: receiver})
		}
	}
	vm.ip++
	return nil
}

// Definitions and namespaces own qualified lookup, rather than instance UFCS.
func bytecodeUFCSValueReceiver(receiver runtime.Value) bool {
	if receiver == nil {
		return false
	}
	switch receiver.Kind() {
	case runtime.KindStructDefinition, runtime.KindInterfaceDefinition, runtime.KindUnionDefinition,
		runtime.KindTypeRef, runtime.KindPackage, runtime.KindDynPackage, runtime.KindImplementationNamespace:
		return false
	}
	return true
}

func bytecodeHasFreeUFCSFunction(callable runtime.Value) bool {
	for _, function := range functionOverloadsView(callable) {
		if function != nil && function.MethodSet == nil && !function.TypeQualified {
			return true
		}
	}
	return false
}

func (vm *bytecodeVM) execPreparedFieldCall(instr *bytecodeInstruction, program *bytecodeProgram) (*bytecodeProgram, bool, error) {
	switch instr.op {
	case bytecodeOpCallMember, bytecodeOpCallGenericUnionMember, bytecodeOpCallStaticMember, bytecodeOpCallMemberArrayGet,
		bytecodeOpCallMemberNext, bytecodeOpCallMemberArrayNew, bytecodeOpCallMemberArraySlot:
	default:
		return nil, false, nil
	}
	index := vm.stackDepth() - instr.argCount - 1
	if instr.argCount < 0 || index < 0 {
		return nil, false, nil
	}
	prepared, ok := vm.stackValue(index).(*bytecodePreparedFieldCall)
	if !ok {
		return nil, false, nil
	}
	// Keep canonical method optimizations while retaining the callee selected
	// before arguments ran. Looking up the field again could select a new value.
	if prepared.receiver != nil {
		if fn, ok := bytecodeResolvedMemberFastPathFunction(prepared.callee); ok {
			kind := vm.resolvedMemberMethodFastPath(instr.name, prepared.receiver, fn)
			if kind != bytecodeMemberMethodFastPathNone {
				callNode, _ := instr.node.(*ast.FunctionCall)
				vm.setStackValue(index, prepared.receiver)
				if next, handled, err := vm.execCallMemberFastPath(kind, *instr, index, index+1, callNode, program, prepared.receiver); handled {
					return next, true, err
				}
			}
		}
	}
	vm.setStackValue(index, prepared.callee)
	call := bytecodeInstruction{op: bytecodeOpCall, argCount: instr.argCount, node: instr.node}
	next, err := vm.execCall(call, program)
	return next, true, err
}
