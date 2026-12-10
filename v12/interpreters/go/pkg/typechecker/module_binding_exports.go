package typechecker

import (
	"sort"

	"able/interpreter-go/pkg/ast"
)

func (c *declarationCollector) recordExport(name string, node ast.Node) {
	for _, exported := range c.exports {
		if exported.name == name {
			return
		}
	}
	c.exports = append(c.exports, exportRecord{name: name, node: node})
}

// Module values are checked in the module body scope, after declarations have
// been gathered. Capture their final inferred types without exporting imports
// or bindings from nested expressions and function bodies.
func (c *Checker) recordModuleBindings(env *Environment, stmt ast.Statement) {
	assignment, ok := stmt.(*ast.AssignmentExpression)
	if !ok || assignment == nil || assignment.IsPrivate {
		return
	}
	names := make(map[string]struct{})
	collectAssignmentTargetIdentifiers(assignment.Left, names)
	ordered := make([]string, 0, len(names))
	for name := range names {
		if name != "_" && env.HasInCurrentScope(name) {
			ordered = append(ordered, name)
		}
	}
	sort.Strings(ordered)
	for _, name := range ordered {
		found := false
		for i, exported := range c.publicDeclarations {
			if exported.name == name {
				c.publicDeclarations[i].node = assignment
				found = true
				break
			}
		}
		if !found {
			c.publicDeclarations = append(c.publicDeclarations, exportRecord{name: name, node: assignment})
		}
	}
}

func publicFunctionOverloads(typ Type) Type {
	group, ok := typ.(FunctionOverloadType)
	if !ok {
		return typ
	}
	public := make([]FunctionType, 0, len(group.Overloads))
	for _, fn := range group.Overloads {
		if fn.Definition == nil || !fn.Definition.IsPrivate {
			public = append(public, fn)
		}
	}
	if len(public) == 1 {
		return public[0]
	}
	return FunctionOverloadType{Overloads: public}
}

// privateModuleBindingNames lists the names a module's `private` package-level
// bindings declare (spec 13.5).
func privateModuleBindingNames(module *ast.Module) []string {
	if module == nil {
		return nil
	}
	var out []string
	for _, stmt := range module.Body {
		assignment, ok := stmt.(*ast.AssignmentExpression)
		if !ok || assignment == nil || !assignment.IsPrivate {
			continue
		}
		names := make(map[string]struct{})
		collectAssignmentTargetIdentifiers(assignment.Left, names)
		for name := range names {
			if name != "_" {
				out = append(out, name)
			}
		}
	}
	sort.Strings(out)
	return out
}
