package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

type patternIntent struct {
	declarationNames map[string]struct{}
	allowFallback    bool
	// reportMismatch reports a destructured reassignment whose value does
	// not fit the binding's type (spec 5.1.3); a plain `x = v` is reported by
	// the assignment itself.
	reportMismatch bool
}

func (c *Checker) bindPattern(env *Environment, target ast.AssignmentTarget, valueType Type, allowDefine bool, intent *patternIntent) []Diagnostic {
	if target == nil {
		return nil
	}

	switch pat := target.(type) {
	case *ast.Identifier:
		if pat == nil {
			return nil
		}
		if allowDefine {
			if intent == nil || intent.declarationNames == nil {
				env.Define(pat.Name, valueType)
			} else {
				if _, ok := intent.declarationNames[pat.Name]; ok {
					env.Define(pat.Name, valueType)
				} else {
					binding, had := env.bindingTypeOf(pat.Name)
					_, mismatch := reassignBinding(env, pat.Name, valueType)
					if mismatch != nil && intent.reportMismatch {
						c.infer.set(pat, valueType)
						return []Diagnostic{bindingMismatchDiagnostic(pat.Name, valueType, mismatch, pat)}
					}
					if had && mismatch == nil {
						c.recordBindingConversion(pat, valueType, binding)
					}
				}
			}
		} else {
			binding, had := env.bindingTypeOf(pat.Name)
			assigned, mismatch := reassignBinding(env, pat.Name, valueType)
			if had && assigned && mismatch == nil {
				c.recordBindingConversion(pat, valueType, binding)
			}
			if !assigned && intent != nil && intent.allowFallback {
				env.Define(pat.Name, valueType)
			}
			if mismatch != nil && intent != nil && intent.reportMismatch {
				c.infer.set(pat, valueType)
				return []Diagnostic{bindingMismatchDiagnostic(pat.Name, valueType, mismatch, pat)}
			}
		}
		c.infer.set(pat, valueType)
		return nil
	case *ast.WildcardPattern:
		c.infer.set(pat, valueType)
		return nil
	case *ast.StructPattern:
		return c.bindStructPattern(env, pat, valueType, allowDefine, intent)
	case *ast.ArrayPattern:
		return c.bindArrayPattern(env, pat, valueType, allowDefine, intent)
	case *ast.LiteralPattern:
		literalType := c.literalPatternType(pat.Literal)
		expected := literalType
		if valueType == nil || isUnknownType(valueType) {
			valueType = expected
		}
		finalType := expected
		if (finalType == nil || isUnknownType(finalType)) && valueType != nil {
			finalType = valueType
		}
		c.infer.set(pat, finalType)
		return nil
	case *ast.TypedPattern:
		var diags []Diagnostic
		var expected Type = UnknownType{}
		if pat.TypeAnnotation != nil {
			if typeExpressionContainsUnboundParameter(pat.TypeAnnotation) {
				diags = append(diags, unboundValueTypeDiagnostic(pat.TypeAnnotation))
			}
			expected = c.resolveTypeReference(pat.TypeAnnotation)
			diags = append(diags, c.concreteStructBoundDiagnostics(pat.TypeAnnotation)...)
			diags = append(diags, c.unknownTypeNameDiagnostics(env, pat.TypeAnnotation)...)
		}
		innerType := valueType
		if expected != nil && !isUnknownType(expected) {
			innerType = expected
		}
		var declaredName string
		if id, ok := pat.Pattern.(*ast.Identifier); ok {
			introduces := allowDefine
			if introduces && intent != nil && intent.declarationNames != nil {
				_, introduces = intent.declarationNames[id.Name]
			}
			if !introduces {
				if existing, found := env.Lookup(id.Name); found && !isUnknownType(existing) {
					if declared, ok := env.declaredBindingType(id.Name); ok {
						existing = declared
					}
					if !isUnknownType(expected) && c.assignmentGuardCanFail(expected, existing) {
						diags = append(diags, Diagnostic{Message: "typechecker: annotation is incompatible with declared binding type", Node: pat})
					}
					innerType = existing
				} else if !found {
					declaredName = id.Name
				}
			} else {
				declaredName = id.Name
			}
		}
		if inner, ok := pat.Pattern.(ast.AssignmentTarget); ok {
			diags = append(diags, c.bindPattern(env, inner, innerType, allowDefine, intent)...)
		} else if pat.Pattern != nil {
			if node, ok := pat.Pattern.(ast.Node); ok {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: unsupported nested pattern %T", pat.Pattern),
					Node:    node,
				})
			}
		}
		if declaredName != "" {
			env.declareBindingType(declaredName, expected)
		}
		finalType := valueType
		if expected != nil && !isUnknownType(expected) {
			finalType = expected
		}
		if expected != nil && !isUnknownType(expected) && valueType != nil && !isUnknownType(valueType) {
			if msg, ok := literalMismatchMessage(valueType, expected); ok {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: %s", msg),
					Node:    pat,
				})
			}
		}
		c.infer.set(pat, finalType)
		return diags
	default:
		if node, ok := target.(ast.Node); ok {
			return []Diagnostic{{
				Message: fmt.Sprintf("typechecker: pattern %T not supported yet", pat),
				Node:    node,
			}}
		}
		return []Diagnostic{{
			Message: fmt.Sprintf("typechecker: pattern %T not supported yet", pat),
		}}
	}
}

