package graal

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"able/interpreter-go/internal/spelling"
	"able/interpreter-go/pkg/ast"
)

// rejectUndeclaredTypeNames applies the checker's rule for type names (spec
// 7.1.5) to runtime-defined source, which no checker sees: a name longer than
// a type parameter's usual short form must be a type in scope or declared.
// Lowering resolves the names it needs, but not those of unused declarations.
func rejectUndeclaredTypeNames(file string, module *ast.Module, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) error {
	declared, values := moduleTypeNames(module), packageVariables()
	for _, stmt := range module.Body {
		known, open := namesDeclaredWithin(stmt)
		if open {
			continue // a wildcard import in a block: any name may be a type
		}
		var unknown *ast.SimpleTypeExpression
		var variable *ast.Identifier
		ast.Walk(stmt, func(node ast.Node) bool {
			if variable == nil {
				variable = capitalizedVariable(node, func(name string) bool {
					return known[name] || declared[name] || typeNameInScope(name, structs, ifaces) ||
						activeGlobals != nil && activeGlobals.byName[name] != nil && !values[name]
				})
			}
			simple, ok := node.(*ast.SimpleTypeExpression)
			if !ok || unknown != nil || simple.Name == nil {
				return unknown == nil
			}
			name := simple.Name.Name
			if name != "" && name != "_" && name != "isize" && name != "usize" && !strings.ContainsRune(name, '.') && !ast.IsTypeParameterName(name) &&
				!known[name] && !declared[name] && !typeNameInScope(name, structs, ifaces) {
				unknown = simple
			}
			return true
		})
		if unknown != nil {
			return placeError(file, unknown, unknownTypeError(unknown.Name.Name, declared, known, structs, ifaces))
		}
		if variable != nil {
			hint := "."
			if values[variable.Name] {
				hint = fmt.Sprintf("; to compare with the value %[1]s write `case x if x == %[1]s`.", variable.Name)
			} else if similar := similarDeclaredTypes(variable.Name, declared, known, structs, ifaces); len(similar) != 0 {
				hint = "; did you mean `" + strings.Join(similar, "`, `") + "`?"
			}
			return placeError(file, variable, fmt.Errorf("`%s` names no type here%s A variable starts with a small letter", variable.Name, hint))
		}
	}
	return nil
}

// namesDeclaredWithin lists the type parameters that stmt declares and the
// names that its blocks import.
func namesDeclaredWithin(stmt ast.Statement) (names map[string]bool, open bool) {
	names = map[string]bool{}
	imports := func(wildcard bool, selectors []*ast.ImportSelector) {
		open = open || wildcard
		for _, selector := range selectors {
			if selector == nil {
				continue
			}
			if selector.Alias != nil {
				names[selector.Alias.Name] = true
			} else if selector.Name != nil {
				names[selector.Name.Name] = true
			}
		}
	}
	ast.Walk(stmt, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.GenericParameter:
			if n.Name != nil {
				names[n.Name.Name] = true
			}
		case *ast.ImportStatement:
			imports(n.IsWildcard, n.Selectors)
		case *ast.DynImportStatement:
			imports(n.IsWildcard, n.Selectors)
		}
		return true
	})
	return names, open
}

// packageVariables lists the variables of the package itself.
func packageVariables() map[string]bool {
	names := map[string]bool{}
	if activeGlobals != nil {
		for name, field := range activeGlobals.byName {
			names[name] = field.owner == activeGlobals
		}
	}
	return names
}

// capitalizedVariable finds a name in the clauses of a match or rescue that
// starts with a capital letter and names no type or value of the package: the
// checker's clauseNameDiagnostics (spec 5.2.1).
func capitalizedVariable(node ast.Node, names func(string) bool) *ast.Identifier {
	var find func(pattern ast.Pattern) *ast.Identifier
	find = func(pattern ast.Pattern) *ast.Identifier {
		switch p := pattern.(type) {
		case *ast.ArrayPattern:
			for _, element := range p.Elements {
				if found := find(element); found != nil {
					return found
				}
			}
		case *ast.Identifier:
			name := lexicalSourceName(p.Name)
			first, _ := utf8.DecodeRuneInString(name)
			if unicode.IsUpper(first) && !futureStatusSingleton(name) && !ast.IsTypeParameterName(name) && !names(name) {
				return resolvedID(p, name)
			}
		}
		return nil
	}
	for _, clause := range variableClauses(node) {
		if clause != nil {
			if found := find(clause.Pattern); found != nil {
				return found
			}
		}
	}
	return nil
}

func unknownTypeError(name string, declared, known map[string]bool, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) error {
	similar := similarDeclaredTypes(name, declared, known, structs, ifaces)
	if len(similar) == 0 {
		return errors.New(unknownName("unknown type '"+name+"'; declare or import it, or declare a type parameter with that name", name))
	}
	return fmt.Errorf("unknown type '%s'; did you mean %s?", name, strings.Join(similar, ", "))
}

// similarDeclaredTypes lists the types that name may be a misspelling of, or
// nothing when there are too many to help.
func similarDeclaredTypes(name string, declared, known map[string]bool, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) []string {
	found := map[string]bool{}
	note := func(candidate string) {
		if spelling.Similar(name, candidate) {
			found[candidate] = true
		}
	}
	for _, builtin := range []string{"String", "bool", "char", "void", "Array", "Error", "Future", "Iterator"} {
		note(builtin)
	}
	for _, names := range []map[string]bool{declared, known} {
		for candidate := range names {
			note(candidate)
		}
	}
	noteKeys(note, structs)
	noteKeys(note, ifaces)
	noteKeys(note, structTemplates)
	noteKeys(note, unionTemplates)
	noteKeys(note, compileUnions)
	noteKeys(note, typeAliases)
	noteKeys(note, aliasTemplates)
	if len(found) > 4 {
		return nil
	}
	var similar []string
	for candidate := range found {
		similar = append(similar, candidate)
	}
	slices.Sort(similar)
	return similar
}

func noteKeys[V any](note func(string), names map[string]V) {
	for name := range names {
		note(name)
	}
}
