package typechecker

import (
	"fmt"
	"slices"

	"able/interpreter-go/pkg/ast"
)

func (c *Checker) instantiateFunctionCall(fnType FunctionType, call *ast.FunctionCall, argTypes []Type, expectedReturn Type) (FunctionType, []Diagnostic) {
	expectedReturn = c.outcomeExpectation(expectedReturn, fnType)
	sourceParams := sourceCallTypeParameters(fnType)
	subst := make(map[string]Type)
	var diags []Diagnostic

	argNodes := make(map[string]ast.Node)
	var callArgumentNodes []ast.Node
	if call != nil && len(call.TypeArguments) > 0 && len(sourceParams) > 0 {
		limit := len(call.TypeArguments)
		if len(sourceParams) < limit {
			limit = len(sourceParams)
		}
		for i := 0; i < limit; i++ {
			param := sourceParams[i]
			if param.Name == "" {
				continue
			}
			typeArg := call.TypeArguments[i]
			if typeArg == nil {
				continue
			}
			if node, ok := typeArg.(ast.Node); ok {
				argNodes[param.Name] = node
			}
		}
	}
	if call != nil && len(call.Arguments) > 0 {
		callArgumentNodes = make([]ast.Node, len(call.Arguments))
		for i, arg := range call.Arguments {
			if node, ok := arg.(ast.Node); ok {
				callArgumentNodes[i] = node
			}
		}
	}

	if sourceParams != nil && call != nil && len(call.TypeArguments) > 0 {
		limit := len(sourceParams)
		if len(call.TypeArguments) < limit {
			limit = len(call.TypeArguments)
		}
		for i := 0; i < limit; i++ {
			param := sourceParams[i]
			if param.Name == "" {
				continue
			}
			argExpr := call.TypeArguments[i]
			typ := c.resolveCallTypeArgument(argExpr, param.Places)
			if typ == nil {
				typ = UnknownType{}
			}
			if existing, ok := subst[param.Name]; ok {
				if !typesEquivalentForSignature(existing, typ) {
					diags = append(diags, Diagnostic{
						Message: fmt.Sprintf("typechecker: type argument '%s' provided multiple times with incompatible types (%s vs %s)", param.Name, typeName(existing), typeName(typ)),
						Node:    call,
					})
				}
				continue
			}
			subst[param.Name] = typ
		}
	}

	c.keepRigidParameters(fnType, subst)
	for _, receiver := range fnType.boundReceivers {
		diags = append(diags, c.inferTypeArguments(receiver.parameter, receiver.value, subst, call, -1)...)
	}
	fixed := make(map[string]Type, len(subst))
	for name, typ := range subst {
		fixed[name] = typ
	}
	paramLen := len(fnType.Params)
	if len(argTypes) < paramLen {
		paramLen = len(argTypes)
	}
	for i := 0; i < paramLen; i++ {
		var argNode ast.Node
		if call != nil && i < len(call.Arguments) {
			if node, ok := call.Arguments[i].(ast.Node); ok {
				argNode = node
			}
		}
		if c.waitingArgument(call, i) {
			continue // Like an integer literal, it waits for what fixes its type.
		}
		actual := c.fixedCallArgument(fnType.Params[i], argTypes[i], fixed, fnType.TypeParams)
		diags = append(diags, c.inferTypeArguments(fnType.Params[i], actual, subst, argNode, i)...)
	}

	c.inferBoundArguments(fnType, call, subst, false)
	diags = append(diags, c.inferFromExpectedReturn(fnType, call, argTypes[:paramLen], subst, expectedReturn)...)
	c.inferBoundArguments(fnType, call, subst, true) // of a subject that waited, `[7, 8]`
	if widened, ok := c.widenToExpectedReturn(fnType, call, argTypes, fixed, subst, expectedReturn); ok {
		subst = widened
	}

	inst := substituteFunctionType(fnType, subst)
	if fnType.receiverConcrete {
		if _, _, dynamic := resolveInterfaceDecl(subst[fnType.receiverParam], nil); dynamic {
			diags = append(diags, Diagnostic{Code: DiagnosticCodeStaticOnlyInterfaceMethod,
				Message: "typechecker: qualified static-only interface method requires a concrete receiver", Node: call})
		}
	}
	if call != nil && len(call.TypeArguments) == 0 && len(fnType.TypeParams) > 0 {
		inferred := make([]ast.TypeExpression, len(sourceParams))
		hasBinding := false
		for i, param := range sourceParams {
			if param.Name == "" {
				inferred[i] = ast.NewWildcardTypeExpression()
				continue
			}
			if bound, ok := subst[param.Name]; ok {
				inferred[i] = c.inferredTypeLabel(bound)
				hasBinding = true
			} else {
				inferred[i] = ast.NewWildcardTypeExpression()
			}
		}
		if hasBinding {
			call.TypeArguments = inferred
		}
	}
	if call != nil && len(inst.Obligations) > 0 {
		var extraObligations []ConstraintObligation
		var open []string
		for _, param := range fnType.TypeParams {
			if subst[param.Name] == nil {
				open = append(open, param.Name)
			}
		}
		var arguments []string
		for _, param := range sourceParams {
			if bound := subst[param.Name]; bound != nil && len(open) != 0 {
				arguments = append(arguments, formatType(bound))
			} else {
				arguments = append(arguments, "...")
			}
		}
		for i := range inst.Obligations {
			inst.Obligations[i].open, inst.Obligations[i].arguments = open, arguments
			inst.Obligations[i].undetermined = obligationUndetermined(fnType.Obligations[i], fnType.TypeParams, subst)
			node := ast.Node(call)
			if argNode, ok := argNodes[inst.Obligations[i].TypeParam]; ok {
				node = argNode
			} else if call != nil {
				if memberExpr, ok := call.Callee.(*ast.MemberAccessExpression); ok && memberExpr != nil {
					if memberNode, ok := memberExpr.Member.(ast.Node); ok && memberNode != nil {
						node = memberNode
					} else if callee, ok := call.Callee.(ast.Node); ok && callee != nil {
						node = callee
					}
				} else if callee, ok := call.Callee.(ast.Node); ok && callee != nil {
					node = callee
				}
			}
			inst.Obligations[i].Node = node
		}
		if len(extraObligations) > 0 {
			inst.Obligations = append(inst.Obligations, extraObligations...)
		}
	}
	return inst, diags
}

