package typechecker

import (
	"fmt"
	"slices"

	"able/interpreter-go/pkg/ast"
)

type overloadCandidate struct {
	fn               FunctionType
	inst             FunctionType
	params           []Type
	optionalLast     bool
	score            float64
	isGeneric        bool
	specificity      int
	inferredTypeArgs []ast.TypeExpression
	diags            []Diagnostic
	lambdaFits       []int // per lambda or function argument, -1 for others; see overload_lambdas.go
}

func cloneFunctionCall(call *ast.FunctionCall) *ast.FunctionCall {
	if call == nil {
		return nil
	}
	clone := *call
	if call.Arguments != nil {
		clone.Arguments = append([]ast.Expression(nil), call.Arguments...)
	}
	if call.TypeArguments != nil {
		clone.TypeArguments = append([]ast.TypeExpression(nil), call.TypeArguments...)
	}
	return &clone
}

func hasOptionalLastParam(params []Type) bool {
	return len(params) > 0 && typeIncludesNil(params[len(params)-1])
}

// typeIncludesNil reports that nil is a value of t, however t is written: a
// call may then omit a final parameter of this type (spec 7.4.1).
func typeIncludesNil(t Type) bool {
	t = expandAliasForUnion(t)
	if success, ok := resultSuccessType(t); ok {
		return typeIncludesNil(success)
	}
	switch v := t.(type) {
	case NullableType:
		return true
	case UnionLiteralType:
		return slices.ContainsFunc(v.Members, typeIncludesNil)
	}
	return isNilType(t) || slices.ContainsFunc(namedUnionMembers(t), typeIncludesNil)
}

func arityMatches(params []Type, argCount int, optionalLast bool) bool {
	return len(params) == argCount || (optionalLast && argCount == len(params)-1)
}

func dropOptionalParam(params []Type, argCount int, optionalLast bool) []Type {
	if optionalLast && argCount == len(params)-1 {
		return params[:len(params)-1]
	}
	return params
}

func overloadLabel(call *ast.FunctionCall) string {
	if call == nil {
		return "function"
	}
	switch callee := call.Callee.(type) {
	case *ast.Identifier:
		if callee != nil && callee.Name != "" {
			return callee.Name
		}
	case *ast.MemberAccessExpression:
		if callee != nil {
			if member, ok := callee.Member.(*ast.Identifier); ok && member != nil && member.Name != "" {
				return member.Name
			}
		}
	}
	return "function"
}

func (c *Checker) instantiateOverloadCandidate(fn FunctionType, call *ast.FunctionCall, argTypes []Type, expectedReturn Type) (FunctionType, []ast.TypeExpression, []Diagnostic) {
	clone := cloneFunctionCall(call)
	c.expectedWideningSuppressed++
	inst, diags := c.instantiateFunctionCall(fn, clone, argTypes, expectedReturn)
	c.expectedWideningSuppressed--
	var inferred []ast.TypeExpression
	if call != nil && len(call.TypeArguments) == 0 && clone != nil && len(clone.TypeArguments) > 0 {
		inferred = clone.TypeArguments
	}
	return inst, inferred, diags
}

func (c *Checker) scoreCompatibility(params []Type, argTypes []Type, allowUnknown bool) float64 {
	compareCount := len(argTypes)
	if len(params) < compareCount {
		compareCount = len(params)
	}
	score := 0.0
	for i := 0; i < compareCount; i++ {
		expected := params[i]
		actual := argTypes[i]
		if expected == nil || actual == nil || isUnknownType(expected) || isUnknownType(actual) {
			continue
		}
		if openCallback(actual) || openFunctionType(actual) {
			// Its types come from the function that is chosen (untyped_callbacks.go,
			// later_types.go).
			if want, ok := callableContext(expected); ok && len(want.Params) == len(actual.(FunctionType).Params) {
				score++
				continue
			}
		}
		if !allowUnknown && containsUnknownType(actual) && !containsUnknownType(expected) {
			return -1
		}
		if _, ok := literalMismatchMessage(actual, expected); ok {
			return -1
		}
		if !typeAssignable(actual, expected) {
			if c.convertsInExpectedContext(actual, expected) {
				score += 1
				continue
			}
			return -1
		}

		if _, ok := expected.(NullableType); ok {
			score += 1
		} else {
			score += 2
		}
	}
	return score
}

