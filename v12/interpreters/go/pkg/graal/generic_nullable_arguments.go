package graal

import "able/interpreter-go/pkg/ast"

// Explicit types belong to the caller, while the final parameter belongs to
// its declaration. Complete only a proven nullable tail; unresolved parameters
// remain available to the ordinary inference and partial-application paths.
func completeGenericNullableArguments(fn *fnSig, call *ast.FunctionCall, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, callerSubst ...map[string]valType) []ast.Expression {
	args := call.Arguments
	if len(args)+1 != len(fn.fn.Params) {
		return args
	}
	bound := copyEnv(fn.subst)
	if len(call.TypeArguments) > 0 {
		names := sourceTypeParameters(fn)
		if len(names) != len(call.TypeArguments) {
			return args
		}
		var subst map[string]valType
		if len(callerSubst) > 0 {
			subst = callerSubst[0]
		}
		for index, argument := range call.TypeArguments {
			typ, err := resolveTypeArgument(argument, structs, ifaces, subst)
			if err != nil {
				return args // The ordinary call path supplies the diagnostic.
			}
			bound[names[index]] = typ
		}
	}
	defer enterFunctionTypes(fn)()
	if fn.home != nil {
		structs, ifaces = fn.home.structs, fn.home.ifaces
	}
	tail := paramTypeExpr(fn.fn.Params[len(fn.fn.Params)-1])
	typ, err := resolveTypeEnv(tail, structs, ifaces, bound)
	if err == nil && nullableParameter(valueType(typ)) {
		return append(append([]ast.Expression(nil), args...), ast.Nil())
	}
	return args
}