func isErrorTypeAnnotation(t Type) bool {
	if t == nil {
		return false
	}
	if st, ok := t.(StructType); ok {
		return st.StructName == "Error"
	}
	return false
}

func (c *Checker) resolveTypeReference(expr ast.TypeExpression) Type {
	return c.resolveTypeReferenceWithOptions(expr, false)
}

func (c *Checker) resolveTypeReferenceWithOptions(expr ast.TypeExpression, skipArityCheck bool) Type {
	if expr == nil {
		return UnknownType{}
	}
	switch t := expr.(type) {
	case *ast.SimpleTypeExpression:
		if t.Name == nil {
			return UnknownType{}
		}
		name := t.Name.Name
		if c.typeParamInScope(name) {
			return TypeParameterType{ParameterName: name}
		}
		if name == "Self" || name == "_" {
			return UnknownType{}
		}
		switch name {
		case "IoHandle":
			return PrimitiveType{Kind: PrimitiveIoHandle}
		case "ProcHandle":
			return PrimitiveType{Kind: PrimitiveProcHandle}
		case "bool":
			return PrimitiveType{Kind: PrimitiveBool}
		case "string":
			return PrimitiveType{Kind: PrimitiveString}
		case "String":
			return PrimitiveType{Kind: PrimitiveString}
		case "char":
			return PrimitiveType{Kind: PrimitiveChar}
		case "nil":
			return PrimitiveType{Kind: PrimitiveNil}
		case "i8", "i16", "i32", "i64", "i128", "isize":
			return IntegerType{Suffix: name}
		case "u8", "u16", "u32", "u64", "u128", "usize":
			return IntegerType{Suffix: name}
		case "f32", "f64":
			return FloatType{Suffix: name}
		default:
			if !skipArityCheck {
				if decl, ok := c.lookupTypeName(name); ok {
					if expected, ok := expectedTypeArgumentCount(name, decl); ok && expected > 0 {
						c.addDiagnostic(typeArgumentArityDiagnostic(name, expected, 0, t))
					}
				} else if expected, ok := builtinTypeArgumentArity[name]; ok && expected > 0 {
					c.addDiagnostic(typeArgumentArityDiagnostic(name, expected, 0, t))
				}
			}
			if typ, ok := c.lookupTypeName(name); ok {
				if alias, ok := typ.(AliasType); ok {
					if typeExpressionContainsUnboundParameter(alias.Definition.TargetType) {
						c.addDiagnostic(unboundValueTypeDiagnostic(t))
					}
					inst, subst := instantiateAlias(alias, nil)
					c.verifyAliasConstraints(alias, subst, t)
					return inst
				}
				return typ
			}
			return StructType{StructName: name}
		}
	case *ast.GenericTypeExpression:
		var baseName string
		if simple, ok := t.Base.(*ast.SimpleTypeExpression); ok && simple.Name != nil && !c.typeParamInScope(simple.Name.Name) {
			baseName = simple.Name.Name
			if typ, ok := c.lookupTypeName(baseName); ok {
				if alias, ok := typ.(AliasType); ok {
					args := make([]Type, len(t.Arguments))
					for i, arg := range t.Arguments {
						args[i] = c.resolveTypeReference(arg)
					}
					if expected, ok := expectedTypeArgumentCount(baseName, alias); ok {
						if len(args) != expected {
							c.addDiagnostic(typeArgumentArityDiagnostic(baseName, expected, len(args), t))
						}
					}
					inst, subst := instantiateAlias(alias, args)
					c.verifyAliasConstraints(alias, subst, t)
					return inst
				}
			}
		}
		base := c.resolveTypeReferenceWithOptions(t.Base, true)
		args := make([]Type, len(t.Arguments))
		for i, arg := range t.Arguments {
			args[i] = c.resolveTypeReference(arg)
		}
		if baseName != "" {
			if _, known := c.lookupTypeName(baseName); known {
				if expected, ok := expectedTypeArgumentCount(baseName, base); ok {
					if len(args) != expected {
						c.addDiagnostic(typeArgumentArityDiagnostic(baseName, expected, len(args), t))
					}
				}
			} else if expected, ok := builtinTypeArgumentArity[baseName]; ok {
				if len(args) != expected {
					c.addDiagnostic(typeArgumentArityDiagnostic(baseName, expected, len(args), t))
				}
			}
		}
		if unionBase, ok := base.(UnionType); ok {
			return instantiateUnionTypeArgs(unionBase, args)
		}
		if base == nil {
			return UnknownType{}
		}
		return AppliedType{
			Base:      base,
			Arguments: args,
		}
	case *ast.FunctionTypeExpression, *ast.ResultTypeExpression, *ast.UnionTypeExpression:
		return c.resolveLocalTypeReference(nil, expr)
	case *ast.NullableTypeExpression:
		inner := c.resolveTypeReference(t.InnerType)
		return NullableType{Inner: inner}
	default:
		return UnknownType{}
	}
}