func (c *Checker) inferTypeArguments(expected Type, actual Type, subst map[string]Type, node ast.Node, index int) []Diagnostic {
	if expected == nil || isUnknownType(expected) {
		return nil
	}
	if actual == nil || isUnknownType(actual) {
		return nil
	}
	if expectedArgs, actualArgs, ok := c.implementedInterfaceArguments(expected, actual); ok {
		var result []Diagnostic
		for i := range expectedArgs {
			result = append(result, c.inferTypeArguments(expectedArgs[i], actualArgs[i], subst, node, index)...)
		}
		return result
	}
	if exp, act, ok := c.resultInferenceView(expected, actual); ok {
		return c.inferTypeArguments(exp, act, subst, node, index)
	}
	if exp, act, ok := sameUnionApplications(expected, actual); ok {
		var result []Diagnostic
		for i := range exp.Variants {
			result = append(result, c.inferTypeArguments(exp.Variants[i], act.Variants[i], subst, node, index)...)
		}
		return result
	}
	if members, ok := unionInferenceMembers(expected); ok {
		return c.inferUnionArguments(members, actual, subst, node, index)
	}
	switch exp := expected.(type) {
	case TypeParameterType:
		return bindTypeParameter(exp.ParameterName, actual, subst, node, index)
	case ArrayType:
		if elem, ok := arrayElementType(actual); ok && elem != nil {
			return c.inferTypeArguments(exp.Element, elem, subst, node, index)
		}
	case NullableType:
		switch act := actual.(type) {
		case NullableType:
			return c.inferTypeArguments(exp.Inner, act.Inner, subst, node, index)
		case UnionLiteralType:
			// `?U` against `i32 | nil` (an `if` with a nil branch): nil is the
			// optional's own case, so U comes from the other members.
			return c.inferTypeArguments(exp.Inner, stripNilFromUnion(act), subst, node, index)
		default:
			if isNilType(actual) {
				return nil
			}
			if success, ok := resultSuccessType(normalizeSpecialType(expandAliasForUnion(actual))); ok {
				if optional, ok := success.(NullableType); ok {
					// `?U` against `!(?i64)`, which is `?(!i64)` as well.
					actual = resultTypeOf(c.global, optional.Inner)
				}
			}
			return c.inferTypeArguments(exp.Inner, actual, subst, node, index)
		}
	case AppliedType:
		if base, ok := exp.Base.(TypeParameterType); ok {
			divide := c.divideConstructor
			if base.ParameterName == namespaceConstructorParameter {
				divide = c.interfaceSelfConstructor // also of ?T
			}
			if constructor, arguments, ok := divide(actual, len(exp.Arguments)); ok {
				result := bindTypeParameter(base.ParameterName, constructor, subst, node, index)
				for i, argument := range arguments {
					result = append(result, c.inferTypeArguments(exp.Arguments[i], argument, subst, node, index)...)
				}
				return result
			}
		}
		switch act := actual.(type) {
		case FutureType, RangeType, IteratorType, MapType:
			// A parameter written `Range T` against the type of a range value.
			if special := normalizeSpecialType(exp); !isAppliedType(special) {
				return c.inferTypeArguments(special, actual, subst, node, index)
			}
		case AppliedType:
			_, expNamed := structName(exp.Base)
			_, actNamed := structName(act.Base)
			if expNamed && actNamed && !sameStructType(exp.Base, act.Base) {
				return nil // arguments of different types do not correspond
			}
			var result []Diagnostic
			result = append(result, c.inferTypeArguments(exp.Base, act.Base, subst, node, index)...)
			limit := len(exp.Arguments)
			if len(act.Arguments) < limit {
				limit = len(act.Arguments)
			}
			for i := 0; i < limit; i++ {
				result = append(result, c.inferTypeArguments(exp.Arguments[i], act.Arguments[i], subst, node, index)...)
			}
			return result
		case StructInstanceType:
			if name, ok := structName(exp.Base); ok && (act.StructName == "" || sameStructType(act, exp.Base)) {
				if info, ok := c.structInfoFromType(exp.Base, name); ok {
					return c.inferStructArguments(info, exp.Arguments, act, subst, node, index)
				}
			}
		case StructType:
			if name, ok := structName(exp.Base); ok && (act.StructName == "" || sameStructType(act, exp.Base)) {
				instance := StructInstanceType{
					StructName: act.StructName,
					Package:    act.Package,
					Fields:     act.Fields,
					Positional: act.Positional,
				}
				if info, ok := c.structInfoFromType(exp.Base, name); ok {
					return c.inferStructArguments(info, exp.Arguments, instance, subst, node, index)
				}
			}
		case ArrayType:
			if name, ok := structName(exp.Base); ok && name == "Array" && len(exp.Arguments) > 0 {
				element := act.Element
				if element == nil {
					element = UnknownType{}
				}
				return c.inferTypeArguments(exp.Arguments[0], element, subst, node, index)
			}
		}
	case FunctionType:
		if fn, ok := actual.(FunctionType); ok {
			if len(fn.TypeParams) > 0 {
				return nil // the generic value is instantiated by the context instead
			}
			var result []Diagnostic
			limit := len(exp.Params)
			if len(fn.Params) < limit {
				limit = len(fn.Params)
			}
			for i := 0; i < limit; i++ {
				result = append(result, c.inferTypeArguments(exp.Params[i], fn.Params[i], subst, node, index)...)
			}
			result = append(result, c.inferTypeArguments(exp.Return, fn.Return, subst, node, index)...)
			return result
		}
	case FutureType:
		if future, ok := actual.(FutureType); ok {
			return c.inferTypeArguments(exp.Result, future.Result, subst, node, index)
		}
	case RangeType:
		if rng, ok := actual.(RangeType); ok {
			return c.inferTypeArguments(exp.Element, rng.Element, subst, node, index)
		}
	case IteratorType:
		if iterator, ok := actual.(IteratorType); ok {
			return c.inferTypeArguments(exp.Element, iterator.Element, subst, node, index)
		}
	case MapType:
		if m, ok := actual.(MapType); ok {
			result := c.inferTypeArguments(exp.Key, m.Key, subst, node, index)
			return append(result, c.inferTypeArguments(exp.Value, m.Value, subst, node, index)...)
		}
	}
	return nil
}

