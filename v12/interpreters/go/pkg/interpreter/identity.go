package interpreter

import (
	"fmt"
	"math"
	"reflect"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// Spec 14.1.5: `same(a, b)` is identity. It never calls user code. Objects
// (struct instances, arrays, maps, closures, futures, handles) compare by
// reference; numbers, bool, char, nil, void and String compare by value,
// floats by bit pattern.

func (i *Interpreter) initIdentityBuiltin() {
	i.global.Define("same", &runtime.NativeFunctionValue{
		Name:  "same",
		Arity: 2,
		Impl: func(_ *runtime.NativeCallContext, args []runtime.Value) (runtime.Value, error) {
			if len(args) != 2 {
				return nil, fmt.Errorf("same expects 2 arguments, got %d", len(args))
			}
			return runtime.BoolValue{Val: sameValues(args[0], args[1])}, nil
		},
	})
}

func sameValues(left, right runtime.Value) bool {
	left = unwrapInterfaceValue(left)
	right = unwrapInterfaceValue(right)
	if isNumericValue(left) && isNumericValue(right) {
		lf, lfloat := left.(runtime.FloatValue)
		rf, rfloat := right.(runtime.FloatValue)
		if lfloat || rfloat {
			return lfloat && rfloat && math.Float64bits(lf.Val) == math.Float64bits(rf.Val)
		}
		result, err := evaluateComparison("==", left, right)
		if err != nil {
			return false
		}
		b, ok := result.(runtime.BoolValue)
		return ok && b.Val
	}
	switch lv := left.(type) {
	case runtime.StringValue, runtime.BoolValue, runtime.CharValue, runtime.NilValue, runtime.VoidValue,
		runtime.StructDefinitionValue, *runtime.StructDefinitionValue, runtime.IteratorEndValue, *runtime.IteratorEndValue:
		return valuesEqual(left, right)
	case *runtime.StructInstanceValue:
		if rv, ok := right.(*runtime.StructInstanceValue); ok && lv == rv {
			return true
		}
		// A singleton struct has exactly one value.
		return lv != nil && structInstanceEmpty(lv) && valuesEqual(left, right)
	case *runtime.ArrayValue:
		rv, ok := right.(*runtime.ArrayValue)
		if !ok || lv == nil || rv == nil {
			return false
		}
		if lv == rv || (lv.State != nil && lv.State == rv.State) {
			return true
		}
		return lv.Handle != 0 && lv.Handle == rv.Handle
	case runtime.BoundMethodValue:
		rv, ok := right.(runtime.BoundMethodValue)
		return ok && sameValues(lv.Receiver, rv.Receiver) && sameValues(lv.Method, rv.Method)
	case runtime.NativeFunctionValue:
		rv, ok := right.(runtime.NativeFunctionValue)
		return ok && lv.Name == rv.Name
	case runtime.ErrorValue:
		rv, ok := right.(runtime.ErrorValue)
		if !ok || lv.Payload == nil || rv.Payload == nil {
			return false
		}
		return reflect.ValueOf(lv.Payload).Pointer() == reflect.ValueOf(rv.Payload).Pointer()
	}
	// Remaining objects are pointers: identity is pointer equality.
	lr, rr := reflect.ValueOf(left), reflect.ValueOf(right)
	if lr.Kind() == reflect.Pointer && rr.Kind() == reflect.Pointer && lr.Type() == rr.Type() {
		return lr.Pointer() == rr.Pointer()
	}
	return false
}

// equalityWithoutInterface handles `==` when no PartialEq/Eq implementation
// applies. Spec 14.1.5 has no fallback for struct instances with fields: the
// checker rejects such comparisons, and unchecked code raises here.
func equalityWithoutInterface(op string, left, right runtime.Value) (runtime.Value, error) {
	if lv, ok := left.(*runtime.StructInstanceValue); ok && lv != nil && !structInstanceEmpty(lv) {
		return nil, fmt.Errorf("'%s' requires PartialEq: %s does not implement PartialEq (use same(a, b) to compare identity)", op, structInstanceName(lv))
	}
	equal := valuesEqual(left, right)
	if op == "!=" {
		equal = !equal
	}
	return runtime.BoolValue{Val: equal}, nil
}

// differentNominalTypes reports operands that are instances of different
// struct types; under Eq (whose argument is Self) they are never equal.
func differentNominalTypes(left, right runtime.Value) bool {
	lv, lok := unwrapInterfaceValue(left).(*runtime.StructInstanceValue)
	rv, rok := unwrapInterfaceValue(right).(*runtime.StructInstanceValue)
	return lok && rok && lv != nil && rv != nil && structInstanceName(lv) != structInstanceName(rv)
}

// totalEqualityValue reports whether a value's type has total (Eq) equality,
// which licenses the identity shortcut. Runtime impl matching checks
// constraints by method name, so `Array f64` would otherwise match the
// kernel's `Eq for Array T where T: Eq` (f64's PartialEq supplies `eq`).
func (i *Interpreter) totalEqualityValue(value runtime.Value) bool {
	info, ok := i.getTypeInfoForValue(unwrapInterfaceValue(value))
	if !ok {
		return true
	}
	for _, arg := range info.typeArgs {
		if !typeExpressionHasTotalEquality(arg, 0) {
			return false
		}
	}
	return true
}

func typeExpressionHasTotalEquality(expr ast.TypeExpression, depth int) bool {
	if expr == nil || depth > 8 {
		return true
	}
	switch t := expr.(type) {
	case *ast.SimpleTypeExpression:
		if t.Name == nil {
			return true
		}
		return t.Name.Name != "f32" && t.Name.Name != "f64"
	case *ast.GenericTypeExpression:
		for _, arg := range t.Arguments {
			if !typeExpressionHasTotalEquality(arg, depth+1) {
				return false
			}
		}
		return true
	case *ast.NullableTypeExpression:
		return typeExpressionHasTotalEquality(t.InnerType, depth+1)
	case *ast.UnionTypeExpression:
		for _, member := range t.Members {
			if !typeExpressionHasTotalEquality(member, depth+1) {
				return false
			}
		}
		return true
	}
	return true
}
