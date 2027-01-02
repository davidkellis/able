package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// checkDynamicStructLiteral checks the values of a literal of a dynimported
// struct, whose declaration exists only at run time.
func (c *Checker) checkDynamicStructLiteral(env *Environment, expr *ast.StructLiteral) ([]Diagnostic, Type) {
	var diags []Diagnostic
	for _, source := range expr.FunctionalUpdateSources {
		sourceDiags, _ := c.checkExpression(env, source)
		diags = append(diags, sourceDiags...)
	}
	for _, field := range expr.Fields {
		if field == nil {
			continue
		}
		value := field.Value
		if value == nil && field.IsShorthand && field.Name != nil {
			value = field.Name
		}
		fieldDiags, _ := c.checkExpression(env, value)
		diags = append(diags, fieldDiags...)
	}
	return diags, UnknownType{}
}

func (c *Checker) checkStructLiteral(env *Environment, expr *ast.StructLiteral, expectedType ...Type) ([]Diagnostic, Type) {
	var diags []Diagnostic
	if expr == nil {
		return nil, UnknownType{}
	}
	expr.TypeArguments = c.writtenTypeArguments(expr.TypeArguments)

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
		typ, ok := c.lookupTypeName(structName)
		if !ok && c.bodySelf.named(structName) && c.bodySelf.self != nil {
			typ, ok = c.bodySelf.self, true
		}
		if ok {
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
			if imported, ok := env.Lookup(structName); ok && isUnknownType(imported) {
				return c.checkDynamicStructLiteral(env, expr)
			}
			diags = append(diags, Diagnostic{
				Message: c.unknownStructMessage(env, structName),
				Node:    expr,
			})
		}
	}
	if hasInfo && structInfo.StructName != "" {
		structName = structInfo.StructName
	}
	if hasInfo && len(structInfo.Positional) > 0 && len(expr.FunctionalUpdateSources) == 0 {
		expr.UsePositionalFields()
	}

	if hasInfo {
		diags = append(diags, structLiteralShapeDiagnostics(structInfo, expr)...)
		if len(expr.TypeArguments) != 0 {
			diags = append(diags, c.literalBoundDiagnostics(structInfo, typeArgs, expr)...)
		}
	}

	fields := make(map[string]Type)
	if len(expr.FunctionalUpdateSources) != 0 {
		var sourceDiags []Diagnostic
		sourceDiags, typeArgs = c.checkUpdateSources(env, expr, structInfo, structName, typeArgs, fields)
		diags = append(diags, sourceDiags...)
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
		contextArgs = c.expectedLiteralArguments(structInfo, expectedType[0])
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

	// Unless written, the struct's own type parameters are still to be inferred.
	open := make(map[string]bool)
	if len(structSubst) == 0 {
		for _, param := range structInfo.TypeParams {
			open[param.Name] = true
		}
	}
	fieldFits := c.argumentFits(open)

	valueTypes := make([]Type, len(expr.Fields))
	seen := make(map[string]struct{})
	var positional []Type
	if hasInfo && len(structInfo.Positional) > 0 {
		positional = make([]Type, len(structInfo.Positional))
		copy(positional, structInfo.Positional)
	} else if expr.IsPositional {
		positional = make([]Type, len(expr.Fields))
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
		// The field's type is the value's expected type once the literal's
		// arguments are known, so a generic constructor such as `Array.new()`
		// takes the field's element type. Type parameters left in it then are
		// those of the enclosing function.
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
				contextual = true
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
			if hasInfo && len(typeArgs) == 0 {
				declared := structInfo.Fields[name]
				if name == "" && idx < len(structInfo.Positional) {
					declared = structInfo.Positional[idx]
				}
				valueType = c.upcastArrayLiteral(valueExpr, valueType, declared)
			}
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
					message := fmt.Sprintf("typechecker: struct '%s' has no field '%s'", structInfo.StructName, name)
					if len(structInfo.Positional) > 0 {
						message = fmt.Sprintf("typechecker: the fields of struct '%s' have no names: give the values in order, without '%s:'", structInfo.StructName, name)
					}
					diags = append(diags, Diagnostic{Message: message, Node: field})
				}
			} else if idx < len(structInfo.Positional) {
				expected = structInfo.Positional[idx]
				if len(structSubst) > 0 {
					expected = substituteType(expected, structSubst)
				}
			} else {
				message := fmt.Sprintf("typechecker: struct '%s' has %d fields, and this is value %d", structInfo.StructName, len(structInfo.Positional), idx+1)
				if len(structInfo.Fields) > 0 {
					message = fmt.Sprintf("typechecker: the fields of struct '%s' have names: write `name: value`", structInfo.StructName)
				}
				diags = append(diags, Diagnostic{Message: message, Node: field})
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
				diags = append(diags, Diagnostic{Message: "typechecker: " + detail, Node: valueExpr})
			} else if msg, ok := literalMismatchMessage(valueType, expected); ok {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: %s", msg),
					Node:    valueExpr,
				})
			} else if !fieldFits(valueType, expected) {
				label := name
				if label == "" {
					label = fmt.Sprintf("#%d", idx)
				}
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: struct field '%s' expects %s, got %s%s", label, typeName(expected), typeName(valueType), c.ambiguityNote(valueType, expected)+c.earlierUseNote(env, valueExpr)),
					Node:    valueExpr,
				})
			}
		}

		valueTypes[idx] = valueType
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
		diags = append(diags, c.inferLiteralFieldArguments(structInfo, expr, valueTypes, fields, positional, subst)...)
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
		if widened, ok := c.widenStructLiteralToExpected(structInfo, expr, valueTypes, typeArgs, contextArgs, positional != nil, expectedType); ok {
			typeArgs = widened
			// Record the arguments, as a call records its inferred ones, so
			// the runtimes build the instance the checker typed.
			labels := make([]ast.TypeExpression, len(widened))
			for i, arg := range widened {
				labels[i] = c.inferredTypeLabel(arg)
			}
			expr.TypeArguments = labels
		}
		if len(expr.TypeArguments) == 0 {
			diags = append(diags, c.literalBoundDiagnostics(structInfo, typeArgs, expr)...)
		}
		instantiateLiteralFields(structInfo, typeArgs, fields, positional)
	}

	instance := StructInstanceType{
		StructName: structName,
		Package:    structInfo.Package,
		Fields:     fields,
		Positional: positional,
		TypeArgs:   typeArgs,
	}
	if !hasInfo && c.importsMissing && len(typeArgs) == 0 {
		// An imported struct may be generic: `MapEntry` alone is no type.
		c.infer.set(expr, UnknownType{})
		return diags, UnknownType{}
	}
	c.infer.set(expr, instance)
	if hasInfo && len(structInfo.TypeParams) > 0 && c.openStructValue(expr, valueTypes) {
		c.noteOpenValue(expr, instance)
	}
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

