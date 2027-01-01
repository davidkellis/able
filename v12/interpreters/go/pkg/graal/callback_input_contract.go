package graal

import (
	"slices"

	"able/interpreter-go/pkg/ast"
)

// A callable's inputs can be known before its generic result. Infer the lambda
// body using those inputs, then bind the result through ordinary call inference.
func (g *gen) formalCallbackInputs(fn *fnSig, index int, bound map[string]valType) ([]valType, bool) {
	if fn == nil || fn.fn == nil || index >= len(fn.fn.Params) {
		return nil, false
	}
	defer enterFunctionTypes(fn)()
	context := g.inferenceContext(fn)
	return callbackContractInputs(paramTypeExpr(fn.fn.Params[index]), context.structs, context.ifaces,
		mergeSubst(fn.subst, bound), map[any]bool{})
}

func callbackContractInputs(expr ast.TypeExpression, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, bound map[string]valType, visiting map[any]bool) ([]valType, bool) {
	switch value := expr.(type) {
	case *ast.NullableTypeExpression:
		return callbackContractInputs(value.InnerType, structs, ifaces, bound, visiting)
	case *ast.ResultTypeExpression:
		return callbackContractInputs(value.InnerType, structs, ifaces, bound, visiting)
	case *ast.FunctionTypeExpression:
		inputs := make([]valType, len(value.ParamTypes))
		for i, input := range value.ParamTypes {
			typ, err := resolveTypeEnv(input, structs, ifaces, bound)
			if err != nil {
				return nil, false
			}
			inputs[i] = valueType(typ)
		}
		return inputs, true
	case *ast.SimpleTypeExpression:
		if value.Name == nil {
			return nil, false
		}
		name := value.Name.Name
		if typ, found := bound[name]; found && typ.kind == kindFunc {
			return functionShape(typ).params, true
		}
		target := typeAliases[name]
		if target == nil || visiting[target] {
			return nil, false
		}
		visiting[target] = true
		defer delete(visiting, target)
		previous := currentTypes()
		defer previous.activate()
		if home := aliasHomes[name]; home != nil {
			home.types.activate()
			structs, ifaces = home.structs, home.ifaces
		}
		return callbackContractInputs(target, structs, ifaces, bound, visiting)
	case *ast.GenericTypeExpression:
		name, ok := typeNameOf(value.Base)
		if !ok || structTemplates[name] != nil || ifaces[name] != nil || unionTemplates[name] != nil {
			return nil, false
		}
		template := aliasTemplates[name]
		if template == nil || visiting[template] || len(template.params) != len(value.Arguments) {
			return nil, false
		}
		visiting[template] = true
		defer delete(visiting, template)
		local := copyEnv(bound)
		for _, parameter := range template.params {
			delete(local, parameter)
		}
		for i, argument := range value.Arguments {
			if typ, err := resolveTypeEnv(argument, structs, ifaces, bound); err == nil {
				local[template.params[i]] = typ
			}
		}
		previous := currentTypes()
		defer previous.activate()
		if template.home != nil {
			template.home.types.activate()
			structs, ifaces = template.home.structs, template.home.ifaces
		}
		return callbackContractInputs(template.target, structs, ifaces, local, visiting)
	}
	return nil, false
}

// boundCallbackInputs is the input of a parameter `f: F` with a bound
// `F: Apply A R`. While A is open, another argument may settle it.
func (g *gen) boundCallbackInputs(fn *fnSig, index int, bound map[string]valType) ([]valType, bool, error) {
	if fn == nil || fn.fn == nil || index >= len(fn.fn.Params) {
		return nil, false, nil
	}
	name, simple := typeNameOf(paramTypeExpr(fn.fn.Params[index]))
	if !simple || !slices.Contains(fn.typeParams, name) {
		return nil, false, nil
	}
	defer enterFunctionTypes(fn)()
	context := g.inferenceContext(fn)
	for _, constraint := range fn.boundsOf(name) {
		applied, ok := constraint.InterfaceType.(*ast.GenericTypeExpression)
		if !ok || len(applied.Arguments) != 2 {
			continue
		}
		base, _ := typeNameOf(applied.Base)
		if iface := context.ifaces[base]; iface == nil || iface.name != "Apply" {
			continue
		}
		input, err := resolveTypeEnv(applied.Arguments[0], context.structs, context.ifaces, mergeSubst(fn.subst, bound))
		if err != nil {
			if open, ok := typeNameOf(applied.Arguments[0]); ok && slices.Contains(fn.typeParams, open) {
				return nil, false, &pendingTypeArgument{name: open}
			}
			return nil, false, nil
		}
		return []valType{valueType(input)}, true, nil
	}
	return nil, false, nil
}

// boundsOf lists the written bounds of a type parameter.
func (tmpl *fnSig) boundsOf(name string) []*ast.InterfaceConstraint {
	bounds := slices.Clone(tmpl.dependentBounds[name])
	for _, parameter := range tmpl.fn.GenericParams {
		if parameter != nil && parameter.Name != nil && parameter.Name.Name == name {
			bounds = append(bounds, parameter.Constraints...)
		}
	}
	for _, clause := range tmpl.fn.WhereClause {
		if clause == nil {
			continue
		}
		if subject, ok := typeNameOf(clause.TypeParam); ok && subject == name {
			bounds = append(bounds, clause.Constraints...)
		}
	}
	return bounds
}