func isAppliedType(typ Type) bool {
	_, applied := typ.(AppliedType)
	return applied
}

// resultInferenceView pairs a Result with a type that is not one through the
// success type: `result: !Channel i32 := Channel.new(1)` infers from
// `Channel i32`. An Error says nothing about the success type, alone or as a
// member of a union: `BadText | i32` infers from `i32`.
func (c *Checker) resultInferenceView(expected, actual Type) (Type, Type, bool) {
	expSuccess, expResult := resultSuccessType(normalizeSpecialType(expandAliasForUnion(expected)))
	actSuccess, actResult := resultSuccessType(normalizeSpecialType(expandAliasForUnion(actual)))
	switch {
	case expResult && !actResult:
		if success := c.inferenceSuccess(actual); !isUnknownType(success) {
			return expSuccess, success, true
		}
		return UnknownType{}, actual, true
	case actResult && !expResult:
		switch expected.(type) {
		case AppliedType, ArrayType, FutureType, RangeType, FunctionType:
			return expected, actSuccess, true
		}
	}
	return nil, nil, false
}

// sameUnionApplications pairs two applications of one generic union, member
// by member. `Self B` for a union constructor is still an unexpanded one.
func sameUnionApplications(expected, actual Type) (exp, act UnionType, ok bool) {
	expand := func(typ Type) (UnionType, bool) {
		if applied, ok := typ.(AppliedType); ok {
			if union, ok := applied.Base.(UnionType); ok {
				return instantiateUnionTypeArgs(union, applied.Arguments), true
			}
			return UnionType{}, false
		}
		union, ok := typ.(UnionType)
		return union, ok
	}
	if exp, ok = expand(expected); !ok {
		return exp, act, false
	}
	act, ok = expand(actual)
	return exp, act, ok && exp.UnionName != "" && exp.UnionName == act.UnionName && len(exp.Variants) == len(act.Variants)
}

