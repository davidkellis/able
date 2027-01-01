package typechecker

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// A callable context supplies parameter types for selecting a declaration.
// Select before checking the result type: return types never rank overloads.
func (c *Checker) contextualFunctionValue(expr ast.Expression, actual Type, expected FunctionType) ([]Diagnostic, Type) {
	var declarations []FunctionType
	switch value := actual.(type) {
	case FunctionOverloadType:
		declarations = value.Overloads
	case FunctionType:
		declarations = []FunctionType{value}
	default:
		return nil, actual
	}
	best, message := c.selectContextualOverload(expr, declarations, expected.Params, expected.Return)
	if converted, ok := c.convertedOverload(declarations, expected); ok && message != "" {
		return nil, converted
	}
	if message == "" {
		if exactTypeEquivalent(best, expected) || c.functionConverts(best, expected) {
			return nil, best
		}
		message = fmt.Sprintf("typechecker: callable value has type %s, expected %s",
			formatType(best), formatType(expected))
	}
	return []Diagnostic{{Severity: SeverityError, Code: DiagnosticCodeCallableSignatureMismatch,
		Message: message, Node: expr}}, expected
}

// convertedOverload is the one declaration whose value converts to expected,
// for the case that none has its parameter types.
func (c *Checker) convertedOverload(declarations []FunctionType, expected FunctionType) (Type, bool) {
	var found Type
	for _, fn := range declarations {
		if !c.functionConverts(fn, expected) {
			continue
		}
		if found != nil {
			return nil, false
		}
		found = fn
	}
	return found, found != nil
}

// selectContextualOverload picks the declaration with exactly these parameter
// types, or says why there is none.
func (c *Checker) selectContextualOverload(expr ast.Expression, declarations []FunctionType, params []Type, ret Type) (FunctionType, string) {
	call := &ast.FunctionCall{Callee: expr}
	var candidates []overloadCandidate
	refused := "" // the bound that the only declaration with these parameters needs
	for _, fn := range declarations {
		if len(fn.Params) != len(params) {
			continue
		}
		inst, _, diags := c.instantiateOverloadCandidate(fn, call, params, ret)
		if len(diags) != 0 || len(inst.TypeParams) != 0 ||
			!invariantTypeArgumentsEquivalentWithUnknown(inst.Params, params, false) {
			continue
		}
		if unmet := c.evaluateObligations(inst.Obligations); len(unmet) != 0 {
			refused = unmet[0].Message
			continue
		}
		// The selected monomorphic value has discharged these requirements.
		inst.Where = nil
		inst.Obligations = nil
		candidates = append(candidates, overloadCandidate{
			fn: fn, inst: inst, params: inst.Params,
			isGeneric: len(fn.TypeParams) != 0, specificity: signatureSpecificityScore(fn.Params),
		})
	}
	if len(candidates) == 0 {
		if refused != "" && len(declarations) == 1 {
			return FunctionType{}, refused
		}
		return FunctionType{}, unfitFunctionMessage(expr, declarations, FunctionType{Params: params, Return: ret})
	}
	best, ambiguous := c.selectBestOverload(candidates)
	if ambiguous {
		return FunctionType{}, ambiguousOverloadMessage(tiedOverloadLabels("", candidates))
	}
	return best.inst, ""
}

// unfitFunctionMessage names the types that a function has and the one that is
// expected where it stands as a value.
func unfitFunctionMessage(expr ast.Expression, declarations []FunctionType, expected FunctionType) string {
	name := calleeText(expr)
	if len(declarations) == 1 && exactTypeEquivalent(FunctionType{Params: declarations[0].Params, Return: declarations[0].Return}, expected) {
		// `Box.tag` for `methods Box T { fn tag() -> String }` is of this type,
		// and nothing says what T is.
		return fmt.Sprintf("typechecker: nothing says what the type parameters of %s are; write a function that calls it, as in `{ => %s<...>() }`", name, name)
	}
	if name == "" {
		name = "the function"
	}
	types := make([]string, 0, len(declarations))
	for _, fn := range declarations {
		types = append(types, typeName(fn))
	}
	wanted := make([]string, len(expected.Params))
	for i, param := range expected.Params {
		wanted[i] = typeName(param)
	}
	what := "(" + strings.Join(wanted, ", ") + ")"
	if expected.Return != nil {
		what = typeName(expected)
	}
	return fmt.Sprintf("typechecker: %s is %s, and a function of type %s is expected here; write a lambda that converts", name, strings.Join(types, " and "), what)
}

// overloadContext is the function type that selects a declaration of an
// overloaded value: expected itself, or its one function member.
func (c *Checker) overloadContext(actual, expected Type) (FunctionType, bool) {
	if fn, ok := expected.(FunctionType); ok {
		return fn, true
	}
	if _, overloaded := actual.(FunctionOverloadType); !overloaded || expected == nil {
		return FunctionType{}, false
	}
	if fn, ok := callableContext(unwrapPatternCoverageAlias(expected)); ok {
		return fn, true
	}
	components, known := c.patternCoverageComponents(expected)
	var found FunctionType
	count := 0
	for _, component := range components {
		if fn, ok := callableContext(component); ok {
			found = fn
			count++
		}
	}
	return found, known && count == 1
}

// assignedOverload selects the declaration of an overloaded value stored in a
// field or element of the given type.
func (c *Checker) assignedOverload(expr ast.Expression, actual, expected Type) ([]Diagnostic, Type) {
	if _, overloaded := actual.(FunctionOverloadType); !overloaded {
		return nil, actual
	}
	callable, ok := c.overloadContext(actual, expected)
	if !ok || !completeMonomorphicFunctionType(callable) {
		return nil, actual
	}
	diags, selected := c.contextualFunctionValue(expr, actual, callable)
	c.infer.set(expr, selected)
	return diags, selected
}

// overloadedArgument selects the declaration of an overloaded function or
// method passed where the other arguments fix the parameter types.
func (c *Checker) overloadedArgument(argument ast.Expression, value FunctionOverloadType, expected FunctionType, open map[string]bool) (Type, []Diagnostic, bool) {
	for _, param := range expected.Params {
		if typeMentionsParameters(param, open) || containsUnknownType(param) {
			return nil, nil, false
		}
	}
	if !typeMentionsParameters(expected.Return, open) && !containsUnknownType(expected.Return) {
		diags, typ := c.contextualFunctionValue(argument, value, expected)
		return typ, diags, true
	}
	best, message := c.selectContextualOverload(argument, value.Overloads, expected.Params, nil)
	if message != "" {
		return expected, []Diagnostic{{Severity: SeverityError, Code: DiagnosticCodeCallableSignatureMismatch, Message: message, Node: argument}}, true
	}
	return best, nil, true
}
