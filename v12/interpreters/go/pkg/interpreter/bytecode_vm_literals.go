package interpreter

import (
	"fmt"
	"strconv"
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

var bytecodeInterpolationDigitSuffixes = [...]string{
	"0", "1", "2", "3", "4", "5", "6", "7", "8", "9",
}

func (vm *bytecodeVM) stringInterpolationPartsBuffer(size int) []runtime.Value {
	if size <= 0 {
		return nil
	}
	if cap(vm.stringInterpParts) < size {
		vm.stringInterpParts = make([]runtime.Value, size)
	}
	return vm.stringInterpParts[:size]
}

func (vm *bytecodeVM) execStringInterpolation(instr *bytecodeInstruction) error {
	if instr == nil {
		return fmt.Errorf("bytecode string interpolation instruction missing")
	}
	if instr.argCount < 0 {
		return fmt.Errorf("bytecode string interpolation count invalid")
	}
	if vm.stackDepth() < instr.argCount {
		return fmt.Errorf("bytecode stack underflow")
	}
	if handled, err := vm.execStringInterpolationFast(instr); handled {
		return err
	}
	parts := vm.stringInterpolationPartsBuffer(instr.argCount)
	defer clear(parts)

	start := vm.stackDepth() - instr.argCount
	copy(parts, vm.stackValuesFrom(start))
	vm.clearStackFrom(start)
	vm.truncateStack(start)

	var builder strings.Builder
	for _, part := range parts {
		str, err := vm.interp.stringifyValue(part, vm.env)
		if err != nil {
			return err
		}
		builder.WriteString(str)
	}
	vm.appendStackValue(runtime.StringValue{Val: builder.String()})
	vm.ip++
	return nil
}

func (vm *bytecodeVM) execStringInterpolationFast(instr *bytecodeInstruction) (bool, error) {
	if instr.argCount != 2 {
		return false, nil
	}
	start := vm.stackDepth() - 2
	left := vm.stackValue(start)
	right := vm.stackValue(start + 1)
	if leftString, ok := left.(runtime.StringValue); ok {
		if rightInt, ok := right.(runtime.IntegerValue); ok {
			vm.finishStringIntegerInterpolationFast(start, leftString.Val, rightInt)
			return true, nil
		}
	}
	if _, leftIsString := left.(runtime.StringValue); leftIsString {
		if _, rightIsString := right.(runtime.StringValue); rightIsString {
			return false, nil
		}
	}
	leftStr, leftOK := bytecodePrimitiveInterpolationString(left)
	rightStr, rightOK := bytecodePrimitiveInterpolationString(right)
	if !leftOK || !rightOK {
		return false, nil
	}
	vm.setStackValue(start, runtime.StringValue{Val: leftStr + rightStr})
	vm.clearStackFrom(start + 1)
	vm.truncateStack(start + 1)
	vm.ip++
	return true, nil
}

func (vm *bytecodeVM) finishStringIntegerInterpolationFast(start int, prefix string, value runtime.IntegerValue) {
	var builder strings.Builder
	if raw, ok := value.ToInt64(); ok {
		if raw >= 0 && raw <= 9 {
			vm.setStackValue(start, runtime.StringValue{Val: prefix + bytecodeInterpolationDigitSuffixes[raw]})
			vm.clearStackFrom(start + 1)
			vm.truncateStack(start + 1)
			vm.ip++
			return
		} else {
			var digits [20]byte
			buf := strconv.AppendInt(digits[:0], raw, 10)
			builder.Grow(len(prefix) + len(buf))
			builder.WriteString(prefix)
			builder.Write(buf)
		}
	} else {
		suffix := value.String()
		builder.Grow(len(prefix) + len(suffix))
		builder.WriteString(prefix)
		builder.WriteString(suffix)
	}
	vm.setStackValue(start, runtime.StringValue{Val: builder.String()})
	vm.clearStackFrom(start + 1)
	vm.truncateStack(start + 1)
	vm.ip++
}

func bytecodePrimitiveInterpolationString(val runtime.Value) (string, bool) {
	switch v := val.(type) {
	case runtime.StringValue:
		return v.Val, true
	case runtime.IntegerValue:
		if raw, ok := v.ToInt64(); ok {
			return strconv.FormatInt(raw, 10), true
		}
		return v.String(), true
	case runtime.BoolValue:
		if v.Val {
			return "true", true
		}
		return "false", true
	case runtime.CharValue:
		return string(v.Val), true
	case runtime.NilValue:
		return "nil", true
	default:
		return "", false
	}
}

func (vm *bytecodeVM) execArrayLiteral(instr *bytecodeInstruction) error {
	if instr == nil {
		return fmt.Errorf("bytecode array literal instruction missing")
	}
	if instr.argCount < 0 {
		return fmt.Errorf("bytecode array literal count invalid")
	}
	if vm.stackDepth() < instr.argCount {
		return fmt.Errorf("bytecode stack underflow")
	}
	start := vm.stackDepth() - instr.argCount
	values := make([]runtime.Value, instr.argCount)
	for idx := range values {
		// Array elements outlive the temporary VM stack positions from which
		// they are built.
		values[idx] = vm.materializePrimitiveValue(bytecodeMaterializationCandidateStatic, bytecodeMaterializationReasonCollection, vm.stackValue(start+idx))
	}
	vm.clearStackFrom(start)
	vm.truncateStack(start)
	literal, _ := instr.node.(*ast.ArrayLiteral)
	arr := vm.interp.newArrayLiteralValue(literal, values, vm.env)
	vm.trackBytecodeArrayOwnershipCreation(arr)
	vm.appendStackValue(arr)
	vm.ip++
	return nil
}