func signatureSpecificityScore(params []Type) int {
	total := 0
	for _, param := range params {
		total += overloadTypeSpecificity(param)
	}
	return total
}

// genericSpecificity scores the declared parameters that a call with argCount
// arguments uses, a method's receiver included.
func genericSpecificity(fn FunctionType, argCount int, optionalLast bool) int {
	params := dropOptionalParam(fn.Params, argCount, optionalLast)
	for _, receiver := range fn.boundReceivers {
		params = append([]Type{receiver.parameter}, params...)
	}
	return signatureSpecificityScore(params)
}

func containsUnknownType(t Type) bool {
	if t == nil {
		return false
	}
	if isUnknownType(t) {
		return true
	}
	switch v := t.(type) {
	case ArrayType:
		return containsUnknownType(v.Element)
	case MapType:
		return containsUnknownType(v.Key) || containsUnknownType(v.Value)
	case RangeType:
		if containsUnknownType(v.Element) {
			return true
		}
		for _, bound := range v.Bounds {
			if containsUnknownType(bound) {
				return true
			}
		}
		return false
	case IteratorType:
		return containsUnknownType(v.Element)
	case NullableType:
		return containsUnknownType(v.Inner)
	case UnionLiteralType:
		for _, member := range v.Members {
			if containsUnknownType(member) {
				return true
			}
		}
		return false
	case UnionType:
		for _, member := range v.Variants {
			if containsUnknownType(member) {
				return true
			}
		}
		return false
	case AppliedType:
		if containsUnknownType(v.Base) {
			return true
		}
		for _, arg := range v.Arguments {
			if containsUnknownType(arg) {
				return true
			}
		}
		return false
	case StructInstanceType:
		for _, arg := range v.TypeArgs {
			if containsUnknownType(arg) {
				return true
			}
		}
		return false
	case FunctionType:
		if containsUnknownType(v.Return) {
			return true
		}
		for _, param := range v.Params {
			if containsUnknownType(param) {
				return true
			}
		}
		return false
	case FutureType:
		return containsUnknownType(v.Result)
	default:
		return false
	}
}

func overloadTypeSpecificity(t Type) int {
	if t == nil || isUnknownType(t) {
		return 0
	}
	switch v := t.(type) {
	case TypeParameterType:
		return 0
	case PrimitiveType, IntegerType, FloatType, StructType, StructInstanceType, InterfaceType, UnionType, PackageType, ImplementationNamespaceType:
		score := 1
		if inst, ok := t.(StructInstanceType); ok {
			for _, arg := range inst.TypeArgs {
				score += overloadTypeSpecificity(arg)
			}
		}
		return score
	case AliasType:
		return 1 + overloadTypeSpecificity(v.Target)
	case AppliedType:
		score := 1 + overloadTypeSpecificity(v.Base)
		for _, arg := range v.Arguments {
			score += overloadTypeSpecificity(arg)
		}
		return score
	case ArrayType:
		return 1 + overloadTypeSpecificity(v.Element)
	case MapType:
		return 1 + overloadTypeSpecificity(v.Key) + overloadTypeSpecificity(v.Value)
	case RangeType:
		score := 1 + overloadTypeSpecificity(v.Element)
		for _, bound := range v.Bounds {
			score += overloadTypeSpecificity(bound)
		}
		return score
	case IteratorType:
		return 1 + overloadTypeSpecificity(v.Element)
	case NullableType:
		return 1 + overloadTypeSpecificity(v.Inner)
	case UnionLiteralType:
		score := 1
		for _, member := range v.Members {
			score += overloadTypeSpecificity(member)
		}
		return score
	case FunctionType:
		score := 1 + overloadTypeSpecificity(v.Return)
		for _, param := range v.Params {
			score += overloadTypeSpecificity(param)
		}
		return score
	case FutureType:
		return 1 + overloadTypeSpecificity(v.Result)
	default:
		return 0
	}
}

