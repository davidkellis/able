package graal

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"able/interpreter-go/pkg/ast"
)

// nameClauseTypes replaces the plain name of a type in a clause (`case Circle
// =>`) by the pattern that tests for it, as the checker does (spec 5.2.1). A
// singleton struct stays: its name is also its value.
func nameClauseTypes(module *ast.Module, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) {
	for _, stmt := range module.Body {
		parameters, _ := namesDeclaredWithin(stmt)
		var named func(pattern ast.Pattern) ast.Pattern
		named = func(pattern ast.Pattern) ast.Pattern {
			switch p := pattern.(type) {
			case *ast.ArrayPattern:
				for i, element := range p.Elements {
					p.Elements[i] = named(element)
				}
			case *ast.Identifier:
				name := strings.TrimRight(p.Name, "0123456789") // the resolver's `Circle$3`
				if !strings.HasSuffix(name, "$") {
					name = p.Name
				}
				name = strings.TrimSuffix(name, "$")
				if first, _ := utf8.DecodeRuneInString(name); !unicode.IsUpper(first) {
					return pattern
				}
				id := resolvedID(p, name)
				if name == "Array" {
					return ast.AnyArrayPattern(id)
				}
				if layout := structNamed(name, structs, ifaces, nil); layout != nil {
					if layout.singleton {
						return pattern
					}
					return ast.NamedTypePattern(id, false, 0)
				}
				if template := structTemplates[name]; template != nil {
					if template.singleton {
						return pattern
					}
					positional := 0
					if template.positional {
						positional = len(template.fields)
					}
					return ast.NamedTypePattern(id, true, positional)
				}
				if name == "IteratorEnd" || slices.Contains(syncErrorNames, name) || slices.Contains(futureStatusNames, name) {
					return pattern
				}
				if parameters[name] || ast.IsTypeParameterName(name) || typeNameInScope(name, structs, ifaces) {
					return ast.NamedTypePattern(id, false, 0)
				}
			}
			return pattern
		}
		ast.Walk(stmt, func(node ast.Node) bool {
			for _, clause := range variableClauses(node) {
				if clause != nil {
					clause.Pattern = named(clause.Pattern)
				}
			}
			return true
		})
	}
}

// variableClauses are the clauses of a match or rescue; those of a declaration
// with `else` declare new names, whatever they look like.
func variableClauses(node ast.Node) []*ast.MatchClause {
	switch n := node.(type) {
	case *ast.MatchExpression:
		if !n.DeclarationElse {
			return n.Clauses
		}
	case *ast.RescueExpression:
		return n.Clauses
	}
	return nil
}
