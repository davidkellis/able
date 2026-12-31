package graal

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"able/interpreter-go/internal/spelling"
	"able/interpreter-go/pkg/ast"
)

// rejectUndeclaredTypeNames applies the checker's rule for type names (spec
// 7.1.5) to runtime-defined source, which no checker sees: a name longer than
// a type parameter's usual short form must be a type in scope or declared.
// Lowering resolves the names it needs, but not those of unused declarations.
func rejectUndeclaredTypeNames(file string, module *ast.Module, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) error {
	declared := moduleTypeNames(module)
	for _, stmt := range module.Body {
		known, open := namesDeclaredWithin(stmt)
		if open {
			continue // a wildcard import in a block: any name may be a type
		}
		var unknown *ast.SimpleTypeExpression
		ast.Walk(stmt, func(node ast.Node) bool {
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

func unknownTypeError(name string, declared, known map[string]bool, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) error {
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
	if len(found) == 0 || len(found) > 4 {
		return errors.New(unknownName("unknown type '"+name+"'; declare or import it, or declare a type parameter with that name", name))
	}
	var similar []string
	for candidate := range found {
		similar = append(similar, candidate)
	}
	slices.Sort(similar)
	return fmt.Errorf("unknown type '%s'; did you mean %s?", name, strings.Join(similar, ", "))
}

func noteKeys[V any](note func(string), names map[string]V) {
	for name := range names {
		note(name)
	}
}
