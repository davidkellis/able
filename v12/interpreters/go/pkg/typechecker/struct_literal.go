package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

func (c *Checker) checkStructLiteral(env *Environment, expr *ast.StructLiteral, expectedType ...Type) ([]Diagnostic, Type) {
	var diags []Diagnostic
	if expr == nil {
		return nil, UnknownType{}
	}

	var (
		structName  string
		structInfo  StructType
		hasInfo     bool
		typeArgs    []Type
		structSubst map[string]Type
	)
	if len(expr.TypeArguments) > 0 {
		typeArgs = make([]Type, len(expr.TypeArguments))
		for i, arg := range expr.TypeArguments {
			typeArgs[i] = c.resolveTypeReference(arg)
		}
	}
	if expr.StructType != nil && expr.StructType.Name != "" {
		structName = expr.StructType.Name
		if typ, ok := c.lookupTypeName(structName); ok {
			switch resolved := typ.(type) {
			case StructType:
				structInfo = resolved
				hasInfo = true
			case AppliedType:
				if st, ok := resolved.Base.(StructType); ok {
					structInfo = st
					hasInfo = true
					if len(typeArgs) == 0 {
						typeArgs = append([]Type(nil), resolved.Arguments...)
					}
				}
			case AliasType:
				inst, _ := instantiateAlias(resolved, typeArgs)
				switch target := inst.(type) {
				case StructType:
					structInfo = target
					hasInfo = true
				case AppliedType:
					if st, ok := target.Base.(StructType); ok {
						structInfo = st
						hasInfo = true
						if len(typeArgs) == 0 {
							typeArgs = append([]Type(nil), target.Arguments...)
						}
					}
				}
			}
		}
		if !hasInfo {
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: unknown struct '%s'", structName),
				Node:    expr,
			})
		}
	}
	if hasInfo && structInfo.StructName != "" {
		structName = structInfo.StructName
	}

	if hasInfo {
		expected := len(structInfo.TypeParams)
		if expected > 0 {
			if provided := len(typeArgs); provided > 0 && provided != expected {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: struct '%s' expects %d type argument(s), got %d", structInfo.StructName, expected, provided),
					Node:    expr,
				})
			}
		}
		if len(structInfo.TypeParams) > 0 && len(typeArgs) > 0 {
			structSubst = make(map[string]Type, len(structInfo.TypeParams))
			for i, param := range structInfo.TypeParams {
				if param.Name == "" {
					continue
				}
				if i < len(typeArgs) && typeArgs[i] != nil {
					structSubst[param.Name] = typeArgs[i]
					continue
				}
				structSubst[param.Name] = UnknownType{}
			}
		}
	}

	// Without explicit arguments, the expected type supplies the literal's
	// arguments that its fields leave open (`HashMap { handle: ... }` in
	// `fn new() -> HashMap K V`), and with them the fields' expected types.
	var contextArgs []Type
	var contextSubst map[string]Type
	if hasInfo && len(typeArgs) == 0 && len(expectedType) != 0 {
		contextArgs = expectedStructArguments(structInfo, expectedType[0])
		for i, param := range structInfo.TypeParams {
			if param.Name == "" || i >= len(contextArgs) {
				continue
			}
			if contextSubst == nil {
				contextSubst = make(map[string]Type, len(structInfo.TypeParams))
			}
			contextSubst[param.Name] = contextArgs[i]
		}
	}

	fields := make(map[string]Type)
	seen := make(map[string]struct{})
	var positional []Type
	if hasInfo && len(structInfo.Positional) > 0 {
		positional = make([]Type, len(structInfo.Positional))
		copy(positional, structInfo.Positional)
	} else if expr.IsPositional {
		positional = make([]Type, len(expr.Fields))
	}

	for _, src := range expr.FunctionalUpdateSources {
		sourceDiags, sourceType := c.checkExpression(env, src)
		diags = append(diags, sourceDiags...)

		var matched bool
		switch st := sourceType.(type) {
		case StructInstanceType:
			if structName != "" && st.StructName != structName {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: functional update expects struct %s, got %s", structName, describeStructSource(sourceType)),
					Node:    src,
				})
				continue
			}
			for name, typ := range st.Fields {
				fields[name] = typ
			}
			if len(st.Positional) > 0 {
				positional = append([]Type(nil), st.Positional...)
			}
			matched = true
		case StructType:
			if structName != "" && st.StructName != structName {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: functional update expects struct %s, got %s", structName, describeStructSource(sourceType)),
					Node:    src,
				})
				continue
			}
			if st.Fields != nil {
				for name, typ := range st.Fields {
					fields[name] = typ
				}
			}
			if len(st.Positional) > 0 {
				positional = append([]Type(nil), st.Positional...)
			}
			matched = true
		default:
			if structName != "" {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: functional update expects struct %s, got %s", structName, describeStructSource(sourceType)),
					Node:    src,
				})
			} else {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: functional update source must be a struct (got %s)", typeName(sourceType)),
					Node:    src,
				})
			}
		}
		if !matched {
			continue
		}
	}

	ensurePos := func(idx int) {
		if positional == nil {
			return
		}
		if idx >= len(positional) {
			extended := make([]Type, idx+1)
			copy(extended, positional)
			positional = extended
		}
	}

	for idx, field := range expr.Fields {
		if field == nil {
			continue
		}
		var name string
		if field.Name != nil {
			name = field.Name.Name
		}
		if name == "" && !expr.IsPositional {
			diags = append(diags, Diagnostic{
				Message: "typechecker: struct field requires a name",
				Node:    field,
			})
			continue
		}
		if name != "" {
			if _, exists := seen[name]; exists {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: duplicate struct field '%s'", name),
					Node:    field,
				})
				continue
			}
			seen[name] = struct{}{}
		}

		valueExpr := field.Value
		if field.IsShorthand && valueExpr == nil && field.Name != nil {
			valueExpr = field.Name
		}
		// A concrete field type is the value's expected type, so a generic
		// constructor such as `Array.new()` takes the field's element type.
		var hint Type
		if hasInfo {
			if name != "" {
				hint = structInfo.Fields[name]
			} else if idx < len(structInfo.Positional) {
				hint = structInfo.Positional[idx]
			}
			contextual := false
			if hint != nil && len(structSubst) > 0 {
				hint = substituteType(hint, structSubst)
			} else if hint != nil && contextSubst != nil {
				hint = substituteType(hint, contextSubst)
				contextual = true
			}
			if hint != nil && (containsUnknownType(hint) || !contextual && typeHasTypeParameter(hint)) {
				hint = nil
			}
		}
		var valueDiags []Diagnostic
		var valueType Type
		if hint != nil {
			valueDiags, valueType = c.checkExpressionWithExpectedType(env, valueExpr, hint)
		} else {
			valueDiags, valueType = c.checkExpression(env, valueExpr)
		}
		diags = append(diags, valueDiags...)

		expected := Type(UnknownType{})
		if hasInfo {
			if name != "" {
				if len(structInfo.Fields) > 0 {
					if t, ok := structInfo.Fields[name]; ok {
						expected = t
						if len(structSubst) > 0 {
							expected = substituteType(expected, structSubst)
						}
					} else {
						diags = append(diags, Diagnostic{
							Message: fmt.Sprintf("typechecker: struct '%s' has no field '%s'", structInfo.StructName, name),
							Node:    field,
						})
					}
				} else {
					diags = append(diags, Diagnostic{
						Message: fmt.Sprintf("typechecker: struct '%s' has no field '%s'", structInfo.StructName, name),
						Node:    field,
					})
				}
			} else if idx < len(structInfo.Positional) {
				expected = structInfo.Positional[idx]
				if len(structSubst) > 0 {
					expected = substituteType(expected, structSubst)
				}
			} else {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: positional field %d out of range for struct '%s'", idx, structInfo.StructName),
					Node:    field,
				})
			}
		}
		if adopted, ok := c.adoptNumericLiteralContext(valueExpr, valueType, expected); ok {
			valueType = adopted
		}

		chosen := expected
		if (chosen == nil || isUnknownType(chosen) || isTypeParameter(chosen)) && valueType != nil && !isUnknownType(valueType) {
			chosen = valueType
		}
		if expected != nil && !isUnknownType(expected) && valueType != nil && !isUnknownType(valueType) {
			if detail := c.staticInterfaceUpcastAmbiguity(valueType, expected); detail != "" {
				diags = append(diags, Diagnostic{Message: "typechecker: " + detail, Node: field.Value})
			} else if msg, ok := literalMismatchMessage(valueType, expected); ok {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: %s", msg),
					Node:    field.Value,
				})
			} else if !c.typeAssignableInExpectedContext(valueType, expected) {
				label := name
				if label == "" {
					label = fmt.Sprintf("#%d", idx)
				}
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: struct field '%s' expects %s, got %s", label, typeName(expected), typeName(valueType)),
					Node:    field.Value,
				})
			}
		}

		if name != "" {
			fields[name] = chosen
		} else {
			ensurePos(idx)
			if positional != nil {
				positional[idx] = chosen
			}
		}
	}

	if hasInfo && len(structInfo.TypeParams) > 0 && len(typeArgs) == 0 {
		subst := make(map[string]Type)
		inferred := StructInstanceType{
			StructName: structName,
			Fields:     fields,
			Positional: positional,
		}
		// The declaration's own parameters stay open so the fields bind them.
		params := make([]Type, len(structInfo.TypeParams))
		for i, param := range structInfo.TypeParams {
			if param.Name != "" {
				params[i] = TypeParameterType{ParameterName: param.Name}
			}
		}
		diags = append(diags, c.inferStructArguments(structInfo, params, inferred, subst, expr, -1)...)
		typeArgs = make([]Type, len(structInfo.TypeParams))
		for i, param := range structInfo.TypeParams {
			if param.Name == "" {
				typeArgs[i] = UnknownType{}
				continue
			}
			if arg, ok := subst[param.Name]; ok && arg != nil && !isUnknownType(arg) {
				typeArgs[i] = arg
				continue
			}
			if i < len(contextArgs) {
				typeArgs[i] = contextArgs[i]
				continue
			}
			typeArgs[i] = UnknownType{}
		}
	}

	instance := StructInstanceType{
		StructName: structName,
		Fields:     fields,
		Positional: positional,
		TypeArgs:   typeArgs,
	}
	c.infer.set(expr, instance)
	return diags, instance
}

func describeStructSource(t Type) string {
	switch st := t.(type) {
	case StructInstanceType:
		if st.StructName != "" {
			return st.StructName
		}
	case StructType:
		if st.StructName != "" {
			return st.StructName
		}
	}
	return typeName(t)
}

// expectedStructArguments returns the type arguments an expected type gives a
// literal of st, with Unknown for any it leaves open, or nil.
func expectedStructArguments(st StructType, expected Type) []Type {
	var args []Type
	switch typ := expected.(type) {
	case StructInstanceType:
		if typ.StructName == st.StructName {
			args = typ.TypeArgs
		}
	case AppliedType:
		if base, ok := typ.Base.(StructType); ok && base.StructName == st.StructName {
			args = typ.Arguments
		}
	}
	if len(args) != len(st.TypeParams) {
		return nil
	}
	known := false
	out := make([]Type, len(args))
	for i, arg := range args {
		if arg == nil || containsUnknownType(arg) {
			out[i] = UnknownType{}
			continue
		}
		out[i] = arg
		known = true
	}
	if !known {
		return nil
	}
	return out
}
