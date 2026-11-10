package interpreter

import "able/interpreter-go/pkg/runtime"

func methodScopeCallableValue(value runtime.Value) bool {
	return isCallableRuntimeValue(value)
}

func dynamicMethodReferenceValue(value runtime.Value) bool {
	switch value.(type) {
	case runtime.DynRefValue, *runtime.DynRefValue:
		return true
	default:
		return false
	}
}

// Retired namespace methods can remain in the nominal receiver registry. An
// imported name only exposes the functions in its current published version.
func (i *Interpreter) dynamicInherentMethodScopeFilter(env *runtime.Environment, name string, filter functionScopeFilter) functionScopeFilter {
	value, _, found := i.lookupMethodScopeCallableBinding(env, name)
	if found && dynamicMethodReferenceValue(value) {
		return filter
	}
	return functionScopeFilter{}
}

// Cache the lexical reference, not the namespace version it currently selects.
// Dynamic publication can change the target without changing the environment.
func (i *Interpreter) lookupMethodScopeCallable(env *runtime.Environment, name string) (runtime.Value, functionScopeFilter, bool) {
	value, filter, found := i.lookupMethodScopeCallableBinding(env, name)
	if !found {
		return value, filter, false
	}
	var ref runtime.DynRefValue
	switch actual := value.(type) {
	case runtime.DynRefValue:
		ref = actual
	case *runtime.DynRefValue:
		if actual == nil {
			return nil, functionScopeFilter{enabled: true}, true
		}
		ref = *actual
	default:
		return value, filter, true
	}
	resolved, err := i.resolveDynRef(ref)
	if err != nil || !isCallableRuntimeValue(resolved) {
		return nil, functionScopeFilter{enabled: true}, true
	}
	return resolved, functionScopeFilterFromValue(resolved), true
}

// When the selected family consists entirely of the imported binding, preserve
// its live call behavior. Spawn already snapshots this reference in its caller.
func (i *Interpreter) preserveDynamicMethodReference(env *runtime.Environment, name string, callable runtime.Value, filter functionScopeFilter) runtime.Value {
	if !filter.enabled {
		return callable
	}
	functions := functionOverloadsView(callable)
	if len(functions) == 0 {
		return callable
	}
	for _, function := range functions {
		if !filter.contains(function) {
			return callable
		}
	}
	value, _, found := i.lookupMethodScopeCallableBinding(env, name)
	if found {
		switch value.(type) {
		case runtime.DynRefValue, *runtime.DynRefValue:
			return value
		}
	}
	return callable
}
