package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// expandNamedUnionTarget registers an implementation whose target names a
// union definition (`impl Describe for Maybe T`, or the constructor target
// `impl Mappable A for Maybe`) for each struct member of the union, so a
// method call on a member value finds it. A runtime value carries only its
// member's type; primitive and type-parameter members are left to the
// static type (they would otherwise claim every value of that type).
func (i *Interpreter) expandNamedUnionTarget(variants []targetVariant, env *runtime.Environment) []targetVariant {
	if len(variants) != 1 || env == nil {
		return variants
	}
	target := variants[0]
	union := i.unionDefinitions[target.typeName]
	if union == nil || union.Node == nil {
		return variants
	}
	bare := len(target.argTemplates) == 0
	subst := make(map[string]ast.TypeExpression, len(union.Node.GenericParams))
	if !bare {
		if len(target.argTemplates) != len(union.Node.GenericParams) {
			return variants
		}
		for idx, param := range union.Node.GenericParams {
			if param != nil && param.Name != nil {
				subst[param.Name.Name] = target.argTemplates[idx]
			}
		}
	}
	isStruct := func(name string) bool {
		value, err := env.Get(name)
		if err != nil {
			return false
		}
		switch value.(type) {
		case *runtime.StructDefinitionValue, runtime.StructDefinitionValue:
			return true
		}
		return false
	}
	var out []targetVariant
	for _, member := range unionDefinitionMembers(union.Node) {
		switch m := member.(type) {
		case *ast.SimpleTypeExpression:
			if m.Name != nil && isStruct(m.Name.Name) {
				out = append(out, targetVariant{typeName: m.Name.Name, signature: m.Name.Name})
			}
		case *ast.GenericTypeExpression:
			name, ok := simpleTypeName(m.Base)
			if !ok || !isStruct(name) {
				continue
			}
			if bare {
				out = append(out, targetVariant{typeName: name, signature: name})
				continue
			}
			substituted := substituteAliasTypeExpression(m, subst, i.typeAliases, nil)
			applied, ok := substituted.(*ast.GenericTypeExpression)
			if !ok {
				continue
			}
			out = append(out, targetVariant{
				typeName:     name,
				argTemplates: append([]ast.TypeExpression(nil), applied.Arguments...),
				signature:    typeExpressionToString(applied),
			})
		}
	}
	if len(out) == 0 {
		return variants
	}
	return out
}

// unionDefinitionMembers flattens a union definition's member types.
func unionDefinitionMembers(def *ast.UnionDefinition) []ast.TypeExpression {
	var members []ast.TypeExpression
	var flatten func(ast.TypeExpression)
	flatten = func(t ast.TypeExpression) {
		if u, ok := t.(*ast.UnionTypeExpression); ok && u != nil {
			for _, member := range u.Members {
				flatten(member)
			}
			return
		}
		members = append(members, t)
	}
	if def != nil {
		for _, member := range def.Variants {
			flatten(member)
		}
	}
	return members
}

// receiverIsNamedUnionStructMember reports whether a struct receiver is a
// struct member of the union definition the method set's target names.
func (i *Interpreter) receiverIsNamedUnionStructMember(target ast.TypeExpression, receiver runtime.Value) bool {
	inst, ok := receiver.(*runtime.StructInstanceValue)
	if !ok || inst == nil || inst.Definition == nil || inst.Definition.Node == nil || inst.Definition.Node.ID == nil {
		return false
	}
	if applied, ok := target.(*ast.GenericTypeExpression); ok && applied != nil {
		target = applied.Base
	}
	name, ok := simpleTypeName(target)
	if !ok {
		return false
	}
	union := i.unionDefinitions[name]
	if union == nil || union.Node == nil {
		return false
	}
	for _, member := range unionDefinitionMembers(union.Node) {
		if applied, ok := member.(*ast.GenericTypeExpression); ok && applied != nil {
			member = applied.Base
		}
		if memberName, ok := simpleTypeName(member); ok && memberName == inst.Definition.Node.ID.Name {
			return true
		}
	}
	return false
}
