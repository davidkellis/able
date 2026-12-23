package typechecker

import "able/interpreter-go/pkg/ast"

// inferLiteralFieldArguments binds a generic struct's type parameters from a
// literal's field values (§4.1.6), in source order. Fields only a functional
// update supplies bind what is left.
func (c *Checker) inferLiteralFieldArguments(info StructType, expr *ast.StructLiteral, valueTypes []Type, fields map[string]Type, positional []Type, subst map[string]Type) []Diagnostic {
	var diags []Diagnostic
	seen := make(map[string]bool, len(expr.Fields))
	for idx, field := range expr.Fields {
		if field == nil {
			continue
		}
		var declared Type
		if field.Name != nil {
			declared = info.Fields[field.Name.Name]
			seen[field.Name.Name] = true
		} else if idx < len(info.Positional) {
			declared = info.Positional[idx]
		}
		var node ast.Node = field
		if field.Value != nil {
			node = field.Value
		}
		value := c.withoutUnboundParameters(valueTypes[idx])
		diags = append(diags, c.inferTypeArguments(declared, value, subst, node, idx)...)
	}
	if len(expr.FunctionalUpdateSources) != 0 {
		for name, declared := range info.Fields {
			if !seen[name] {
				diags = append(diags, c.inferTypeArguments(declared, fields[name], subst, expr, -1)...)
			}
		}
	}
	return diags
}

// instantiateLiteralFields gives a literal's fields their declared types under
// its type arguments, keeping the value's own type where an argument is open.
func instantiateLiteralFields(info StructType, args []Type, fields map[string]Type, positional []Type) {
	subst := make(map[string]Type, len(info.TypeParams))
	for i, param := range info.TypeParams {
		if param.Name != "" && i < len(args) {
			subst[param.Name] = args[i]
		}
	}
	for name, declared := range info.Fields {
		if current, set := fields[name]; set {
			fields[name] = instantiatedFieldType(declared, current, subst)
		}
	}
	for i := range positional {
		if i < len(info.Positional) {
			positional[i] = instantiatedFieldType(info.Positional[i], positional[i], subst)
		}
	}
}

func instantiatedFieldType(declared, current Type, subst map[string]Type) Type {
	typ := substituteType(declared, subst)
	if containsUnknownType(typ) && current != nil && !isUnknownType(current) && !exactTypeEquivalent(current, declared) {
		return current
	}
	return typ
}

// withoutUnboundParameters replaces type parameters that nothing in scope
// declares, left by a generic call its own arguments did not fix, by Unknown.
func (c *Checker) withoutUnboundParameters(t Type) Type {
	unbound := make(map[string]Type)
	for _, name := range typeParameterNames(t) {
		if !c.typeParamInScope(name) {
			unbound[name] = UnknownType{}
		}
	}
	if len(unbound) == 0 {
		return t
	}
	return substituteType(t, unbound)
}