// literalJoinsUnion reports an unsuffixed whole number beside an option, result
// or other union that holds one number type it fits: in `orr(a, 7)` with
// `a: ?i64` the 7 is an i64, as wherever a ?i64 is expected.
func literalJoinsUnion(literal, typ Type) bool {
	if !isPendingIntegerLiteral(literal) {
		return false
	}
	switch normalizeSpecialType(expandAliasForUnion(typ)).(type) {
	case NullableType, UnionType, UnionLiteralType:
		return typeFits(literal, typ)
	}
	_, result := resultSuccessType(typ)
	return result && typeFits(literal, typ)
}

// nilJoins reports a type that nil, an argument before, is a value of.
func nilJoins(typ Type) bool {
	return !isNilType(typ) && !isUnknownType(typ) && typeAssignable(PrimitiveType{Kind: PrimitiveNil}, typ)
}

func bindTypeParameter(name string, actual Type, subst map[string]Type, node ast.Node, index int) []Diagnostic {
	if name == "" || actual == nil || isUnknownType(actual) {
		return nil
	}
	if existing, ok := subst[name]; ok {
		if rigid, ok := existing.(TypeParameterType); ok && rigid.ParameterName == name {
			return nil // the caller's own parameter; the argument check compares
		}
		if isPendingIntegerLiteral(existing) && literalAssignableTo(existing, actual) {
			subst[name] = typeWithoutLiteralMetadata(actual)
			return nil
		}
		if isPendingIntegerLiteral(actual) && literalAssignableTo(actual, existing) {
			return nil
		}
		if index >= 0 && literalJoinsUnion(existing, actual) || isNilType(existing) && nilJoins(actual) {
			subst[name] = actual
			return nil
		}
		if index >= 0 && literalJoinsUnion(actual, existing) || isPendingIntegerLiteral(actual) && ambiguousLiteralUnion(actual, existing) {
			return nil // the argument check reports an ambiguous one
		}
		if invariantTypeEquivalent(existing, actual) {
			return nil
		}
		if typeAssignable(existing, actual) && typeAssignable(actual, existing) {
			return nil
		}
		argLabel := index + 1
		label := namespaceParameterLabel(name)
		return []Diagnostic{{
			Message: fmt.Sprintf("typechecker: type parameter %s inferred as %s but argument %d has type %s", label, typeName(existing), argLabel, typeName(actual)),
			Node:    node,
		}}
	}
	subst[name] = actual
	return nil
}

func isPendingIntegerLiteral(typ Type) bool {
	integer, ok := typ.(IntegerType)
	return ok && integer.Literal != nil && !integer.Explicit
}

func typeWithoutLiteralMetadata(typ Type) Type {
	if integer, ok := typ.(IntegerType); ok {
		return IntegerType{Suffix: integer.Suffix}
	}
	return typ
}

