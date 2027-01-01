package graal

import "slices"

var builtinFunctions = []string{"print", "same", "future_yield", "future_cancelled", "future_flush", "future_pending_tasks"}

// builtinFunctionValue names the kernel function that stands for a built-in one
// where it is used as a value (`xs.each(print)`), or "".
func builtinFunctionValue(name string) string {
	if slices.Contains(builtinFunctions, name) {
		return "__able_" + name
	}
	return ""
}

// namedGenericFunction is the value of a generic function that shares its name
// with no method in scope.
func (g *gen) namedGenericFunction(name string) (*genericLambdaPlan, bool, error) {
	if activeGlobals.hasMethodNamed(name) {
		return nil, false, nil
	}
	return g.namedGenericValue(g.functionNamed(name))
}

// functionNamed gives the function, or its overloads and generic one, that name
// has as a value.
func (g *gen) functionNamed(name string) (concrete, template *fnSig) {
	concrete, template = g.fns[name], g.generics[name]
	if value := builtinFunctionValue(name); value != "" && concrete == nil && template == nil && kernelHashScope != nil {
		return kernelHashScope.fnByName[value], kernelHashScope.generics[value]
	}
	return concrete, template
}
