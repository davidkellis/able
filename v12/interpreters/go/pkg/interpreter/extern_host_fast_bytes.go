package interpreter

import (
	"fmt"
	"reflect"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// externU8ArrayArg returns the bytes of an Array u8 argument: the lent
// backing slice of a mono array, otherwise a copy. externReleaseU8Arg must
// follow the call.
func externU8ArrayArg(i *Interpreter, value runtime.Value) (runtime.Value, []byte, bool) {
	value = externUnwrapInterfaceValue(value)
	if bytes, ok := externLendU8(value); ok {
		return value, bytes, true
	}
	arr, ok := value.(*runtime.ArrayValue)
	if !ok || arr == nil {
		if i == nil {
			return nil, nil, false
		}
		var err error
		arr, err = i.toArrayValue(value)
		if err != nil {
			return nil, nil, false
		}
	}
	bytes, ok := externU8ArrayBytes(i, arr)
	return arr, bytes, ok
}

// externReleaseU8Arg ends the borrow of an Array u8 argument, making the
// host's writes visible to Able.
func externReleaseU8Arg(i *Interpreter, value runtime.Value, bytes []byte) error {
	return i.externWriteBack(externArrayU8Type, value, reflect.ValueOf(bytes))
}

func externU8ArrayBytes(i *Interpreter, arr *runtime.ArrayValue) ([]byte, bool) {
	if arr == nil {
		return nil, false
	}
	if bytes, ok := externLendU8(arr); ok {
		return bytes, true
	}
	if i != nil {
		if _, err := i.ensureArrayState(arr, 0); err != nil {
			return nil, false
		}
	}
	elements := arr.Elements
	if arr.State != nil {
		elements = arr.State.Values
	}
	bytes := make([]byte, len(elements))
	for idx, elem := range elements {
		num, err := toInt64(elem)
		if err != nil || num < 0 || num > 0xff {
			return nil, false
		}
		bytes[idx] = byte(num)
	}
	return bytes, true
}

func buildExternPrimitiveByteArrayFastInvoker(def *ast.ExternFunctionBody, raw any) externHostInvoker {
	if def == nil || def.Signature == nil || len(def.Signature.Params) != 1 {
		return nil
	}
	if !externIsArrayU8Type(def.Signature.Params[0].ParamType) {
		return nil
	}
	returnType := def.Signature.ReturnType
	switch fn := raw.(type) {
	case func([]byte) string:
		if externSimpleTypeName(returnType) != "String" {
			return nil
		}
		return func(i *Interpreter, args []runtime.Value) (runtime.Value, error) {
			if len(args) != 1 {
				return nil, fmt.Errorf("extern fast invoker expects 1 arg, got %d", len(args))
			}
			arg, value, ok := externU8ArrayArg(i, args[0])
			if !ok {
				return nil, fmt.Errorf("extern fast invoker expected Array u8 argument")
			}
			result := fn(value)
			if err := externReleaseU8Arg(i, arg, value); err != nil {
				return nil, err
			}
			return runtime.StringValue{Val: result}, nil
		}
	case func([]byte) []byte:
		if !externIsArrayU8Type(returnType) {
			return nil
		}
		return func(i *Interpreter, args []runtime.Value) (runtime.Value, error) {
			if len(args) != 1 {
				return nil, fmt.Errorf("extern fast invoker expects 1 arg, got %d", len(args))
			}
			arg, value, ok := externU8ArrayArg(i, args[0])
			if !ok {
				return nil, fmt.Errorf("extern fast invoker expected Array u8 argument")
			}
			result := fn(value)
			if err := externReleaseU8Arg(i, arg, value); err != nil {
				return nil, err
			}
			return externU8Result(i, result, value), nil
		}
	case func([]byte) interface{}:
		return func(i *Interpreter, args []runtime.Value) (runtime.Value, error) {
			if len(args) != 1 {
				return nil, fmt.Errorf("extern fast invoker expects 1 arg, got %d", len(args))
			}
			arg, value, ok := externU8ArrayArg(i, args[0])
			if !ok {
				return nil, fmt.Errorf("extern fast invoker expected Array u8 argument")
			}
			result := fn(value)
			if err := externReleaseU8Arg(i, arg, value); err != nil {
				return nil, err
			}
			if externUnionHasArrayU8Member(returnType) {
				if bytes, ok := externReflectU8SliceBytes(reflect.ValueOf(result)); ok {
					return externU8Result(i, bytes, value), nil
				}
			}
			if i == nil {
				return nil, fmt.Errorf("extern fast invoker requires interpreter fallback")
			}
			var reflected reflect.Value
			if result != nil {
				reflected = reflect.ValueOf(result)
			}
			return i.fromHostValue(returnType, reflected)
		}
	}
	return nil
}