func (c *Checker) bindStructPattern(env *Environment, pat *ast.StructPattern, valueType Type, allowDefine bool, intent *patternIntent) []Diagnostic {
	var annotationDiags []Diagnostic
	for _, field := range pat.Fields {
		if field == nil || field.TypeAnnotation == nil {
			continue
		}
		if _, typed := field.Pattern.(*ast.TypedPattern); !typed { // else the typed pattern reports it
			annotationDiags = append(annotationDiags, c.unknownTypeNameDiagnostics(env, field.TypeAnnotation)...)
		}
	}
	return append(annotationDiags, c.bindStructPatternFields(env, pat, valueType, allowDefine, intent)...)
}

func (c *Checker) bindStructPatternFields(env *Environment, pat *ast.StructPattern, valueType Type, allowDefine bool, intent *patternIntent) []Diagnostic {
	var diags []Diagnostic
	var structInfo StructType
	hasInfo := false
	valueType = c.structPatternView(valueType)

	if isUnknownType(valueType) {
		if allowDefine && intent != nil {
			for _, field := range pat.Fields {
				if field == nil {
					continue
				}
				bind := func(target ast.AssignmentTarget) {
					if target != nil {
						diags = append(diags, c.bindPattern(env, target, UnknownType{}, allowDefine, intent)...)
					}
				}
				bind(field.Binding)
				if inner, ok := field.Pattern.(ast.AssignmentTarget); ok {
					bind(inner)
				}
			}
			c.infer.set(pat, valueType)
			return diags
		}
		if pat.StructType != nil && pat.StructType.Name != "" {
			if st, ok := c.lookupStructType(pat.StructType.Name); ok {
				structInfo = st
				hasInfo = true
				valueType = st
			} else {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: unknown struct '%s'", pat.StructType.Name),
					Node:    pat,
				})
			}
		}
		if !hasInfo {
			for _, field := range pat.Fields {
				if field == nil {
					continue
				}
				bind := func(target ast.AssignmentTarget) {
					if target != nil {
						diags = append(diags, c.bindPattern(env, target, UnknownType{}, allowDefine, intent)...)
					}
				}
				bind(field.Binding)
				if inner, ok := field.Pattern.(ast.AssignmentTarget); ok {
					bind(inner)
				}
			}
			c.infer.set(pat, valueType)
			return diags
		}
	}

	if inst, ok := valueType.(StructInstanceType); ok {
		structInfo = StructType{StructName: inst.StructName, Fields: inst.Fields, Positional: inst.Positional}
		hasInfo = true
	} else if st, ok := valueType.(StructType); ok {
		structInfo = st
		hasInfo = true
	} else if candidate, ok := c.structFromUnionVariant(valueType, pat); ok {
		structInfo = candidate
		hasInfo = true
	} else if st, ok := c.namedStructPatternOnOpenValue(valueType, pat); ok {
		// `case OverflowError { operation }` against an Error narrows to the struct.
		structInfo = st
		hasInfo = true
	} else if nullable, ok := valueType.(NullableType); ok {
		inner := nullable.Inner
		if inst, ok := inner.(StructInstanceType); ok {
			structInfo = StructType{StructName: inst.StructName, Fields: inst.Fields, Positional: inst.Positional}
			hasInfo = true
		} else if st, ok := inner.(StructType); ok {
			structInfo = st
			hasInfo = true
		} else if candidate, ok := c.structFromUnionVariant(inner, pat); ok {
			structInfo = candidate
			hasInfo = true
		} else if isUnionLike(inner) {
			// allow unknown field types for union members
		} else if !isUnknownType(inner) {
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: struct pattern cannot match type %s", typeName(inner)),
				Node:    pat,
			})
		}
		valueType = inner
	} else if isUnionLike(valueType) {
		// Union with no struct match; permit pattern binding with unknown field types.
	} else if !isUnknownType(valueType) {
		diags = append(diags, Diagnostic{
			Message: fmt.Sprintf("typechecker: struct pattern cannot match type %s", typeName(valueType)),
			Node:    pat,
		})
	}

	if !hasInfo && pat.StructType != nil && pat.StructType.Name != "" {
		if st, ok := c.lookupStructType(pat.StructType.Name); ok {
			structInfo = st
			hasInfo = true
		}
	}

	_, direct := patternCoverageStruct(valueType)
	if hasInfo && (direct || pat.StructType != nil && pat.StructType.Name != "") {
		diags = append(diags, structPatternShape(pat, structInfo)...)
	}

	bindField := func(expected Type, field *ast.StructPatternField) {
		if field == nil {
			return
		}
		effective := expected
		if field.TypeAnnotation != nil {
			if resolved := c.resolveTypeReference(field.TypeAnnotation); resolved != nil {
				effective = resolved
			}
		}
		if field.Binding != nil {
			diags = append(diags, c.bindPattern(env, field.Binding, effective, allowDefine, intent)...)
		}
		if inner, ok := field.Pattern.(ast.AssignmentTarget); ok {
			diags = append(diags, c.bindPattern(env, inner, effective, allowDefine, intent)...)
		}
	}

	isPositional := pat.IsPositional
	if !isPositional && hasInfo && len(structInfo.Positional) > 0 {
		isPositional = true
	}

	if isPositional {
		for idx, field := range pat.Fields {
			expected := Type(UnknownType{})
			if hasInfo && idx < len(structInfo.Positional) {
				expected = structInfo.Positional[idx]
			}
			bindField(expected, field)
		}
		c.infer.set(pat, valueType)
		return diags
	}

	for _, field := range pat.Fields {
		if field == nil {
			continue
		}
		name := ""
		if field.FieldName != nil {
			name = field.FieldName.Name
		}
		fieldType := Type(UnknownType{})
		if hasInfo && name != "" {
			if t, ok := structInfo.Fields[name]; ok {
				fieldType = t
			} else {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: struct pattern field '%s' not found", name),
					Node:    field,
				})
			}
		}
		bindField(fieldType, field)
	}

	c.infer.set(pat, valueType)
	return diags
}