func compareOverloadCandidates(a, b overloadCandidate) int {
	if len(a.inst.Params) != len(b.inst.Params) {
		// The longer one fills in an omitted `?T` (spec 7.4.1): the exact arity
		// is the closer match (spec 9.4).
		if len(a.inst.Params) < len(b.inst.Params) {
			return 1
		}
		return -1
	}
	if exactOverConverting(a, b) {
		return 1
	}
	if exactOverConverting(b, a) {
		return -1
	}
	aGeneric := a.isGeneric || a.fn.pooled != nil && a.fn.pooled.generic
	bGeneric := b.isGeneric || b.fn.pooled != nil && b.fn.pooled.generic
	if aGeneric != bGeneric {
		return order(!aGeneric, !bGeneric)
	}
	receivers := compareReceivers(a.fn.pooled, b.fn.pooled)
	if aGeneric && receivers == 0 && (appliesConstructorParameter(a.fn) || appliesConstructorParameter(b.fn)) {
		if narrower, wider := patternsWithin(a.fn.Params, b.fn.Params), patternsWithin(b.fn.Params, a.fn.Params); narrower != wider {
			return order(narrower, wider)
		}
	} else if aGeneric && receivers == 0 {
		if a.specificity > b.specificity {
			return 1
		}
		if a.specificity < b.specificity {
			return -1
		}
	}
	// Between signatures of one kind the narrower parameter types win: an i32
	// overload over an i64 or a `?i32` one that the argument also fits.
	narrower, wider := parametersNarrower(a, b), parametersNarrower(b, a)
	if receivers != 0 {
		switch {
		case receivers > 0 && narrower:
			return 1
		case receivers < 0 && wider:
			return -1
		}
		return 0
	}
	switch {
	case narrower && !wider:
		return 1
	case wider && !narrower:
		return -1
	case narrower && wider && a.score != b.score:
		if a.score > b.score {
			return 1
		}
		return -1
	}
	return 0
}

// parametersNarrower reports that every parameter of a fits b's at the same
// position. Summing positions would order signatures that are incomparable.
// For a lambda or another function value the closer fit is narrower.
func parametersNarrower(left, right overloadCandidate) bool {
	a, b := left.inst.Params, right.inst.Params
	for i := range a {
		if i < len(left.lambdaFits) && i < len(right.lambdaFits) && left.lambdaFits[i] >= 0 && right.lambdaFits[i] >= 0 {
			if left.lambdaFits[i] < right.lambdaFits[i] {
				return false
			}
			continue
		}
		if isUnknownType(a[i]) && !isUnknownType(b[i]) || !typeAssignable(a[i], b[i]) {
			return false
		}
	}
	return true
}

func (c *Checker) selectBestOverload(candidates []overloadCandidate) (overloadCandidate, bool) {
	var kept []overloadCandidate
	for i, candidate := range candidates {
		beaten := false
		for j, other := range candidates {
			beaten = beaten || i != j && compareOverloadCandidates(other, candidate) > 0
		}
		if !beaten {
			kept = append(kept, candidate)
		}
	}
	switch len(kept) {
	case 0:
		return candidates[0], true
	case 1:
		return kept[0], false
	}
	return nearestOverload(kept)
}

func (c *Checker) selectPartialOverload(
	overloads []FunctionType,
	call *ast.FunctionCall,
	argTypes []Type,
	expectedReturn Type,
	explicitTypeArgs int,
) (best overloadCandidate, found, ambiguous bool) {
	allowUnknown := len(overloads) <= 1
	argCount := len(argTypes)
	var candidates []overloadCandidate
	for _, fn := range overloads {
		if explicitTypeArgs > 0 && len(sourceCallTypeParameters(fn)) != explicitTypeArgs {
			continue
		}
		inst, inferred, instDiags := c.instantiateOverloadCandidate(fn, call, argTypes, expectedReturn)
		optionalLast := hasOptionalLastParam(inst.Params)
		minArgs := len(inst.Params)
		if optionalLast && minArgs > 0 {
			minArgs = minArgs - 1
		}
		if argCount >= minArgs {
			continue
		}
		score := c.scoreCompatibility(inst.Params[:argCount], argTypes, allowUnknown)
		if score < 0 {
			continue
		}
		candidates = append(candidates, overloadCandidate{
			fn:               fn,
			inst:             inst,
			params:           inst.Params,
			optionalLast:     optionalLast,
			score:            score,
			inferredTypeArgs: inferred,
			diags:            instDiags,
		})
	}
	if len(candidates) == 0 {
		return overloadCandidate{}, false, false
	}
	rest := func(candidate overloadCandidate) []Type { return candidate.inst.Params[argCount:] }
	if context, ok := callableContext(expectedReturn); ok {
		matching := slices.DeleteFunc(slices.Clone(candidates), func(candidate overloadCandidate) bool {
			return !invariantTypeArgumentsEquivalentWithUnknown(rest(candidate), context.Params, true)
		})
		if len(matching) != 0 {
			candidates = matching
		}
	}
	best = candidates[0]
	for _, candidate := range candidates[1:] {
		if !invariantTypeArgumentsEquivalentWithUnknown(rest(candidate), rest(best), false) {
			ambiguous = true
		}
		if len(rest(candidate)) < len(rest(best)) {
			best = candidate
		}
	}
	return best, true, ambiguous
}

