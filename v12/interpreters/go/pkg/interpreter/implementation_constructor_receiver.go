package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// Keep a partially applied constructor header intact while using its complete
// receiver pattern for applicability, bindings and method receiver checks.
func implementationReceiverTarget(def *ast.ImplementationDefinition, iface *runtime.InterfaceDefinitionValue, env *runtime.Environment) ast.TypeExpression {
	if def == nil {
		return nil
	}
	if iface == nil || iface.Node == nil {
		return def.TargetType
	}
	pattern, ok := iface.Node.SelfTypePattern.(*ast.GenericTypeExpression)
	if !ok {
		return def.TargetType
	}
	arity := 0
	for _, argument := range pattern.Arguments {
		_, hole := argument.(*ast.WildcardTypeExpression)
		if simple, ok := argument.(*ast.SimpleTypeExpression); ok && simple.Name != nil && simple.Name.Name == "_" {
			hole = true
		}
		if hole {
			arity++
		} else if arity != 0 {
			return def.TargetType
		}
	}
	if arity == 0 || len(def.InterfaceArgs) < arity {
		return def.TargetType
	}
	applied, ok := def.TargetType.(*ast.GenericTypeExpression)
	if !ok || len(applied.Arguments) == 0 {
		// Bare constructor lookup already supports inferred or absent instance
		// arguments. Only a bound prefix needs its missing trailing positions.
		return def.TargetType
	}
	base := applied.Base
	name, simple := base.(*ast.SimpleTypeExpression)
	if !simple || name.Name == nil || env == nil {
		return def.TargetType
	}
	value, err := env.Get(name.Name.Name)
	if err != nil {
		return def.TargetType
	}
	definition, err := toStructDefinitionValue(value, name.Name.Name)
	if err != nil || definition.Node == nil || len(applied.Arguments)+arity != len(definition.Node.GenericParams) {
		return def.TargetType
	}
	arguments := append([]ast.TypeExpression(nil), applied.Arguments...)
	arguments = append(arguments, def.InterfaceArgs[len(def.InterfaceArgs)-arity:]...)
	return ast.NewGenericTypeExpression(base, arguments)
}
