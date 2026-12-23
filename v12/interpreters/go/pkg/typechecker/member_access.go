package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

const nullableTypeLabel = "<nullable>"

func (c *Checker) checkMemberAccess(env *Environment, expr *ast.MemberAccessExpression) ([]Diagnostic, Type) {
	return c.checkMemberAccessWithOptions(env, expr, false)
}

func (c *Checker) checkMemberAccessWithOptions(env *Environment, expr *ast.MemberAccessExpression, preferMethods bool) ([]Diagnostic, Type) {
	var diags []Diagnostic
	if expr == nil {
		return nil, UnknownType{}
	}
	if ast.HasVisiblePlaceholder(expr.Object) {
		c.infer.set(expr, UnknownType{})
		return nil, UnknownType{}
	}
	objectDiags, objectType := c.checkTypeNamePosition(env, expr.Object)
	diags = append(diags, objectDiags...)
	wrapType := objectType
	previousMemberAccess, previousEnv := c.activeMemberAccess, c.memberAccessEnv
	c.activeMemberAccess, c.memberAccessEnv = expr, env
	defer func() { c.activeMemberAccess, c.memberAccessEnv = previousMemberAccess, previousEnv }()

	var (
		memberName       string
		positionalIndex  int
		positionalAccess bool
	)
	switch mem := expr.Member.(type) {
	case *ast.Identifier:
		memberName = mem.Name
	case *ast.IntegerLiteral:
		if mem.Value == nil || !mem.Value.IsInt64() {
			diags = append(diags, Diagnostic{
				Message: "typechecker: positional member access requires integer literal",
				Node:    expr.Member,
			})
			c.infer.set(expr, UnknownType{})
			return diags, UnknownType{}
		}
		idx := mem.Value.Int64()
		if idx < 0 {
			diags = append(diags, Diagnostic{
				Message: "typechecker: positional member access requires non-negative index",
				Node:    expr.Member,
			})
			c.infer.set(expr, UnknownType{})
			return diags, UnknownType{}
		}
		positionalIndex = int(idx)
		positionalAccess = true
	default:
		diags = append(diags, Diagnostic{
			Message: "typechecker: member access requires identifier or positional index",
			Node:    expr.Member,
		})
		c.infer.set(expr, UnknownType{})
		return diags, UnknownType{}
	}

	if expr.Safe {
		switch ty := objectType.(type) {
		case NullableType:
			objectType = ty.Inner
		case UnionLiteralType:
			if stripped := stripNilFromUnion(ty); stripped != nil {
				objectType = stripped
			}
		}
	}

	if alias, ok := objectType.(AliasType); ok {
		if target, _ := instantiateAlias(alias, nil); target != nil {
			objectType = target
		}
	}

	switch ty := objectType.(type) {
	case StructType:
		if positionalAccess {
			if positionalIndex < len(ty.Positional) {
				result := ty.Positional[positionalIndex]
				final := c.finalizeMemberAccessType(expr, wrapType, result)
				return diags, final
			}
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: struct '%s' has no positional member %d", ty.StructName, positionalIndex),
				Node:    expr,
			})
			break
		}
		var (
			fieldType Type
			hasField  bool
		)
		if ty.Fields != nil {
			if candidate, ok := ty.Fields[memberName]; ok {
				fieldType = candidate
				hasField = true
				if !preferMethods || isCallableType(candidate) {
					final := c.finalizeMemberAccessType(expr, wrapType, candidate)
					return diags, final
				}
			}
		}
		var (
			candidates  []FunctionType
			methodFound bool
		)
		if c.isTypeNamespaceReceiver(env, expr) {
			if fnType, ok := c.lookupTypeQualifiedSelfMethod(objectType, memberName); ok {
				final := c.finalizeMemberAccessType(expr, wrapType, fnType)
				return diags, final
			}
		}
		if fnType, ok, detail := c.lookupMethod(objectType, memberName, true, c.isTypeNamespaceReceiver(env, expr)); ok {
			candidates = append(candidates, fnType)
			methodFound = true
		} else if detail != "" {
			diags = append(diags, Diagnostic{
				Message: "typechecker: " + detail,
				Node:    expr,
			})
			c.infer.set(expr, UnknownType{})
			return diags, UnknownType{}
		}
		if isErrorStructType(ty) {
			if memberType, ok := c.errorMemberType(memberName); ok {
				final := c.finalizeMemberAccessType(expr, wrapType, memberType)
				return diags, final
			}
		}
		if ufcsType, ok := c.lookupUfcsFreeFunction(env, objectType, memberName); ok && (!methodFound || c.namedFunctionWinsTie(env, expr, memberName, candidates, ufcsType)) {
			if methodFound {
				candidates = candidates[:0]
				delete(c.methodSelections, expr)
			}
			var done bool
			var final Type
			candidates, final, done = c.appendUfcsCandidate(candidates, ufcsType, expr, wrapType)
			if done {
				return diags, final
			}
		}
		if len(candidates) > 1 {
			diags = append(diags, Diagnostic{
				Message: ambiguousOverloadMessage(functionTypeLabels(memberName, candidates)),
				Node:    expr,
			})
			c.infer.set(expr, UnknownType{})
			return diags, UnknownType{}
		}
		if len(candidates) == 1 {
			final := c.finalizeMemberAccessType(expr, wrapType, candidates[0])
			return diags, final
		}
		if hasField {
			final := c.finalizeMemberAccessType(expr, wrapType, fieldType)
			return diags, final
		}
		diags = append(diags, Diagnostic{
			Message: c.missingMemberMessage(objectType, ty.StructName, memberName),
			Node:    expr,
		})
	case StructInstanceType:
		if positionalAccess {
			if positionalIndex < len(ty.Positional) {
				result := ty.Positional[positionalIndex]
				final := c.finalizeMemberAccessType(expr, wrapType, result)
				return diags, final
			}
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: struct '%s' has no positional member %d", ty.StructName, positionalIndex),
				Node:    expr,
			})
			break
		}
		var (
			fieldType Type
			hasField  bool
		)
		if candidate, ok := ty.Fields[memberName]; ok {
			fieldType = candidate
			hasField = true
			if !preferMethods || isCallableType(candidate) {
				final := c.finalizeMemberAccessType(expr, wrapType, candidate)
				return diags, final
			}
		}
		var (
			candidates  []FunctionType
			methodFound bool
		)
		allowMethodSets := true
		// `i64.seven()` reaches a static method of `methods i64` (spec 9).
		if fnType, ok, detail := c.lookupMethod(objectType, memberName, allowMethodSets, c.isTypeNamespaceReceiver(env, expr)); ok {
			candidates = append(candidates, fnType)
			methodFound = true
		} else if detail != "" {
			diags = append(diags, Diagnostic{
				Message: "typechecker: " + detail,
				Node:    expr,
			})
			c.infer.set(expr, UnknownType{})
			return diags, UnknownType{}
		}
		if isErrorStructInstanceType(ty) {
			if memberType, ok := c.errorMemberType(memberName); ok {
				final := c.finalizeMemberAccessType(expr, wrapType, memberType)
				return diags, final
			}
		}
		if ufcsType, ok := c.lookupUfcsFreeFunction(env, objectType, memberName); ok && (!methodFound || c.namedFunctionWinsTie(env, expr, memberName, candidates, ufcsType)) {
			if methodFound {
				candidates = candidates[:0]
				delete(c.methodSelections, expr)
			}
			var done bool
			var final Type
			candidates, final, done = c.appendUfcsCandidate(candidates, ufcsType, expr, wrapType)
			if done {
				return diags, final
			}
		}
		if len(candidates) > 1 {
			diags = append(diags, Diagnostic{
				Message: ambiguousOverloadMessage(functionTypeLabels(memberName, candidates)),
				Node:    expr,
			})
			c.infer.set(expr, UnknownType{})
			return diags, UnknownType{}
		}
		if len(candidates) == 1 {
			final := c.finalizeMemberAccessType(expr, wrapType, candidates[0])
			return diags, final
		}
		if hasField {
			final := c.finalizeMemberAccessType(expr, wrapType, fieldType)
			return diags, final
		}
		diags = append(diags, Diagnostic{
			Message: c.missingMemberMessage(objectType, ty.StructName, memberName),
			Node:    expr,
		})
	case ArrayType:
		if positionalAccess {
			c.infer.set(expr, UnknownType{})
			return diags, UnknownType{}
		}
		var (
			candidates  []FunctionType
			methodFound bool
		)
		allowMethodSets := true
		// `i64.seven()` reaches a static method of `methods i64` (spec 9).
		if fnType, ok, detail := c.lookupMethod(objectType, memberName, allowMethodSets, c.isTypeNamespaceReceiver(env, expr)); ok {
			candidates = append(candidates, fnType)
			methodFound = true
		} else if detail != "" {
			diags = append(diags, Diagnostic{
				Message: "typechecker: " + detail,
				Node:    expr,
			})
			c.infer.set(expr, UnknownType{})
			return diags, UnknownType{}
		}
		if ufcsType, ok := c.lookupUfcsFreeFunction(env, objectType, memberName); ok && (!methodFound || c.namedFunctionWinsTie(env, expr, memberName, candidates, ufcsType)) {
			if methodFound {
				candidates = candidates[:0]
				delete(c.methodSelections, expr)
			}
			var done bool
			var final Type
			candidates, final, done = c.appendUfcsCandidate(candidates, ufcsType, expr, wrapType)
			if done {
				return diags, final
			}
		}
		if len(candidates) > 1 {
			diags = append(diags, Diagnostic{
				Message: ambiguousOverloadMessage(functionTypeLabels(memberName, candidates)),
				Node:    expr,
			})
			c.infer.set(expr, UnknownType{})
			return diags, UnknownType{}
		}
		if len(candidates) == 1 {
			final := c.finalizeMemberAccessType(expr, wrapType, candidates[0])
			return diags, final
		}
		diags = append(diags, Diagnostic{
			Message: arrayMissingMemberMessage(memberName),
			Node:    expr,
		})
	case IntegerType, FloatType:
		if positionalAccess {
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: positional member access not supported on type %s", typeName(objectType)),
				Node:    expr,
			})
			break
		}
		if fnType, ok := c.primitiveQualifiedSelfMethod(env, expr, objectType, memberName); ok {
			return diags, c.finalizeMemberAccessType(expr, wrapType, fnType)
		}
		var (
			candidates  []FunctionType
			methodFound bool
		)
		allowMethodSets := true
		// `i64.seven()` reaches a static method of `methods i64` (spec 9).
		if fnType, ok, detail := c.lookupMethod(objectType, memberName, allowMethodSets, c.isTypeNamespaceReceiver(env, expr)); ok {
			candidates = append(candidates, fnType)
			methodFound = true
		} else if detail != "" {
			diags = append(diags, Diagnostic{
				Message: "typechecker: " + detail,
				Node:    expr,
			})
			c.infer.set(expr, UnknownType{})
			return diags, UnknownType{}
		}
		if ufcsType, ok := c.lookupUfcsFreeFunction(env, objectType, memberName); ok && (!methodFound || c.namedFunctionWinsTie(env, expr, memberName, candidates, ufcsType)) {
			if methodFound {
				candidates = candidates[:0]
				delete(c.methodSelections, expr)
			}
			var done bool
			var final Type
			candidates, final, done = c.appendUfcsCandidate(candidates, ufcsType, expr, wrapType)
			if done {
				return diags, final
			}
		}
		if len(candidates) > 1 {
			diags = append(diags, Diagnostic{
				Message: ambiguousOverloadMessage(functionTypeLabels(memberName, candidates)),
				Node:    expr,
			})
			c.infer.set(expr, UnknownType{})
			return diags, UnknownType{}
		}
		if len(candidates) == 1 {
			final := c.finalizeMemberAccessType(expr, wrapType, candidates[0])
			return diags, final
		}
		diags = append(diags, Diagnostic{
			Message: fmt.Sprintf("typechecker: cannot access member '%s' on type %s", memberName, typeName(objectType)),
			Node:    expr,
		})
	case PrimitiveType:
		if positionalAccess {
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: positional member access not supported on type %s", typeName(objectType)),
				Node:    expr,
			})
			break
		}
		if fnType, ok := c.primitiveQualifiedSelfMethod(env, expr, objectType, memberName); ok {
			return diags, c.finalizeMemberAccessType(expr, wrapType, fnType)
		}
		if ty.Kind == PrimitiveString {
			var (
				candidates  []FunctionType
				methodFound bool
			)
			if fnType, ok, detail := c.lookupMethod(objectType, memberName, true, c.isTypeNamespaceReceiver(env, expr)); ok {
				candidates = append(candidates, fnType)
				methodFound = true
			} else if detail != "" {
				diags = append(diags, Diagnostic{
					Message: "typechecker: " + detail,
					Node:    expr,
				})
				c.infer.set(expr, UnknownType{})
				return diags, UnknownType{}
			}
			if ufcsType, ok := c.lookupUfcsFreeFunction(env, objectType, memberName); ok && (!methodFound || c.namedFunctionWinsTie(env, expr, memberName, candidates, ufcsType)) {
				if methodFound {
					candidates = candidates[:0]
					delete(c.methodSelections, expr)
				}
				var done bool
				var final Type
				candidates, final, done = c.appendUfcsCandidate(candidates, ufcsType, expr, wrapType)
				if done {
					return diags, final
				}
			}
			if len(candidates) > 1 {
				diags = append(diags, Diagnostic{
					Message: ambiguousOverloadMessage(functionTypeLabels(memberName, candidates)),
					Node:    expr,
				})
				c.infer.set(expr, UnknownType{})
				return diags, UnknownType{}
			}
			if len(candidates) == 1 {
				final := c.finalizeMemberAccessType(expr, wrapType, candidates[0])
				return diags, final
			}
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: string has no member '%s' (import able.text.string for stdlib helpers)", memberName),
				Node:    expr,
			})
			break
		}
		// Methods from implementations on bool and char (`bool.default()`).
		if fnType, ok, _ := c.lookupMethod(objectType, memberName, true, c.isTypeNamespaceReceiver(env, expr)); ok {
			final := c.finalizeMemberAccessType(expr, wrapType, fnType)
			return diags, final
		}
		if ufcsType, ok := c.lookupUfcsFreeFunction(env, objectType, memberName); ok {
			final := c.finalizeMemberAccessType(expr, wrapType, ufcsType)
			return diags, final
		}
		diags = append(diags, Diagnostic{
			Message: fmt.Sprintf("typechecker: cannot access member '%s' on type %s", memberName, typeName(objectType)),
			Node:    expr,
		})
	case InterfaceType:
		if positionalAccess {
			diags = append(diags, Diagnostic{
				Message: "typechecker: positional member access not supported on interfaces",
				Node:    expr,
			})
			break
		}
		if ty.InterfaceName == "Error" {
			if memberType, ok := c.errorMemberType(memberName); ok {
				final := c.finalizeMemberAccessType(expr, wrapType, memberType)
				return diags, final
			}
		}
		if ty.Methods != nil {
			if methodType, safetyDiags, ok := c.interfaceMemberFunctionForAccess(env, expr, ty, nil, ty, memberName); ok {
				diags = append(diags, safetyDiags...)
				if len(safetyDiags) > 0 {
					c.infer.set(expr, UnknownType{})
					return diags, UnknownType{}
				}
				final := c.finalizeMemberAccessType(expr, wrapType, methodType)
				return diags, final
			}
		}
		if res := c.interfaceFromName(ty.InterfaceName); res.err == "" {
			if methodType, safetyDiags, ok := c.interfaceMemberFunctionForAccess(env, expr, res.iface, res.args, ty, memberName); ok {
				diags = append(diags, safetyDiags...)
				if len(safetyDiags) > 0 {
					c.infer.set(expr, UnknownType{})
					return diags, UnknownType{}
				}
				final := c.finalizeMemberAccessType(expr, wrapType, methodType)
				return diags, final
			}
		}
		if declared, ok := c.declaredInterfaceWithMember(ty.InterfaceName, memberName); ok {
			if methodType, safetyDiags, ok := c.interfaceMemberFunctionForAccess(env, expr, declared, nil, ty, memberName); ok {
				diags = append(diags, safetyDiags...)
				if len(safetyDiags) > 0 {
					c.infer.set(expr, UnknownType{})
					return diags, UnknownType{}
				}
				final := c.finalizeMemberAccessType(expr, wrapType, methodType)
				return diags, final
			}
		}
		allowMethodSets := true
		// `i64.seven()` reaches a static method of `methods i64` (spec 9).
		if fnType, ok, detail := c.lookupMethod(objectType, memberName, allowMethodSets, c.isTypeNamespaceReceiver(env, expr)); ok {
			final := c.finalizeMemberAccessType(expr, wrapType, fnType)
			return diags, final
		} else if detail != "" {
			diags = append(diags, Diagnostic{
				Message: "typechecker: " + detail,
				Node:    expr,
			})
			c.infer.set(expr, UnknownType{})
			return diags, UnknownType{}
		}
		if ufcsType, ok := c.lookupUfcsFreeFunction(env, objectType, memberName); ok {
			return diags, c.finalizeMemberAccessType(expr, wrapType, ufcsType)
		}
		diags = append(diags, Diagnostic{
			Message: fmt.Sprintf("typechecker: interface '%s' has no method '%s'", ty.InterfaceName, memberName),
			Node:    expr,
		})
	case AppliedType:
		if parameter, ok := ty.Base.(TypeParameterType); ok && !positionalAccess {
			methodType, ok := c.lookupConstructorParameterMethod(parameter, ty, memberName, c.isTypeNamespaceReceiver(env, expr))
			if !ok {
				if ufcsType, free := c.lookupUfcsFreeFunction(env, objectType, memberName); free {
					return diags, c.finalizeMemberAccessType(expr, wrapType, ufcsType)
				}
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: cannot access member '%s' on type %s", memberName, typeName(objectType)),
					Node:    expr,
				})
				break
			}
			return diags, c.finalizeMemberAccessType(expr, wrapType, methodType)
		}
		if _, isStruct := ty.Base.(StructType); positionalAccess && !isStruct {
			diags = append(diags, Diagnostic{
				Message: "typechecker: positional member access not supported on this type",
				Node:    expr,
			})
			break
		}
		if iface, ok := ty.Base.(InterfaceType); ok {
			if iface.InterfaceName == "Error" {
				if memberType, ok := c.errorMemberType(memberName); ok {
					final := c.finalizeMemberAccessType(expr, wrapType, memberType)
					return diags, final
				}
			}
			if methodType, safetyDiags, ok := c.interfaceMemberFunctionForAccess(env, expr, iface, ty.Arguments, ty, memberName); ok {
				diags = append(diags, safetyDiags...)
				if len(safetyDiags) > 0 {
					c.infer.set(expr, UnknownType{})
					return diags, UnknownType{}
				}
				final := c.finalizeMemberAccessType(expr, wrapType, methodType)
				return diags, final
			}
			if res := c.interfaceFromName(iface.InterfaceName); res.err == "" {
				args := ty.Arguments
				if len(args) == 0 {
					args = res.args
				}
				if methodType, safetyDiags, ok := c.interfaceMemberFunctionForAccess(env, expr, res.iface, args, ty, memberName); ok {
					diags = append(diags, safetyDiags...)
					if len(safetyDiags) > 0 {
						c.infer.set(expr, UnknownType{})
						return diags, UnknownType{}
					}
					final := c.finalizeMemberAccessType(expr, wrapType, methodType)
					return diags, final
				}
			}
			if declared, ok := c.declaredInterfaceWithMember(iface.InterfaceName, memberName); ok {
				if methodType, safetyDiags, ok := c.interfaceMemberFunctionForAccess(env, expr, declared, ty.Arguments, ty, memberName); ok {
					diags = append(diags, safetyDiags...)
					if len(safetyDiags) > 0 {
						c.infer.set(expr, UnknownType{})
						return diags, UnknownType{}
					}
					final := c.finalizeMemberAccessType(expr, wrapType, methodType)
					return diags, final
				}
			}
			allowMethodSets := true
			if fnType, ok, detail := c.lookupMethod(objectType, memberName, allowMethodSets, false); ok {
				final := c.finalizeMemberAccessType(expr, wrapType, fnType)
				return diags, final
			} else if detail != "" {
				diags = append(diags, Diagnostic{
					Message: "typechecker: " + detail,
					Node:    expr,
				})
				c.infer.set(expr, UnknownType{})
				return diags, UnknownType{}
			}
			if ufcsType, ok := c.lookupUfcsFreeFunction(env, objectType, memberName); ok {
				return diags, c.finalizeMemberAccessType(expr, wrapType, ufcsType)
			}
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: interface '%s' has no method '%s'", iface.InterfaceName, memberName),
				Node:    expr,
			})
			break
		}
		var (
			fieldType  Type
			hasField   bool
			nativeType Type
		)
		if baseStruct, ok := ty.Base.(StructType); ok {
			subst := make(map[string]Type, len(baseStruct.TypeParams))
			for i, param := range baseStruct.TypeParams {
				if param.Name == "" {
					continue
				}
				if i < len(ty.Arguments) && ty.Arguments[i] != nil {
					subst[param.Name] = ty.Arguments[i]
				}
			}
			if positionalAccess {
				if positionalIndex < len(baseStruct.Positional) {
					fieldType := baseStruct.Positional[positionalIndex]
					if len(subst) > 0 {
						fieldType = substituteType(fieldType, subst)
					}
					final := c.finalizeMemberAccessType(expr, wrapType, fieldType)
					return diags, final
				}
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: struct '%s' has no positional member %d", baseStruct.StructName, positionalIndex),
					Node:    expr,
				})
				break
			}
			if baseStruct.Fields != nil {
				if candidate, ok := baseStruct.Fields[memberName]; ok {
					if len(subst) > 0 {
						candidate = substituteType(candidate, subst)
					}
					fieldType = candidate
					hasField = true
					if !preferMethods || isCallableType(candidate) {
						final := c.finalizeMemberAccessType(expr, wrapType, candidate)
						return diags, final
					}
				}
			}
			if member, ok := baseStruct.nativeMembers[memberName]; ok {
				nativeType = substituteType(member, subst)
			}
		}
		var (
			candidates  []FunctionType
			methodFound bool
		)
		allowMethodSets := true
		// `i64.seven()` reaches a static method of `methods i64` (spec 9).
		if fnType, ok, detail := c.lookupMethod(objectType, memberName, allowMethodSets, c.isTypeNamespaceReceiver(env, expr)); ok {
			candidates = append(candidates, fnType)
			methodFound = true
		} else if detail != "" {
			diags = append(diags, Diagnostic{
				Message: "typechecker: " + detail,
				Node:    expr,
			})
			c.infer.set(expr, UnknownType{})
			return diags, UnknownType{}
		}
		if ufcsType, ok := c.lookupUfcsFreeFunction(env, objectType, memberName); ok && (!methodFound || c.namedFunctionWinsTie(env, expr, memberName, candidates, ufcsType)) {
			if methodFound {
				candidates = candidates[:0]
				delete(c.methodSelections, expr)
			}
			var done bool
			var final Type
			candidates, final, done = c.appendUfcsCandidate(candidates, ufcsType, expr, wrapType)
			if done {
				return diags, final
			}
		}
		if len(candidates) > 1 {
			diags = append(diags, Diagnostic{
				Message: ambiguousOverloadMessage(functionTypeLabels(memberName, candidates)),
				Node:    expr,
			})
			c.infer.set(expr, UnknownType{})
			return diags, UnknownType{}
		}
		if len(candidates) == 1 {
			final := c.finalizeMemberAccessType(expr, wrapType, candidates[0])
			return diags, final
		}
		if hasField {
			final := c.finalizeMemberAccessType(expr, wrapType, fieldType)
			return diags, final
		}
		if nativeType != nil {
			return diags, c.finalizeMemberAccessType(expr, wrapType, nativeType)
		}
		if _, isResult := resultAppliedType(ty); isResult {
			// `!T` is `Error | T`: its members are reached after handling the
			// error (spec 11.2.2), not through the union.
			diags = append(diags, Diagnostic{Message: fmt.Sprintf("typechecker: cannot access member '%s' on %s; handle the error first (`!`, `!!` or match)", memberName, typeName(ty)), Node: expr})
		} else if isBareArrayApplication(ty) && c.arrayMembersKnown() {
			// An `Array T` annotation names the builtin array: like an array
			// literal, it has only the kernel's methods and those its impls supply.
			diags = append(diags, Diagnostic{Message: arrayMissingMemberMessage(memberName), Node: expr})
		} else if base, ok := ty.Base.(StructType); ok &&
			(base.Fields != nil || base.Positional != nil || len(base.TypeParams) > 0) {
			diags = append(diags, Diagnostic{Message: fmt.Sprintf("typechecker: type '%s' has no member '%s'", typeName(ty), memberName), Node: expr})
		}
	case IteratorType:
		if positionalAccess {
			diags = append(diags, Diagnostic{
				Message: "typechecker: positional member access not supported on iterators",
				Node:    expr,
			})
			break
		}
		switch memberName {
		case "next":
			elem := ty.Element
			if elem == nil {
				elem = UnknownType{}
			}
			result := UnionLiteralType{
				Members: []Type{
					elem,
					StructType{StructName: "IteratorEnd"},
				},
			}
			fn := FunctionType{
				Params: nil,
				Return: result,
			}
			final := c.finalizeMemberAccessType(expr, wrapType, fn)
			return diags, final
		case "close":
			fn := FunctionType{
				Params: nil,
				Return: PrimitiveType{Kind: PrimitiveNil},
			}
			final := c.finalizeMemberAccessType(expr, wrapType, fn)
			return diags, final
		}
		if res := c.interfaceFromName("Iterator"); res.err == "" {
			elem := ty.Element
			if elem == nil {
				elem = UnknownType{}
			}
			if methodType, ok := c.interfaceMemberFunction(res.iface, []Type{elem}, ty, memberName); ok {
				final := c.finalizeMemberAccessType(expr, wrapType, methodType)
				return diags, final
			}
		}
		allowMethodSets := true
		if fnType, ok, detail := c.lookupMethod(objectType, memberName, allowMethodSets, true); ok {
			final := c.finalizeMemberAccessType(expr, wrapType, fnType)
			return diags, final
		} else if detail != "" {
			diags = append(diags, Diagnostic{
				Message: "typechecker: " + detail,
				Node:    expr,
			})
			c.infer.set(expr, UnknownType{})
			return diags, UnknownType{}
		}
		if ufcsType, ok := c.lookupUfcsFreeFunction(env, objectType, memberName); ok {
			final := c.finalizeMemberAccessType(expr, wrapType, ufcsType)
			return diags, final
		}
		diags = append(diags, Diagnostic{
			Message: fmt.Sprintf("typechecker: iterator has no member '%s'", memberName),
			Node:    expr,
		})
	case RangeType:
		if fieldType, ok := kernelRangeField(ty, memberName); ok {
			c.infer.set(expr, fieldType)
			return diags, fieldType
		}
	case FutureType:
		if positionalAccess {
			diags = append(diags, Diagnostic{
				Message: "typechecker: positional member access not supported on futures",
				Node:    expr,
			})
			break
		}
		if memberName != "status" && memberName != "value" && memberName != "cancel" {
			allowMethodSets := true
			if fnType, ok, detail := c.lookupMethod(objectType, memberName, allowMethodSets, false); ok {
				return diags, c.finalizeMemberAccessType(expr, wrapType, fnType)
			} else if detail != "" {
				diags = append(diags, Diagnostic{Message: "typechecker: " + detail, Node: expr})
				c.infer.set(expr, UnknownType{})
				return diags, UnknownType{}
			}
			if ufcsType, ok := c.lookupUfcsFreeFunction(env, objectType, memberName); ok {
				return diags, c.finalizeMemberAccessType(expr, wrapType, ufcsType)
			}
		}
		fnType, futureDiags := c.futureMemberFunction(memberName, ty, expr)
		diags = append(diags, futureDiags...)
		final := c.finalizeMemberAccessType(expr, wrapType, fnType)
		return diags, final
	case PackageType:
		if positionalAccess {
			diags = append(diags, Diagnostic{
				Message: "typechecker: positional member access not supported on packages",
				Node:    expr,
			})
			break
		}
		if ty.Symbols != nil {
			if symbolType, ok := ty.Symbols[memberName]; ok && symbolType != nil {
				final := c.finalizeMemberAccessType(expr, wrapType, symbolType)
				return diags, final
			}
		}
		if ty.PrivateSymbols != nil {
			if _, ok := ty.PrivateSymbols[memberName]; ok {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: package '%s' has no symbol '%s'", ty.Package, memberName),
					Node:    expr,
				})
				break
			}
		}
		diags = append(diags, Diagnostic{
			Message: fmt.Sprintf("typechecker: package '%s' has no symbol '%s'", ty.Package, memberName),
			Node:    expr,
		})
	case ImplementationNamespaceType:
		if positionalAccess {
			diags = append(diags, Diagnostic{
				Message: "typechecker: positional member access not supported on implementations",
				Node:    expr,
			})
			break
		}
		if fnType, detail, ok := c.lookupImplementationNamespaceMethod(ty, memberName); ok {
			final := c.finalizeMemberAccessType(expr, wrapType, fnType)
			return diags, final
		} else if detail != "" {
			diags = append(diags, Diagnostic{
				Message: "typechecker: " + detail,
				Node:    expr,
			})
			c.infer.set(expr, UnknownType{})
			return diags, UnknownType{}
		}
		diags = append(diags, Diagnostic{
			Message: fmt.Sprintf("typechecker: implementation has no member '%s'", memberName),
			Node:    expr,
		})
	case UnknownType:
		c.infer.set(expr, UnknownType{})
		return diags, UnknownType{}
	case TypeParameterType:
		if positionalAccess {
			diags = append(diags, Diagnostic{
				Message: "typechecker: positional member access not supported on type parameters",
				Node:    expr,
			})
			break
		}
		if fnType, ok := c.lookupTypeParamMethod(ty.ParameterName, memberName); ok {
			final := c.finalizeMemberAccessType(expr, wrapType, fnType)
			return diags, final
		}
		if fnType, ok := c.constructorStaticMethod(ty, memberName); ok {
			return diags, c.finalizeMemberAccessType(expr, wrapType, fnType)
		}
		// A blanket implementation whose own bounds T's bounds prove
		// (`impl<T: A> Show for T`) supplies its methods too.
		fnType, ok, detail := c.lookupParameterBlanketMethod(ty, memberName)
		if ok {
			final := c.finalizeMemberAccessType(expr, wrapType, fnType)
			return diags, final
		}
		if isAmbiguousImplementationDetail(detail) {
			diags = append(diags, Diagnostic{Message: "typechecker: " + detail, Node: expr})
			break
		}
		if ufcsType, ok := c.typeParameterUfcsFunction(env, ty, memberName); ok {
			return diags, c.finalizeMemberAccessType(expr, wrapType, ufcsType)
		}
		diags = append(diags, Diagnostic{
			Message: fmt.Sprintf("typechecker: cannot access member '%s' on type parameter %s", memberName, ty.ParameterName),
			Node:    expr,
		})
	default:
		if positionalAccess {
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: cannot access positional member %d on type %s", positionalIndex, typeName(objectType)),
				Node:    expr,
			})
			break
		}
		var candidates []FunctionType
		methodFound := false
		allowMethodSets := true
		// `i64.seven()` reaches a static method of `methods i64` (spec 9).
		if fnType, ok, detail := c.lookupMethod(objectType, memberName, allowMethodSets, c.isTypeNamespaceReceiver(env, expr)); ok {
			candidates = append(candidates, fnType)
			methodFound = true
		} else if detail != "" {
			diags = append(diags, Diagnostic{
				Message: "typechecker: " + detail,
				Node:    expr,
			})
			c.infer.set(expr, UnknownType{})
			return diags, UnknownType{}
		}
		if ufcsType, ok := c.lookupUfcsFreeFunction(env, objectType, memberName); ok && (!methodFound || c.namedFunctionWinsTie(env, expr, memberName, candidates, ufcsType)) {
			if methodFound {
				candidates = candidates[:0]
				delete(c.methodSelections, expr)
			}
			var done bool
			var final Type
			candidates, final, done = c.appendUfcsCandidate(candidates, ufcsType, expr, wrapType)
			if done {
				return diags, final
			}
		}
		if len(candidates) > 1 {
			diags = append(diags, Diagnostic{
				Message: ambiguousOverloadMessage(functionTypeLabels(memberName, candidates)),
				Node:    expr,
			})
			c.infer.set(expr, UnknownType{})
			return diags, UnknownType{}
		}
		if len(candidates) == 1 {
			final := c.finalizeMemberAccessType(expr, wrapType, candidates[0])
			return diags, final
		}
		diags = append(diags, Diagnostic{
			Message: fmt.Sprintf("typechecker: cannot access member '%s' on type %s", memberName, typeName(objectType)),
			Node:    expr,
		})
	}

	c.infer.set(expr, UnknownType{})
	return diags, UnknownType{}
}

func (c *Checker) interfaceMemberFunction(iface InterfaceType, args []Type, self Type, name string) (FunctionType, bool) {
	if iface.InterfaceName == "" || iface.Methods == nil {
		return FunctionType{}, false
	}
	methodType, ok := iface.Methods[name]
	if !ok {
		return FunctionType{}, false
	}
	subst := map[string]Type{"Self": self}
	if len(iface.TypeParams) > 0 {
		for i, spec := range iface.TypeParams {
			if spec.Name == "" {
				continue
			}
			arg := Type(UnknownType{})
			if i < len(args) && args[i] != nil {
				arg = args[i]
			}
			subst[spec.Name] = arg
		}
	}
	c.applySelfPatternConstructorSubstitution(subst, iface, self)
	methodType = substituteFunctionScope(methodType, subst)
	methodType = bindMethodType(methodType)
	return methodType, true
}
