package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// partialArgumentTypes leaves a whole-argument placeholder untyped; its
// parameter type comes from the other arguments.
func (g *gen) partialArgumentTypes(args []ast.Expression) ([]valType, error) {
	types := make([]valType, len(args))
	for i, arg := range args {
		if _, placeholder := arg.(*ast.PlaceholderExpression); placeholder {
			continue
		}
		typ, err := g.inferHandleType(arg)
		if err != nil {
			return nil, err
		}
		types[i] = typ
	}
	return types, nil
}

func (g *gen) partialExplicitTypes(explicit []ast.TypeExpression) ([]valType, error) {
	types := make([]valType, len(explicit))
	for i, expr := range explicit {
		typ, err := g.typeOf(expr)
		if err != nil {
			return nil, err
		}
		types[i] = typ
	}
	return types, nil
}

func (g *gen) partialFunctionParameters(fn *fnSig, args []ast.Expression, explicit []ast.TypeExpression) ([]valType, error) {
	if !fn.generic {
		return fn.params, nil
	}
	actual, err := g.partialArgumentTypes(args)
	if err != nil {
		return nil, err
	}
	typeArgs, err := g.partialExplicitTypes(explicit)
	if err != nil {
		return nil, err
	}
	bound := mergeSubst(nil, fn.subst)
	if len(typeArgs) != 0 {
		names := sourceTypeParameters(fn)
		if len(names) != len(typeArgs) {
			return nil, g.fail(fn.fn, "function %s expects %d type arguments", fn.name, len(names))
		}
		for i, name := range names {
			bound[name] = typeArgs[i]
		}
	}
	defer enterFunctionTypes(fn)()
	structs, ifaces := g.structs, g.ifaces
	if fn.home != nil {
		structs, ifaces = fn.home.structs, fn.home.ifaces
	}
	return g.partialParameters(fn.fn, 0, valType{}, bound, fn.typeParams, actual, structs, ifaces)
}

// Only argument and complete callable-parameter contexts supply overload
// applicability. The result type never chooses a declaration.
func (g *gen) partialParameters(fn *ast.FunctionDefinition, offset int, self valType, bound map[string]valType, names []string, actual []valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) ([]valType, error) {
	isParam := map[string]bool{}
	for _, name := range names {
		isParam[name] = true
	}
	for i, typ := range actual {
		if i+offset >= len(fn.Params) {
			return nil, g.fail(fn, "too many partial arguments")
		}
		if typ.kind == 0 {
			continue
		}
		if err := bindTypeExpr(paramTypeExpr(fn.Params[i+offset]), typ, bound, isParam, structs, ifaces, nil); err != nil {
			return nil, err
		}
	}
	if g.hinted && g.hint.kind == kindFunc {
		context := functionShape(g.hint).params
		start := offset + len(actual)
		if len(context) == len(fn.Params)-start {
			for i, typ := range context {
				if err := bindTypeExpr(paramTypeExpr(fn.Params[start+i]), typ, bound, isParam, structs, ifaces, nil); err != nil {
					return nil, err
				}
			}
		}
	}
	params := make([]valType, len(fn.Params)-offset)
	for i, param := range fn.Params[offset:] {
		_, typ, err := paramType(param, structs, self, ifaces, bound)
		if err != nil {
			return nil, fmt.Errorf("partial callable parameter: %w", err)
		}
		params[i] = typ
	}
	return params, nil
}

func (g *gen) partialMethodParameters(method *methodTarget, value valType, bound map[string]valType, args []ast.Expression, explicit []ast.TypeExpression) ([]valType, error) {
	actual, err := g.partialArgumentTypes(args)
	if err != nil {
		return nil, err
	}
	typeArgs, err := g.partialExplicitTypes(explicit)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, param := range method.ownerParams {
		if _, supplied := bound[param.Name.Name]; !supplied {
			names = append(names, param.Name.Name)
		}
	}
	for _, param := range method.fn.GenericParams {
		names = append(names, param.Name.Name)
	}
	if len(typeArgs) != 0 {
		sourceNames := sourceTypeParameters(&fnSig{typeParams: names})
		if len(typeArgs) != len(sourceNames) {
			return nil, g.fail(method.fn, "method expects %d type arguments", len(sourceNames))
		}
		for i, name := range sourceNames {
			bound[name] = typeArgs[i]
		}
	}
	structs, ifaces, leave := method.enter()
	defer leave()
	offset := 1
	if method.static {
		offset = 0
	}
	return g.partialParameters(method.fn, offset, value, bound, names, actual, structs, ifaces)
}