func (c *Checker) structFromUnionVariant(valueType Type, pat *ast.StructPattern) (StructType, bool) {
	matchStruct := func(candidate Type) (StructType, bool) {
		candidate = c.structPatternView(candidate)
		switch v := candidate.(type) {
		case StructType:
			if pat.StructType == nil || pat.StructType.Name == "" || v.StructName == pat.StructType.Name {
				return v, true
			}
		case StructInstanceType:
			if pat.StructType == nil || pat.StructType.Name == "" || v.StructName == pat.StructType.Name {
				return StructType{StructName: v.StructName, Fields: v.Fields, Positional: v.Positional}, true
			}
		case AliasType:
			if st, ok := v.Target.(StructType); ok {
				if pat.StructType == nil || pat.StructType.Name == "" || st.StructName == pat.StructType.Name {
					return st, true
				}
			}
		}
		return StructType{}, false
	}

	switch v := valueType.(type) {
	case UnionType:
		for _, variant := range v.Variants {
			if st, ok := matchStruct(variant); ok {
				return st, true
			}
		}
	case UnionLiteralType:
		for _, variant := range v.Members {
			if st, ok := matchStruct(variant); ok {
				return st, true
			}
		}
	case AliasType:
		if st, ok := matchStruct(v.Target); ok {
			return st, true
		}
		if ut, ok := v.Target.(UnionType); ok {
			return c.structFromUnionVariant(ut, pat)
		}
		if ul, ok := v.Target.(UnionLiteralType); ok {
			return c.structFromUnionVariant(ul, pat)
		}
	}
	return StructType{}, false
}

