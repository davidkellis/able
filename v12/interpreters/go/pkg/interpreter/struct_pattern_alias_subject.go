package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// Generic arguments omitted by a nominal pattern come from the subject.
// Resolve aliases before comparing the nominal declaration and its arguments.
func (i *Interpreter) structPatternTypeMatches(pattern *ast.StructPattern, value *runtime.StructInstanceValue, env *runtime.Environment) bool {
	if pattern.StructType == nil {
		return true
	}
	if value == nil || value.Definition == nil || value.Definition.Node == nil || value.Definition.Node.ID == nil {
		return false
	}
	name := pattern.StructType.Name
	if env != nil {
		if definition, ok := env.StructDefinition(name); ok && definition != nil {
			return definition == value.Definition
		}
	}
	if alias := i.typeAliases[name]; alias != nil {
		target := i.expandTypeAliasesCached(alias.TargetType)
		actual := i.typeExpressionFromValue(value)
		return matchTypeExpressionTemplate(target, actual, genericNameSet(alias.GenericParams), map[string]ast.TypeExpression{})
	}
	return value.Definition.Node.ID.Name == name
}
