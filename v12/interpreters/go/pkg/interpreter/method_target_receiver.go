package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func (i *Interpreter) methodTargetMatchesReceiver(fn *runtime.FunctionValue, receiver runtime.Value) bool {
	if fn == nil || fn.MethodSet == nil || fn.MethodSet.TargetType == nil {
		return true
	}
	if view, ok := receiver.(*runtime.InterfaceValue); ok && view != nil {
		receiver = view.Underlying
	}
	target := fn.MethodSet.TargetType
	base := target
	if applied, ok := base.(*ast.GenericTypeExpression); ok {
		base = applied.Base
	}
	nominal := false
	if named, ok := base.(*ast.SimpleTypeExpression); ok && named.Name != nil && fn.Closure != nil {
		_, nominal = fn.Closure.StructDefinition(named.Name.Name)
	}
	if !nominal {
		target = i.expandTypeAliasesCached(target)
	}
	if inst, ok := receiver.(*runtime.StructInstanceValue); ok && inst != nil && inst.Definition != nil && inst.Definition.Node != nil && len(inst.Definition.Node.GenericParams) == 0 && len(fn.MethodSet.GenericParams) == 0 {
		if named, ok := base.(*ast.SimpleTypeExpression); ok && named.Name != nil && fn.Closure != nil {
			if definition, ok := fn.Closure.StructDefinition(named.Name.Name); ok && definition == inst.Definition {
				// Preserve the declaration identity when a global alias from
				// another package has rewritten this non-generic target.
				return true
			}
		}
	}
	actual := i.typeExpressionFromValue(receiver)
	matchActual := actual
	if fn.MethodPriority < 0 {
		// Impl selection has already applied its constructor/interface pattern.
		// A bare constructor target denotes the instantiated receiver family.
		if _, bare := target.(*ast.SimpleTypeExpression); bare {
			if applied, ok := matchActual.(*ast.GenericTypeExpression); ok {
				matchActual = applied.Base
			}
		}
	}
	matched := actual != nil && matchTypeExpressionTemplate(target, matchActual, genericNameSet(fn.MethodSet.GenericParams), map[string]ast.TypeExpression{})
	if union, ok := target.(*ast.UnionTypeExpression); ok && !matched {
		for _, variant := range union.Members {
			if matchTypeExpressionTemplate(variant, actual, genericNameSet(fn.MethodSet.GenericParams), map[string]ast.TypeExpression{}) {
				matched = true
				break
			}
		}
	}
	if !matched {
		return i.receiverIsNamedUnionStructMember(target, receiver)
	}
	inst, ok := receiver.(*runtime.StructInstanceValue)
	if !ok || inst == nil || inst.Definition == nil || fn.Closure == nil {
		return true
	}
	if applied, ok := target.(*ast.GenericTypeExpression); ok {
		target = applied.Base
	}
	if named, ok := target.(*ast.SimpleTypeExpression); ok && named.Name != nil {
		if definition, ok := fn.Closure.StructDefinition(named.Name.Name); ok && definition != nil {
			return definition == inst.Definition
		}
	}
	return true
}