// expectedLiteralArguments also reads them from the one implementation through
// which the struct is the expected interface, as for a call (spec 7.1.4).
func (c *Checker) expectedLiteralArguments(st StructType, expected Type) []Type {
	if args := expectedStructArguments(st, expected); args != nil || len(st.TypeParams) == 0 {
		return args
	}
	literal := AppliedType{Base: st, Arguments: make([]Type, len(st.TypeParams))}
	for i, param := range st.TypeParams {
		literal.Arguments[i] = TypeParameterType{ParameterName: param.Name}
	}
	bound := map[string]Type{}
	if !c.inferThroughExpectedInterface(literal, expected, bound) {
		return nil
	}
	args := make([]Type, len(st.TypeParams))
	for i, param := range st.TypeParams {
		if args[i] = bound[param.Name]; args[i] == nil {
			args[i] = UnknownType{}
		}
	}
	return args
}

// expectedStructArguments returns the type arguments an expected type gives a
// literal of st, with Unknown for any it leaves open, or nil.
func expectedStructArguments(st StructType, expected Type) []Type {
	if members, ok := unionInferenceMembers(expected); ok {
		// Only a union with one instance of the struct says which.
		var found []Type
		for _, member := range members {
			if arguments := expectedStructArguments(st, member); arguments != nil {
				if found != nil {
					return nil
				}
				found = arguments
			}
		}
		return found
	}
	var args []Type
	switch typ := expected.(type) {
	case AliasType:
		return expectedStructArguments(st, typ.Target)
	case NullableType:
		return expectedStructArguments(st, typ.Inner)
	case StructInstanceType:
		if sameStruct(typ.StructName, typ.Package, st.StructName, st.Package) {
			args = typ.TypeArgs
		}
	case AppliedType:
		if base, ok := typ.Base.(StructType); ok && sameStruct(base.StructName, base.Package, st.StructName, st.Package) {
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

// widenStructLiteralToExpected applies §7.1.4's widening to a generic struct
// literal (§6.1.8: its arguments are inferred from the fields and the
// expected type): when the arguments its fields bind (`V = nil` for
// `value: nil`) give a type the expected type does not accept
// (`Box String ?i32`), the expected type's arguments are used instead,
// provided every field value is assignable to its field type under them.
func (c *Checker) widenStructLiteralToExpected(info StructType, expr *ast.StructLiteral, valueTypes []Type, inferred []Type, contextArgs []Type, positional bool, expectedType []Type) ([]Type, bool) {
	if len(contextArgs) != len(info.TypeParams) || len(expectedType) == 0 || expectedType[0] == nil {
		return nil, false
	}
	current := StructInstanceType{StructName: info.StructName, Package: info.Package, TypeArgs: inferred}
	if c.typeAssignableInExpectedContext(current, expectedType[0]) {
		return nil, false
	}
	widened := make([]Type, len(inferred))
	subst := make(map[string]Type, len(info.TypeParams))
	changed := false
	for i, param := range info.TypeParams {
		widened[i] = inferred[i]
		if i < len(contextArgs) && contextArgs[i] != nil && !isUnknownType(contextArgs[i]) {
			if widened[i] == nil || !typesEquivalentForSignature(widened[i], contextArgs[i]) {
				changed = true
			}
			widened[i] = contextArgs[i]
		}
		if param.Name != "" {
			subst[param.Name] = widened[i]
		}
	}
	if !changed {
		return nil, false
	}
	for idx, field := range expr.Fields {
		if field == nil || idx >= len(valueTypes) || valueTypes[idx] == nil || isUnknownType(valueTypes[idx]) {
			continue
		}
		var declared Type
		if positional {
			if idx < len(info.Positional) {
				declared = info.Positional[idx]
			}
		} else if field.Name != nil {
			declared = info.Fields[field.Name.Name]
		}
		if declared == nil {
			continue
		}
		if !c.typeAssignableInExpectedContext(valueTypes[idx], substituteType(declared, subst)) {
			return nil, false
		}
	}
	return widened, true
}
