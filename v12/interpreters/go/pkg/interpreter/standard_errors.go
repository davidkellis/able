package interpreter

import (
	"errors"
	"fmt"
	"math/big"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

type standardRuntimeErrorKind string

const (
	standardDivisionByZero   standardRuntimeErrorKind = "DivisionByZeroError"
	standardOverflow         standardRuntimeErrorKind = "OverflowError"
	standardShiftOutOfRange  standardRuntimeErrorKind = "ShiftOutOfRangeError"
	standardNegativeExponent standardRuntimeErrorKind = "NegativeExponentError"
	standardUnwrap           standardRuntimeErrorKind = "UnwrapError"
	standardMatch            standardRuntimeErrorKind = "MatchError"
)

type standardRuntimeError struct {
	kind      standardRuntimeErrorKind
	message   string
	operation string
	shift     int64
}

const (
	minI32 = int64(-1 << 31)
	maxI32 = int64(1<<31 - 1)
)

func (e standardRuntimeError) Error() string {
	return e.message
}

func newDivisionByZeroError() error {
	return standardRuntimeError{kind: standardDivisionByZero, message: "division by zero"}
}

func newNegativeExponentError() error {
	return standardRuntimeError{kind: standardNegativeExponent, message: "Negative integer exponent is not supported"}
}

// StandardUnwrapErrorValue is raised by `nil!!` (spec §11.2.3).
func (i *Interpreter) StandardUnwrapErrorValue() runtime.ErrorValue {
	return i.makeStandardErrorValue(standardRuntimeError{kind: standardUnwrap, message: "unwrapped nil"})
}

// matchErrorSignal raises a MatchError carrying message (spec §6.10).
func (i *Interpreter) matchErrorSignal(message string) error {
	return raiseSignal{value: i.makeStandardErrorValue(standardRuntimeError{kind: standardMatch, message: message})}
}

func (i *Interpreter) StandardDivisionByZeroErrorValue() runtime.ErrorValue {
	return i.makeStandardErrorValue(standardRuntimeError{kind: standardDivisionByZero, message: "division by zero"})
}

func (i *Interpreter) StandardOverflowErrorValue(operation string) runtime.ErrorValue {
	message := operation
	if message == "" {
		message = "integer overflow"
	}
	return i.makeStandardErrorValue(standardRuntimeError{kind: standardOverflow, message: message, operation: operation})
}

func (i *Interpreter) StandardShiftOutOfRangeErrorValue(shift int64) runtime.ErrorValue {
	return i.makeStandardErrorValue(standardRuntimeError{kind: standardShiftOutOfRange, message: "shift out of range", shift: shift})
}

func newOverflowError(operation string) error {
	message := operation
	if message == "" {
		message = "integer overflow"
	}
	return standardRuntimeError{kind: standardOverflow, message: message, operation: operation}
}

func newShiftOutOfRangeError(shift int64) error {
	return standardRuntimeError{
		kind:    standardShiftOutOfRange,
		message: "shift out of range",
		shift:   shift,
	}
}

func (i *Interpreter) resolveStandardErrorStruct(name string) *runtime.StructDefinitionValue {
	if def, ok := i.standardErrorStructs[name]; ok && def != nil {
		return def
	}
	candidates := []string{
		"able.kernel." + name,
		name,
		"able.core.errors." + name,
		"core.errors." + name,
		"errors." + name,
	}
	for _, key := range candidates {
		if val, err := i.global.Get(key); err == nil {
			if def, conv := toStructDefinitionValue(val, key); conv == nil {
				i.standardErrorStructs[name] = def
				return def
			}
		}
	}
	for _, bucket := range i.packageRegistry {
		if val, ok := bucket[name]; ok {
			if def, conv := toStructDefinitionValue(val, name); conv == nil {
				i.standardErrorStructs[name] = def
				return def
			}
		}
	}
	placeholder := ast.NewStructDefinition(ast.NewIdentifier(name), standardErrorStandInFields(name), ast.StructKindNamed, nil, nil, false)
	def := &runtime.StructDefinitionValue{Node: placeholder}
	i.standardErrorStructs[name] = def
	i.standardErrorAmbient[def] = name
	return def
}

// standardErrorStandInFields mirrors the fields able.core.errors declares for
// the errors the runtime raises, so a stand-in can be constructed and
// destructured like the declaration it replaces.
func standardErrorStandInFields(name string) []*ast.StructFieldDefinition {
	field := func(typ, fieldName string) *ast.StructFieldDefinition {
		return ast.NewStructFieldDefinition(ast.Ty(typ), ast.NewIdentifier(fieldName))
	}
	switch name {
	case string(standardMatch):
		return []*ast.StructFieldDefinition{field("String", "message")}
	case string(standardOverflow):
		return []*ast.StructFieldDefinition{field("String", "operation")}
	case string(standardShiftOutOfRange):
		return []*ast.StructFieldDefinition{field("i32", "shift")}
	case "IndexError":
		return []*ast.StructFieldDefinition{field("i64", "index"), field("i64", "length")}
	}
	return nil
}

// standardErrorStandIn resolves a name imported from able.core.errors when
// that package is not loaded (dynamic code in a program that never imports
// it): the runtime's stand-in for a standard error it raises, so the name
// matches the errors raised there.
func (i *Interpreter) standardErrorStandIn(pkgName, symbol string) (runtime.Value, bool) {
	if pkgName != "able.core.errors" {
		return nil, false
	}
	switch standardRuntimeErrorKind(symbol) {
	case standardDivisionByZero, standardOverflow, standardShiftOutOfRange, standardUnwrap, standardMatch:
	default:
		if symbol != "IndexError" {
			return nil, false
		}
	}
	return i.resolveStandardErrorStruct(symbol), true
}

// ambientErrorMethod gives a stand-in standard error the Error methods its
// declaration would supply, as the Graal runtime's built-in errors have them,
// so code that never loads able.core.errors (dynamic packages) can call them.
func (i *Interpreter) ambientErrorMethod(inst *runtime.StructInstanceValue, name string) (runtime.Value, bool) {
	kind, ok := i.standardErrorAmbient[inst.Definition]
	method, known := i.errorNativeMethods[name]
	if !ok || !known {
		return nil, false
	}
	text := func(field string) string {
		if value, ok := structNamedFieldValue(inst, field); ok {
			if str, ok := value.(runtime.StringValue); ok {
				return str.Val
			}
		}
		return ""
	}
	message := ""
	switch standardRuntimeErrorKind(kind) {
	case standardMatch:
		message = text("message")
	case standardOverflow:
		message = text("operation")
	case standardDivisionByZero:
		message = "division by zero"
	case standardShiftOutOfRange:
		message = "shift out of range"
	case standardNegativeExponent:
		message = "Negative integer exponent is not supported"
	case standardUnwrap:
		message = "unwrapped nil"
	case "IndexError":
		index, _ := structNamedFieldValue(inst, "index")
		length, _ := structNamedFieldValue(inst, "length")
		message = fmt.Sprintf("index %s out of bounds for length %s", valueToString(index), valueToString(length))
	default:
		return nil, false
	}
	receiver := runtime.ErrorValue{Message: message, Payload: map[string]runtime.Value{"value": inst}}
	return &runtime.NativeBoundMethodValue{Receiver: receiver, Method: method}, true
}

func (i *Interpreter) makeStandardErrorValue(err standardRuntimeError) runtime.ErrorValue {
	def := i.resolveStandardErrorStruct(string(err.kind))
	fields := map[string]runtime.Value{}
	switch err.kind {
	case standardMatch:
		fields["message"] = runtime.StringValue{Val: err.message}
	case standardOverflow:
		operation := err.operation
		if operation == "" {
			operation = err.message
		}
		fields["operation"] = runtime.StringValue{Val: operation}
	case standardShiftOutOfRange:
		shift := err.shift
		if shift < minI32 || shift > maxI32 {
			shift = 0
		}
		fields["shift"] = runtime.NewSmallInt(shift, runtime.IntegerI32)
	}
	instance := &runtime.StructInstanceValue{
		Definition: def,
		Fields:     fields,
	}
	payload := map[string]runtime.Value{
		"value": instance,
	}
	return runtime.ErrorValue{
		Message: err.message,
		Payload: payload,
	}
}

func (i *Interpreter) makeIndexErrorValue(index int, length int) runtime.ErrorValue {
	def := i.resolveStandardErrorStruct("IndexError")
	fields := map[string]runtime.Value{
		"index": runtime.IntegerValue{
			Val:        big.NewInt(int64(index)),
			TypeSuffix: runtime.IntegerI64,
		},
		"length": runtime.IntegerValue{
			Val:        big.NewInt(int64(length)),
			TypeSuffix: runtime.IntegerI64,
		},
	}
	instance := &runtime.StructInstanceValue{
		Definition: def,
		Fields:     fields,
	}
	message := fmt.Sprintf("index %d out of bounds for length %d", index, length)
	return runtime.ErrorValue{
		Message: message,
		Payload: map[string]runtime.Value{"value": instance},
	}
}

func (i *Interpreter) wrapStandardRuntimeError(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := err.(raiseSignal); ok {
		return err
	}
	var standardErr standardRuntimeError
	if ok := errors.As(err, &standardErr); ok {
		return raiseSignal{value: i.makeStandardErrorValue(standardErr)}
	}
	return err
}
