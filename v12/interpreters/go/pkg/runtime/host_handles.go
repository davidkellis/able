package runtime

import (
	"fmt"
	"reflect"
)

// Host references have identity, unlike a copied Go value. Require the host
// provider to box value payloads, slices and closures in an object of its own.
func NewHostHandleValue(kind string, host any) (*HostHandleValue, error) {
	if kind != "IoHandle" && kind != "ProcHandle" {
		return nil, fmt.Errorf("invalid opaque host primitive %s", kind)
	}
	value := reflect.ValueOf(host)
	if !value.IsValid() {
		return nil, fmt.Errorf("%s cannot wrap a nil host object", kind)
	}
	switch value.Kind() {
	case reflect.Pointer, reflect.Chan, reflect.Map, reflect.UnsafePointer:
		if value.IsNil() {
			return nil, fmt.Errorf("%s cannot wrap a nil host object", kind)
		}
	default:
		return nil, fmt.Errorf("%s needs a host reference; box %s in a host object", kind, value.Type())
	}
	return &HostHandleValue{HandleType: kind, Value: host}, nil
}

func (handle *HostHandleValue) identity() (reflect.Type, uintptr) {
	if handle == nil {
		return nil, 0
	}
	value := reflect.ValueOf(handle.Value)
	if value.IsValid() {
		switch value.Kind() {
		case reflect.Pointer, reflect.Chan, reflect.Map, reflect.UnsafePointer:
			return value.Type(), value.Pointer()
		}
	}
	// Internal uninitialized test carriers have no host object. They must not
	// acquire another carrier's identity merely because both payloads are nil.
	return reflect.TypeOf(handle), reflect.ValueOf(handle).Pointer()
}

func (handle *HostHandleValue) Equal(other *HostHandleValue) bool {
	if handle == nil || other == nil {
		return handle == other
	}
	if handle.HandleType != other.HandleType {
		return false
	}
	leftType, left := handle.identity()
	rightType, right := other.identity()
	return leftType == rightType && left == right
}

func (handle *HostHandleValue) IdentityHash() uint64 {
	_, pointer := handle.identity()
	return uint64(pointer)
}

func (handle *HostHandleValue) Display() string {
	if handle != nil && (handle.HandleType == "IoHandle" || handle.HandleType == "ProcHandle") {
		return "<" + handle.HandleType + ">"
	}
	return "<host handle>"
}
