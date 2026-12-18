package interpreter

import (
	"reflect"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// Arrays cross a Go extern by ownership (spec §16.2). A mono Array u8
// argument lends its backing slice for the call. Every other array holds
// boxed runtime values, so the host gets a converted copy and its writes are
// copied back into the Able array after the call. A returned array is
// adopted without a copy unless it shares storage with an argument the host
// only borrowed.

var externArrayU8Type ast.TypeExpression = ast.Gen(ast.Ty("Array"), ast.Ty("u8"))

func externUnwrapInterfaceValue(value runtime.Value) runtime.Value {
	for {
		switch v := value.(type) {
		case runtime.InterfaceValue:
			value = v.Underlying
			continue
		case *runtime.InterfaceValue:
			if v == nil {
				return nil
			}
			value = v.Underlying
			continue
		}
		return value
	}
}

// externLendU8 returns the backing slice of a mono Array u8. Its capacity
// ends at its length, so a host append reallocates instead of writing past
// the Able elements.
func externLendU8(value runtime.Value) ([]byte, bool) {
	arr, ok := externUnwrapInterfaceValue(value).(*runtime.ArrayValue)
	if !ok || arr == nil {
		return nil, false
	}
	handle := arrayValueHandle(arr)
	if handle == 0 {
		return nil, false
	}
	bytes, ok, err := runtime.ArrayStoreMonoBorrowedU8BytesIfAvailable(handle)
	if err != nil || !ok {
		return nil, false
	}
	return bytes[:len(bytes):len(bytes)], true
}

// externSliceEnd identifies a slice's backing array by the address just past
// its capacity; two slices that share an array end at the same address.
func externSliceEnd(value reflect.Value) uintptr {
	value = externUnwrapHostReflectValue(value)
	if !value.IsValid() || value.Kind() != reflect.Slice || value.Cap() == 0 {
		return 0
	}
	return value.Pointer() + uintptr(value.Cap())*value.Type().Elem().Size()
}

// externDetachResult copies a result that shares storage with an argument:
// the host may return only arrays it owns.
func externDetachResult(result reflect.Value, args []reflect.Value) reflect.Value {
	end := externSliceEnd(result)
	if end == 0 {
		return result
	}
	for _, arg := range args {
		if externSliceEnd(arg) == end {
			return externDeepCopySlice(externUnwrapHostReflectValue(result))
		}
	}
	return result
}

func externDeepCopySlice(value reflect.Value) reflect.Value {
	out := reflect.MakeSlice(value.Type(), value.Len(), value.Len())
	reflect.Copy(out, value)
	if value.Type().Elem().Kind() == reflect.Slice {
		for idx := 0; idx < out.Len(); idx++ {
			if elem := out.Index(idx); !elem.IsNil() {
				elem.Set(externDeepCopySlice(elem))
			}
		}
	}
	return out
}

// externU8Result adopts a host []byte result, copying it only when it shares
// storage with the borrowed argument.
func externU8Result(i *Interpreter, result []byte, arg []byte) runtime.Value {
	if len(result) > 0 && externSliceEnd(reflect.ValueOf(result)) == externSliceEnd(reflect.ValueOf(arg)) {
		result = append([]byte(nil), result...)
	}
	if i != nil {
		return i.newOwnedU8ArrayValueFromBytes(result)
	}
	return runtime.ArrayStoreMonoValueFromOwnedU8Bytes(result)
}

// externWriteBack makes the host's writes to an array argument visible to
// Able after the call. A lent backing slice only needs its revision bumped;
// a converted copy is compared element by element and changed elements are
// stored. A nested array of the same length is written back in place, so
// Able aliases of it observe the writes.
func (i *Interpreter) externWriteBack(typeExpr ast.TypeExpression, value runtime.Value, host reflect.Value) error {
	if typeExpr != nil && i != nil {
		if expanded := expandTypeAliases(typeExpr, i.typeAliases, nil); expanded != nil {
			typeExpr = expanded
		}
	}
	value = externUnwrapInterfaceValue(value)
	for host.IsValid() && (host.Kind() == reflect.Interface || host.Kind() == reflect.Pointer) {
		if host.IsNil() {
			return nil
		}
		host = host.Elem()
	}
	switch t := typeExpr.(type) {
	case *ast.NullableTypeExpression:
		if _, ok := value.(runtime.NilValue); ok {
			return nil
		}
		return i.externWriteBack(t.InnerType, value, host)
	case *ast.UnionTypeExpression:
		if i == nil {
			return nil
		}
		for _, member := range t.Members {
			if member != nil && i.matchesType(member, value) {
				return i.externWriteBack(member, value, host)
			}
		}
		return nil
	case *ast.GenericTypeExpression:
		base, ok := t.Base.(*ast.SimpleTypeExpression)
		if !ok || base == nil || normalizeKernelAliasName(base.Name.Name) != "Array" {
			return nil
		}
		arr, ok := value.(*runtime.ArrayValue)
		if !ok || arr == nil || !host.IsValid() || host.Kind() != reflect.Slice {
			return nil
		}
		if lent, ok := externLendU8(arr); ok && externSliceEnd(reflect.ValueOf(lent)) == externSliceEnd(host) && len(lent) == host.Len() {
			handle := arrayValueHandle(arr)
			runtime.ArrayStoreMonoU8Touch(handle)
			if i != nil {
				i.invalidateArrayHandleValueView(handle)
			}
			return nil
		}
		if i == nil {
			return nil
		}
		return i.externWriteBackElements(t, arr, host)
	}
	return nil
}

func (i *Interpreter) externWriteBackElements(t *ast.GenericTypeExpression, arr *runtime.ArrayValue, host reflect.Value) error {
	elements, err := i.ArrayElements(arr)
	if err != nil {
		return err
	}
	handle := arrayValueHandle(arr)
	var elemExpr ast.TypeExpression
	if len(t.Arguments) > 0 {
		elemExpr = t.Arguments[0]
	}
	count := min(len(elements), host.Len())
	for idx := 0; idx < count; idx++ {
		current := externUnwrapInterfaceValue(elements[idx])
		hostElem := host.Index(idx)
		if nested, ok := current.(*runtime.ArrayValue); ok && nested != nil {
			if inner := externUnwrapHostReflectValue(hostElem); inner.IsValid() && inner.Kind() == reflect.Slice {
				if values, err := i.ArrayElements(nested); err == nil && len(values) == inner.Len() {
					if err := i.externWriteBack(elemExpr, nested, inner); err != nil {
						return err
					}
					continue
				}
			}
		}
		converted, err := i.fromHostValue(elemExpr, hostElem)
		if err != nil {
			return err
		}
		if valuesEqual(current, converted) {
			continue
		}
		if err := runtime.ArrayStoreWrite(handle, idx, converted); err != nil {
			return err
		}
		i.syncArrayHandleWriteAfterStore(handle, idx, converted)
		if elements, err = i.ArrayElements(arr); err != nil {
			return err
		}
	}
	return nil
}