func (c *Checker) applyFunctionCallSignature(
	call *ast.FunctionCall,
	fn FunctionType,
	args []ast.Expression,
	argTypes []Type,
	diags []Diagnostic,
) ([]Diagnostic, Type) {
	expectedParams := fn.Params
	optionalLast := hasOptionalLastParam(expectedParams)
	argMatches := c.argumentFitsCall(call, openCallParameters(fn))
	argCount := len(argTypes)
	paramCount := len(expectedParams)
	minArgs := paramCount
	if optionalLast && paramCount > 0 {
		minArgs = paramCount - 1
	}
	if argCount > paramCount {
		diags = append(diags, c.tooManyArguments(call, paramCount, argCount))
		return diags, fn.Return
	}
	if argCount < minArgs {
		compareCount := argCount
		for i := 0; i < compareCount; i++ {
			expected := expectedParams[i]
			if !argMatches(argTypes[i], expected) {
				if msg, ok := literalMismatchMessage(argTypes[i], expected); ok {
					diags = append(diags, Diagnostic{
						Message: fmt.Sprintf("typechecker: %s", msg),
						Node:    args[i],
					})
				} else {
					diags = append(diags, Diagnostic{
						Message: fmt.Sprintf("typechecker: argument %d has type %s, expected %s%s", i+1, typeName(argTypes[i]), typeName(expected), c.ambiguityNote(argTypes[i], expected)),
						Node:    args[i],
					})
				}
			}
		}
		remaining := expectedParams[argCount:]
		resultType := FunctionType{Params: remaining, Return: fn.Return}
		return diags, resultType
	}
	if optionalLast && argCount == paramCount-1 {
		expectedParams = expectedParams[:len(expectedParams)-1]
		paramCount = len(expectedParams)
	}
	compareCount := len(argTypes)
	if paramCount < compareCount {
		compareCount = paramCount
	}
	fitting := len(diags)
	for i := 0; i < compareCount; i++ {
		expected := expectedParams[i]
		if !argMatches(argTypes[i], expected) {
			if msg, ok := literalMismatchMessage(argTypes[i], expected); ok {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: %s", msg),
					Node:    args[i],
				})
			} else {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: argument %d has type %s, expected %s%s", i+1, typeName(argTypes[i]), typeName(expected), c.ambiguityNote(argTypes[i], expected)),
					Node:    args[i],
				})
			}
		}
	}
	if len(diags) > fitting && functionMentionsParameters(fn, functionTypeParameterNames(fn)) {
		return diags, UnknownType{} // reported: a parameter left open is no type of the caller's
	}
	return diags, c.callResultType(fn, argTypes)
}

// awaitsLambdaParameter reports arguments that cannot select an overload yet: a
// lambda body is first checked while the types of its unannotated parameters
// are unknown, and again when its use has given them.
func (c *Checker) awaitsLambdaParameter(argTypes []Type) bool {
	return c.openLambdas > 0 && slices.ContainsFunc(argTypes, containsUnknownType)
}

