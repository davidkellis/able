package typechecker

func mergeFunctionOverload(existing Type, next FunctionType, same func(a, b FunctionType) bool) (Type, bool, bool) {
	switch current := existing.(type) {
	case FunctionType:
		if same(current, next) {
			return existing, true, true
		}
		return FunctionOverloadType{Overloads: []FunctionType{current, next}}, true, false
	case FunctionOverloadType:
		for _, overload := range current.Overloads {
			if same(overload, next) {
				return existing, true, true
			}
		}
		merged := make([]FunctionType, 0, len(current.Overloads)+1)
		merged = append(merged, current.Overloads...)
		merged = append(merged, next)
		return FunctionOverloadType{Overloads: merged}, true, false
	default:
		return existing, false, false
	}
}

func hasExactFunctionSignature(existing Type, next FunctionType) bool {
	switch current := existing.(type) {
	case FunctionType:
		return typesEquivalentForSignature(current, next)
	case FunctionOverloadType:
		for _, overload := range current.Overloads {
			if typesEquivalentForSignature(overload, next) {
				return true
			}
		}
	}
	return false
}

// combineMethodFunctions gives the functions of one name that `methods` blocks
// of several types or packages export (spec 9.3): their receivers tell them
// apart, as those of overloads do. One reached twice counts once. They are
// given generic in the type parameters of their blocks as well (withBlockParams),
// which a function that stands alone leaves to its receiver, so that
// `choose<U>(box, x)` names only its own.
func combineMethodFunctions(existing, next Type) (Type, bool) {
	var added []FunctionType
	switch value := next.(type) {
	case FunctionType:
		added = []FunctionType{value}
	case FunctionOverloadType:
		added = value.Overloads
	default:
		return existing, false
	}
	if fn, ok := existing.(FunctionType); ok && isUnknownFunctionSignature(fn) {
		return existing, true // an overloaded one: the call decides
	}
	for _, fn := range added {
		if isUnknownFunctionSignature(fn) {
			return fn, true
		}
		merged, ok, _ := mergeFunctionOverload(existing, fn, sameFunction)
		if !ok {
			return existing, false
		}
		existing = merged
	}
	return existing, true
}
