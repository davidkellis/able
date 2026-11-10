package interpreter

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// Check a free generic candidate without publishing inferred arguments to the
// call site. A rejected candidate must not constrain the next declaration.
func (i *Interpreter) overloadConstraintsMatch(fn *runtime.FunctionValue, args []runtime.Value, call *ast.FunctionCall) bool {
	if fn.MethodSet != nil {
		return true
	}
	plan := i.functionCallGenericPlan(fn.Declaration)
	if plan == nil || plan.expectedCount == 0 {
		return call == nil || len(call.TypeArguments) == 0 || !i.callHasExplicitTypeArguments(call)
	}
	var provided []ast.TypeExpression
	if call != nil && i.callHasExplicitTypeArguments(call) {
		provided = call.TypeArguments
	} else {
		actual := make([]ast.TypeExpression, 0, len(plan.inferenceRelevantParams))
		for _, param := range plan.inferenceRelevantParams {
			index := param.argIndex + plan.skipLeadingRuntimeArgs
			if index >= len(args) {
				break
			}
			actual = append(actual, i.typeExpressionFromValue(args[index]))
		}
		provided = i.inferCallTypeArgumentsFromActualTypes(plan, fn.Declaration, actual)
	}
	if len(provided) != plan.expectedCount {
		return false
	}
	for _, typ := range provided {
		if typ == nil {
			return false
		}
	}
	bindings := map[string]ast.TypeExpression{}
	for index, name := range plan.namesByIndex {
		bindings[name] = provided[index]
	}
	for index, param := range extractFunctionParams(fn.Declaration) {
		argIndex := index + plan.skipLeadingRuntimeArgs
		if argIndex >= len(args) {
			break
		}
		if param.ParamType != nil && !i.matchesParamTypeForOverload(fn, substituteTypeParamsWithMap(param.ParamType, bindings), args[argIndex]) {
			return false
		}
	}
	return i.enforceConstraintSpecsWithTypeArgs(plan.constraints, plan.namesByIndex, plan.expectedCount, provided, plan.callingCtx) == nil
}

// Constraint containment orders otherwise identical generic parameter shapes.
// A numeric score cannot distinguish a superset from incomparable bounds.
func (i *Interpreter) overloadConstraintsMoreSpecific(a, b *runtime.FunctionValue) bool {
	left, ok := a.Declaration.(*ast.FunctionDefinition)
	if !ok || a.MethodSet != nil || b.MethodSet != nil {
		return false
	}
	right, ok := b.Declaration.(*ast.FunctionDefinition)
	if !ok || len(left.Params) != len(right.Params) || len(left.GenericParams) != len(right.GenericParams) {
		return false
	}
	canonical := func(fn *ast.FunctionDefinition) map[string]ast.TypeExpression {
		names := map[string]ast.TypeExpression{}
		for index, param := range fn.GenericParams {
			names[param.Name.Name] = ast.Ty(fmt.Sprintf("$parameter_%d", index))
		}
		return names
	}
	ln, rn := canonical(left), canonical(right)
	key := func(expr ast.TypeExpression, names map[string]ast.TypeExpression) string {
		return typeExpressionToString(substituteTypeParamsWithMap(i.expandTypeAliasesCached(expr), names))
	}
	for index, param := range left.Params {
		if key(param.ParamType, ln) != key(right.Params[index].ParamType, rn) {
			return false
		}
	}
	constraints := func(fn *ast.FunctionDefinition, names map[string]ast.TypeExpression) map[string]bool {
		set := map[string]bool{}
		for _, constraint := range i.functionCallGenericPlan(fn).constraints {
			set[key(constraint.subject, names)+":"+key(constraint.ifaceType, names)] = true
		}
		return set
	}
	lc, rc := constraints(left, ln), constraints(right, rn)
	if len(lc) <= len(rc) {
		return false
	}
	for name := range rc {
		if !lc[name] {
			return false
		}
	}
	return true
}