func isUnionLike(t Type) bool {
	switch v := t.(type) {
	case UnionType, UnionLiteralType:
		return true
	case AliasType:
		return isUnionLike(v.Target)
	default:
		return false
	}
}

func (c *Checker) bindArrayPattern(env *Environment, pat *ast.ArrayPattern, valueType Type, allowDefine bool, intent *patternIntent) []Diagnostic {
	var diags []Diagnostic
	elemType := Type(UnknownType{})
	if elem, ok := arrayElementType(valueType); ok {
		if elem != nil {
			elemType = elem
		}
	}
	for _, elem := range pat.Elements {
		if elem == nil {
			continue
		}
		switch node := elem.(type) {
		case ast.Pattern:
			if target, ok := node.(ast.AssignmentTarget); ok {
				diags = append(diags, c.bindPattern(env, target, elemType, allowDefine, intent)...)
			}
		default:
			if target, ok := elem.(ast.AssignmentTarget); ok {
				diags = append(diags, c.bindPattern(env, target, elemType, allowDefine, intent)...)
			}
		}
	}
	if pat.RestPattern != nil {
		if target, ok := pat.RestPattern.(ast.AssignmentTarget); ok {
			diags = append(diags, c.bindPattern(env, target, ArrayType{Element: elemType}, allowDefine, intent)...)
		}
	}
	c.infer.set(pat, valueType)
	return diags
}

func (c *Checker) literalPatternType(lit ast.Literal) Type {
	switch v := lit.(type) {
	case *ast.IntegerLiteral:
		suffix := "i32"
		if v.IntegerType != nil {
			suffix = string(*v.IntegerType)
		}
		return IntegerType{Suffix: suffix}
	case *ast.FloatLiteral:
		suffix := "f64"
		if v.FloatType != nil {
			suffix = string(*v.FloatType)
		}
		return FloatType{Suffix: suffix}
	case *ast.StringLiteral:
		return PrimitiveType{Kind: PrimitiveString}
	case *ast.BooleanLiteral:
		return PrimitiveType{Kind: PrimitiveBool}
	case *ast.NilLiteral:
		return PrimitiveType{Kind: PrimitiveNil}
	case *ast.CharLiteral:
		return PrimitiveType{Kind: PrimitiveChar}
	default:
		return UnknownType{}
	}
}

// reassignBinding records a reassignment. A value that fits the binding's
// type leaves that type alone: `failure: ?Failure := nil; failure = err`
// keeps ?Failure, also when the assignment is inside a lambda that may never
// run.
//
// A binding's type is fixed where it is declared (spec 5.1.3): a value that
// does not fit is reported as a mismatch (the returned type) and the type is
// kept. Types still being completed from later uses (5.1.2) are updated.
func reassignBinding(env *Environment, name string, valueType Type) (bool, Type) {
	if existing, ok := env.Lookup(name); ok && existing != nil && !isUnknownType(existing) && !containsUnknownType(existing) {
		if isVoidType(existing) && valueType != nil && !isUnknownType(valueType) && !isVoidType(valueType) {
			return true, existing // a void binding holds only void
		}
		if valueType == nil || isUnknownType(valueType) || typeAssignable(valueType, existing) || genericFunctionType(valueType) || genericFunctionType(existing) {
			return true, nil
		}
		return true, existing
	}
	return env.Assign(name, valueType), nil
}

// namedStructPatternOnOpenValue resolves `Name { ... }` against an interface,
// type parameter or other open value, which may hold that struct.
func (c *Checker) namedStructPatternOnOpenValue(valueType Type, pat *ast.StructPattern) (StructType, bool) {
	if pat == nil || pat.StructType == nil || pat.StructType.Name == "" || isUnknownType(valueType) || !openPatternComponent(valueType) {
		return StructType{}, false
	}
	return c.lookupStructType(pat.StructType.Name)
}
