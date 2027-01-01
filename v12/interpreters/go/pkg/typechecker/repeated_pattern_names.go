package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// bindWholePattern is bindPattern for a pattern that is not part of another
// one. It also reports a name that the pattern binds twice and a field that it
// matches twice (spec 5.2).
func (c *Checker) bindWholePattern(env *Environment, target ast.AssignmentTarget, valueType Type, allowDefine bool, intent *patternIntent) []Diagnostic {
	if _, single := target.(*ast.Identifier); single || target == nil {
		return c.bindPattern(env, target, valueType, allowDefine, intent)
	}
	var diags []Diagnostic
	fieldTwice := false
	ast.Walk(target, func(node ast.Node) bool {
		pattern, ok := node.(*ast.StructPattern)
		if !ok {
			return true
		}
		fields := map[string]bool{}
		for _, field := range pattern.Fields {
			if field == nil || field.FieldName == nil {
				continue
			}
			if fields[field.FieldName.Name] {
				fieldTwice = true
				diags = append(diags, Diagnostic{Message: fmt.Sprintf("typechecker: field %s is matched twice", field.FieldName.Name), Node: field})
			}
			fields[field.FieldName.Name] = true
		}
		return true
	})
	names := map[string]bool{}
	for _, name := range ast.PatternNames(target) {
		if fieldTwice {
			break // `{ x, x }` binds x twice for the same reason
		}
		if intent != nil && intent.clause && c.identifierPatternIsSingleton(env, name.Name) {
			continue
		}
		if names[name.Name] {
			diags = append(diags, Diagnostic{Message: fmt.Sprintf("typechecker: name %s is bound twice in one pattern", name.Name), Node: name})
		}
		names[name.Name] = true
	}
	return append(diags, c.bindPattern(env, target, valueType, allowDefine, intent)...)
}