func (c *Checker) checkOverloadedFunctionCall(
	env *Environment,
	call *ast.FunctionCall,
	overloads []FunctionType,
	args []ast.Expression,
	argTypes []Type,
	expectedReturn Type,
) ([]Diagnostic, Type) {
	argCount := len(argTypes)
	explicitTypeArgs := 0
	if call != nil {
		explicitTypeArgs = len(call.TypeArguments)
	}
	allowUnknown := len(overloads) <= 1
	candidates := make([]overloadCandidate, 0, len(overloads))
	for _, fn := range overloads {
		if explicitTypeArgs > 0 && len(sourceCallTypeParameters(fn)) != explicitTypeArgs {
			continue
		}
		inst, inferred, instDiags := c.instantiateOverloadCandidate(fn, call, argTypes, expectedReturn)
		optionalLast := hasOptionalLastParam(inst.Params)
		if !arityMatches(inst.Params, argCount, optionalLast) {
			continue
		}
		params := dropOptionalParam(inst.Params, argCount, optionalLast)
		score := c.scoreCompatibility(params, argTypes, allowUnknown)
		if score < 0 {
			continue
		}
		if optionalLast && len(params) != len(inst.Params) {
			score -= 0.5
		}
		specificity := 0
		isGeneric := len(fn.TypeParams) > 0
		if isGeneric {
			specificity = genericSpecificity(fn, argCount, optionalLast)
		}
		candidates = append(candidates, overloadCandidate{
			fn:               fn,
			inst:             inst,
			params:           params,
			optionalLast:     optionalLast,
			score:            score,
			isGeneric:        isGeneric,
			specificity:      specificity,
			inferredTypeArgs: inferred,
			diags:            instDiags,
			lambdaFits:       functionFits(argTypes, params),
		})
	}
	if len(candidates) > 0 {
		if exact := c.exactInterfaceArguments(call, candidates, argTypes); len(exact) != 0 {
			candidates = exact
		}
		candidates = defaultLiteralCandidates(candidates, args, argTypes)
		best, ambiguous := c.selectBestOverload(candidates)
		if ambiguous && c.awaitsLambdaParameter(argTypes) {
			return nil, UnknownType{}
		}
		if ambiguous {
			return []Diagnostic{{
				Message: ambiguousOverloadMessage(tiedOverloadLabels(overloadLabel(call), candidates)),
				Node:    call,
			}}, UnknownType{}
		}
		best = c.instantiateSelectedOverload(best, call, argTypes, expectedReturn)
		diags := append([]Diagnostic{}, best.diags...)
		if call != nil && len(call.TypeArguments) == 0 && len(best.inferredTypeArgs) > 0 {
			call.TypeArguments = best.inferredTypeArgs
		}
		diags = append(diags, c.checkCallObligations(env, call, best.inst, argTypes)...)
		c.recordCallableSelection(call, best.fn.Definition)
		c.notePooledReceiver(call, best.fn.pooled)
		diags, result := c.applyFunctionCallSignature(call, best.inst, args, argTypes, diags)
		noteCallbackUses(best.fn, best.params, argTypes)
		c.noteExpectedFunctions(argTypes, best.params)
		if !hasErrors(diags) {
			c.noteGenericCall(call, best.fn.Definition, best.params, result)
			var bodyDiags []Diagnostic
			bodyDiags, result = c.checkUntypedCall(env, call, best.fn.Definition, best.params, argTypes, result)
			diags = append(diags, bodyDiags...)
		}
		return diags, result
	}
	if partial, ok, ambiguous := c.selectPartialOverload(overloads, call, argTypes, expectedReturn, explicitTypeArgs); ok {
		if ambiguous && c.awaitsLambdaParameter(argTypes) {
			return nil, UnknownType{}
		}
		if ambiguous {
			return []Diagnostic{undecidedPartialCall(call)}, UnknownType{}
		}
		partial = c.instantiateSelectedOverload(partial, call, argTypes, expectedReturn)
		diags := append([]Diagnostic{}, partial.diags...)
		if call != nil && len(call.TypeArguments) == 0 && len(partial.inferredTypeArgs) > 0 {
			call.TypeArguments = partial.inferredTypeArgs
		}
		diags = append(diags, c.checkCallObligations(env, call, partial.inst, argTypes)...)
		c.recordCallableSelection(call, partial.fn.Definition)
		return c.applyFunctionCallSignature(call, partial.inst, args, argTypes, diags)
	}
	if c.awaitsLambdaParameter(argTypes) {
		return nil, UnknownType{}
	}
	return []Diagnostic{{
		Message: fmt.Sprintf("typechecker: no overloads of %s match provided arguments", overloadLabel(call)),
		Node:    call,
	}}, UnknownType{}
}