func (c *Checker) inferredTypeLabel(typ Type) ast.TypeExpression {
	label := c.typeExpressionForLabelFromType(typ)
	if c != nil && label != nil {
		if c.inferredTypeLabels == nil {
			c.inferredTypeLabels = make(map[ast.TypeExpression]Type)
		}
		c.inferredTypeLabels[label] = typ
		if _, parameter := typ.(TypeParameterType); parameter {
			c.infer.set(label, typ)
		}
	}
	return label
}

// writtenTypeArguments drops the type arguments that an earlier check of the
// same expression inferred and noted there: a lambda's body is checked again when
// its parameter or result types are known.
func (c *Checker) writtenTypeArguments(args []ast.TypeExpression) []ast.TypeExpression {
	for _, arg := range args {
		if _, inferred := c.inferredTypeLabels[arg]; inferred {
			return nil
		}
	}
	return args
}

func (c *Checker) resolveCallTypeArgument(expr ast.TypeExpression, places int) Type {
	if c != nil && expr != nil {
		if typ, ok := c.inferredTypeLabels[expr]; ok {
			return typ
		}
	}
	if places != 0 {
		return c.constructorArgument(expr, places)
	}
	return c.resolveTypeReference(expr)
}

func (c *Checker) structInfoFromType(base Type, fallback string) (StructType, bool) {
	switch st := base.(type) {
	case StructType:
		return st, true
	case AppliedType:
		return c.structInfoFromType(st.Base, fallback)
	}
	if fallback == "" {
		if name, ok := structName(base); ok {
			fallback = name
		}
	}
	if fallback == "" {
		return StructType{}, false
	}
	return c.lookupStructType(fallback)
}

func (c *Checker) lookupStructType(name string) (StructType, bool) {
	if c.global == nil || name == "" {
		return StructType{}, false
	}
	if decl, ok := c.lookupTypeName(name); ok {
		if st, ok := decl.(StructType); ok {
			return st, true
		}
		if alias, ok := decl.(AliasType); ok {
			inst, _ := instantiateAlias(alias, nil)
			switch resolved := inst.(type) {
			case StructType:
				return resolved, true
			case AppliedType:
				if st, ok := resolved.Base.(StructType); ok {
					return st, true
				}
			}
		}
	}
	return StructType{}, false
}

func (c *Checker) inferStructArguments(info StructType, args []Type, actual StructInstanceType, subst map[string]Type, node ast.Node, index int) []Diagnostic {
	if info.StructName != "" && actual.StructName != "" && !sameStructType(info, actual) {
		return nil
	}
	if len(args) > 0 && len(args) == len(actual.TypeArgs) && !slices.ContainsFunc(actual.TypeArgs, containsUnknownType) {
		// The written arguments also cover a parameter that no field mentions.
		var result []Diagnostic
		for i, arg := range args {
			result = append(result, c.inferTypeArguments(arg, actual.TypeArgs[i], subst, node, index)...)
		}
		return result
	}
	substitution := make(map[string]Type, len(info.TypeParams))
	if len(info.TypeParams) > 0 && len(args) == 0 {
		// Ensure keys exist so substitution returns Unknown for missing args.
		for _, param := range info.TypeParams {
			if param.Name == "" {
				continue
			}
			substitution[param.Name] = UnknownType{}
		}
	}
	for i, param := range info.TypeParams {
		if param.Name == "" {
			continue
		}
		if i < len(args) && args[i] != nil {
			substitution[param.Name] = args[i]
		} else if _, exists := substitution[param.Name]; !exists {
			substitution[param.Name] = UnknownType{}
		}
	}

	apply := func(t Type) Type {
		if len(substitution) == 0 || t == nil {
			return t
		}
		return substituteType(t, substitution)
	}

	var result []Diagnostic
	if len(info.Fields) > 0 && len(actual.Fields) > 0 {
		for name, fieldType := range info.Fields {
			expected := apply(fieldType)
			actualField, ok := actual.Fields[name]
			if !ok || actualField == nil {
				continue
			}
			result = append(result, c.inferTypeArguments(expected, actualField, subst, node, index)...)
		}
	}

	if len(info.Positional) > 0 && len(actual.Positional) > 0 {
		limit := len(info.Positional)
		if len(actual.Positional) < limit {
			limit = len(actual.Positional)
		}
		for i := 0; i < limit; i++ {
			expected := apply(info.Positional[i])
			actualField := actual.Positional[i]
			if actualField == nil {
				continue
			}
			result = append(result, c.inferTypeArguments(expected, actualField, subst, node, index)...)
		}
	}

	return result
}
