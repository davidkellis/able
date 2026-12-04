package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

type indexAssignmentContext struct {
	expected ast.TypeExpression
	env      *runtime.Environment
	// converted: a plain `=` value was already converted against the
	// receiver's IndexMut value type before the key was evaluated.
	converted bool
}

func (vm *bytecodeVM) indexAssignmentContext() indexAssignmentContext {
	context := indexAssignmentContext{env: vm.env}
	if vm.currentProgram != nil && vm.ip >= 0 && vm.ip < len(vm.currentProgram.instructions) {
		instruction := vm.currentProgram.instructions[vm.ip]
		context.expected = instruction.typeExpr
		context.converted = instruction.receiverConverted
		if assignment, ok := instruction.node.(*ast.AssignmentExpression); ok && context.expected == nil {
			context.expected = vm.interp.assignmentDestinationType(assignment.Left, vm.env)
		}
	}
	return context
}

func (i *Interpreter) convertIndexSetterValue(method runtime.Value, receiver, value runtime.Value, declared ...indexAssignmentContext) (runtime.Value, error) {
	if len(declared) != 0 && declared[0].converted {
		return value, nil
	}
	if len(declared) != 0 && declared[0].expected != nil && assignmentTypeIsConcrete(declared[0].expected) {
		return i.assignmentTypedPatternValue(declared[0].expected, bytecodeMaterializeRawValue(bytecodeSlotReadValue(value)), declared[0].env)
	}
	switch callable := method.(type) {
	case runtime.BoundMethodValue:
		return i.convertIndexSetterValue(callable.Method, callable.Receiver, value, declared...)
	case *runtime.BoundMethodValue:
		if callable != nil {
			return i.convertIndexSetterValue(callable.Method, callable.Receiver, value, declared...)
		}
	case *runtime.FunctionOverloadValue:
		if callable != nil && len(callable.Overloads) == 1 {
			return i.convertIndexSetterValue(callable.Overloads[0], receiver, value, declared...)
		}
	case *runtime.FunctionValue:
		if callable == nil {
			return value, nil
		}
		definition, ok := callable.Declaration.(*ast.FunctionDefinition)
		if !ok || len(definition.Params) == 0 {
			return value, nil
		}
		last := definition.Params[len(definition.Params)-1]
		if last == nil || last.ParamType == nil {
			return value, nil
		}
		annotation := last.ParamType
		if callable.MethodSet != nil {
			annotation = resolveSelfTypeExpr(annotation, callable.MethodSet.TargetType)
		}
		env := callable.Closure
		if bindings := i.callLocalTypeBindingValuesIfAny(callable, receiver); len(bindings) != 0 {
			env = runtime.NewEnvironmentWithBindings(env, len(bindings), bindings)
		}
		annotation = i.canonicalizeTypeExpressionCached(annotation, env, i.typeExpressionReferencesAliasCached(annotation))
		annotation = resolveRuntimeTypeBindings(annotation, env, make(map[string]struct{}))
		if !assignmentTypeIsConcrete(annotation) {
			return value, nil
		}
		if len(declared) != 0 && declared[0].env != nil {
			env = declared[0].env
		}
		return i.assignmentTypedPatternValue(annotation, bytecodeMaterializeRawValue(bytecodeSlotReadValue(value)), env)
	}
	return value, nil
}
