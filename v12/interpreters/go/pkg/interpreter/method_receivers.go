package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// functionDefinitionExpectsSelf reports a methods/impl function that takes a
// receiver: `fn #name`, a first parameter written Self (or Self applied to
// arguments, for constructor Self), or one written as a type resolving to the
// block's Self (marked by markSelfByType). The parameter's name does not
// matter; an untyped self is a checker error and is kept as a receiver.
func functionDefinitionExpectsSelf(def *ast.FunctionDefinition) bool {
	if def == nil {
		return false
	}
	if def.IsMethodShorthand || def.SelfByType {
		return true
	}
	if len(def.Params) == 0 || def.Params[0] == nil {
		return false
	}
	first := def.Params[0]
	if first.ParamType == nil {
		ident, ok := first.Name.(*ast.Identifier)
		return ok && ident != nil && ident.Name == "self"
	}
	return writtenSelfType(first.ParamType)
}

func writtenSelfType(expr ast.TypeExpression) bool {
	if generic, ok := expr.(*ast.GenericTypeExpression); ok && generic != nil {
		expr = generic.Base
	}
	simple, ok := expr.(*ast.SimpleTypeExpression)
	return ok && simple != nil && simple.Name != nil && simple.Name.Name == "Self"
}

// markSelfByType records whether fn's first parameter type resolves to the
// block's Self: one of the canonical targets, or a constructor target
// applied to further arguments (`Box A` for `impl ... for Box`).
func (i *Interpreter) markSelfByType(fn *ast.FunctionDefinition, env *runtime.Environment, targets ...ast.TypeExpression) {
	if fn == nil || fn.IsMethodShorthand || len(fn.Params) == 0 || fn.Params[0] == nil || fn.Params[0].ParamType == nil {
		return
	}
	param := canonicalizeTypeExpression(fn.Params[0].ParamType, env, i.typeAliases)
	matched := false
	for _, target := range targets {
		if target != nil && typeExpressionAppliesTarget(param, target) {
			matched = true
			break
		}
	}
	if fn.SelfByType != matched {
		fn.SelfByType = matched
	}
}

func typeExpressionAppliesTarget(param, target ast.TypeExpression) bool {
	if typeExpressionsEqual(param, target) {
		return true
	}
	if generic, ok := target.(*ast.GenericTypeExpression); ok && generic != nil {
		if _, bare := param.(*ast.SimpleTypeExpression); bare && typeExpressionsEqual(param, generic.Base) {
			// Omitted type arguments are inferred: `Wrap` for `Wrap T`.
			return true
		}
	}
	applied, ok := param.(*ast.GenericTypeExpression)
	if !ok || applied == nil {
		return false
	}
	var base ast.TypeExpression = target
	var prefix []ast.TypeExpression
	if generic, ok := target.(*ast.GenericTypeExpression); ok && generic != nil {
		base, prefix = generic.Base, generic.Arguments
	}
	if !typeExpressionsEqual(applied.Base, base) || len(applied.Arguments) <= len(prefix) {
		return false
	}
	for idx, arg := range prefix {
		if !typeExpressionsEqual(applied.Arguments[idx], arg) {
			return false
		}
	}
	return true
}

// interfaceSignatureTakesSelfPattern reports an interface signature whose
// first parameter is written with the interface's self-type variable
// (`self: C A` in `interface Enumerable A for C _`).
func interfaceSignatureTakesSelfPattern(iface *ast.InterfaceDefinition, sig *ast.FunctionSignature) bool {
	if iface == nil || sig == nil || len(sig.Params) == 0 || sig.Params[0] == nil || sig.Params[0].ParamType == nil {
		return false
	}
	name := typeExpressionHeadName(iface.SelfTypePattern)
	return name != "" && name != "Self" && typeExpressionHeadName(sig.Params[0].ParamType) == name
}

func typeExpressionHeadName(expr ast.TypeExpression) string {
	if generic, ok := expr.(*ast.GenericTypeExpression); ok && generic != nil {
		expr = generic.Base
	}
	if simple, ok := expr.(*ast.SimpleTypeExpression); ok && simple != nil && simple.Name != nil {
		return simple.Name.Name
	}
	return ""
}
