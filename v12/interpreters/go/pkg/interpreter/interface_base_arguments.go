package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func (i *Interpreter) boundInterfaceBases(def *runtime.InterfaceDefinitionValue, self ast.TypeExpression, args []ast.TypeExpression) []ast.TypeExpression {
	if def == nil || def.Node == nil {
		return nil
	}
	bound := map[string]ast.TypeExpression{"Self": self}
	i.bindInterfaceSelfPatternBindings(bound, interfaceDefinitionIdentity(def), self)
	for index, parameter := range def.Node.GenericParams {
		if parameter != nil && parameter.Name != nil && index < len(args) {
			bound[parameter.Name.Name] = args[index]
		}
	}
	bases := make([]ast.TypeExpression, 0, len(def.Node.BaseInterfaces))
	for _, base := range def.Node.BaseInterfaces {
		base = substituteTypeParamsWithMap(base, bound)
		bases = append(bases, canonicalizeTypeExpression(base, def.Env, i.typeAliases))
	}
	return bases
}

func (i *Interpreter) matchInheritedInterfaceArgs(entry *implEntry, target string, args []ast.TypeExpression, info typeInfo, bindings map[string]ast.TypeExpression) bool {
	if target == "" || i.canonicalInterfaceName(entry.interfaceName) == i.canonicalInterfaceName(target) {
		return i.matchInterfaceArgs(entry, args, bindings)
	}
	self := i.cachedTypeExpressionFromInfo(info)
	active := map[string]bool{}
	var visit func(string, []ast.TypeExpression) bool
	visit = func(name string, templates []ast.TypeExpression) bool {
		name = i.canonicalInterfaceName(name)
		if name == i.canonicalInterfaceName(target) {
			copyEntry, copyDefinition := *entry, *entry.definition
			copyDefinition.InterfaceArgs = templates
			copyEntry.definition = &copyDefinition
			trial := make(map[string]ast.TypeExpression, len(bindings))
			for key, value := range bindings {
				trial[key] = value
			}
			if !i.matchInterfaceArgs(&copyEntry, args, trial) {
				return false
			}
			for key, value := range trial {
				bindings[key] = value
			}
			return true
		}
		if active[name] {
			return false
		}
		active[name] = true
		defer delete(active, name)
		for _, base := range i.boundInterfaceBases(i.interfaces[name], self, templates) {
			baseInfo, ok := parseTypeExpression(base)
			if ok && visit(baseInfo.name, baseInfo.typeArgs) {
				return true
			}
		}
		return false
	}
	if entry.definition == nil {
		return false
	}
	return visit(entry.interfaceName, entry.definition.InterfaceArgs)
}
