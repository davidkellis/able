package interpreter

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func (i *Interpreter) assignPatternExpression(pattern ast.Pattern, value runtime.Value, env *runtime.Environment, op ast.AssignmentOperator, soft bool) (runtime.Value, error) {
	if typed, ok := pattern.(*ast.TypedPattern); ok {
		var err error
		value, err = i.futureValueForExpectedType(typed.TypeAnnotation, value, env)
		if err != nil {
			return nil, err
		}
	}
	if pattern == nil {
		return nil, fmt.Errorf("missing assignment pattern")
	}
	if env == nil {
		return nil, fmt.Errorf("missing assignment environment")
	}
	switch op {
	case ast.AssignmentDeclare, ast.AssignmentAssign:
	default:
		return nil, fmt.Errorf("unsupported assignment operator %s", op)
	}
	var intent *bindingIntent
	isDeclaration := op == ast.AssignmentDeclare
	if isDeclaration {
		newNames, hasAny := analyzePatternDeclarationNames(env, pattern)
		if !hasAny || len(newNames) == 0 {
			return nil, fmt.Errorf(":= requires at least one new binding")
		}
		intent = &bindingIntent{declarationNames: newNames}
	} else {
		intent = &bindingIntent{allowFallback: true}
	}
	var inline [inlinePatternBindingStorage]patternBinding
	bindings := inline[:0]
	var err error
	bindings, err = i.collectPatternBindings(pattern, value, env, bindings)
	if err != nil {
		return i.assignmentMatchFailure(i.describePatternMismatch(err, pattern, value), soft)
	}
	// Validate every existing destination before publishing any destructured
	// binding. The aggregate result remains the original RHS.
	static := i.staticPatternBindingTypes(pattern, nil)
	for index := range bindings {
		binding := &bindings[index]
		if isDeclaration {
			if _, fresh := intent.declarationNames[binding.Name]; fresh {
				continue
			}
		}
		if expected, ok := static[binding.Name]; ok {
			binding.Value, err = i.assignmentTypedPatternValue(expected, binding.Value, env)
		}
		if err == nil {
			binding.Value, err = i.convertBindingAssignment(binding.Name, binding.Value, env)
		}
		if err != nil {
			return i.assignmentMatchFailure(err, soft)
		}
	}
	for _, binding := range bindings {
		if err := declareOrAssign(env, binding.Name, binding.Value, isDeclaration, intent); err != nil {
			return nil, err
		}
	}
	i.rememberPatternBindingTypes(pattern, env)
	if _, simple := resolvePatternTargetName(pattern); simple && len(bindings) == 1 {
		value = bindings[0].Value
	}
	i.publishModulePatternBindings(env, bindings)
	if value == nil {
		value = runtime.NilValue{}
	}
	return value, nil
}

// describePatternMismatch reports a failed destructuring declaration,
// assignment or loop pattern by the whole pattern's shape and the value's
// type, as every runtime does. Other errors are returned unchanged.
func (i *Interpreter) describePatternMismatch(err error, pattern ast.Pattern, value runtime.Value) error {
	message, mismatch := asPatternMismatch(err)
	if !mismatch {
		return err
	}
	switch p := pattern.(type) {
	case *ast.StructPattern, *ast.ArrayPattern, *ast.LiteralPattern:
		actual := i.runtimeTypeLabel(bytecodeMaterializeRawValue(bytecodeSlotReadValue(value)))
		message = fmt.Sprintf("Pattern mismatch in assignment: expected %s, got %s", ast.PatternShape(p), actual)
	}
	return patternMismatchError{message: message}
}

// Conditions use a falsy result for a failed match. A statement raises the
// same mismatch before publishing any of its bindings.
func (i *Interpreter) assignmentMatchFailure(err error, soft bool) (runtime.Value, error) {
	message, mismatch := asPatternMismatch(err)
	if !mismatch {
		return nil, err
	}
	if soft {
		return runtime.ErrorValue{Message: message}, nil
	}
	return nil, i.matchErrorSignal(message)
}

func undefinedVariable(name string) error {
	return raiseSignal{value: runtime.ErrorValue{Message: fmt.Sprintf("Undefined variable '%s'", name)}}
}
