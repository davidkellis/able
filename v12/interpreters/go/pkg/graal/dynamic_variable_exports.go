package graal

import (
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// dynamicReaderPrefix names the exported function that reads a package
// variable. `dynimport p.{base}` cannot tell a variable from a function when
// it is compiled, so the runtime binds a variable's name to its reader.
const dynamicReaderPrefix = "__able_read_"

// dynamicVariableReaders is Able source with one reader for each variable the
// module declares or assigns. The package's other variables whose type every
// program has get theirs again, so that nothing needs the program that
// declared them.
func dynamicVariableReaders(module *ast.Module, prior map[string]dynamicGlobal) string {
	var out strings.Builder
	seen := map[string]bool{}
	reader := func(name string) {
		if name != "_" && !seen[name] {
			seen[name] = true
			out.WriteString("fn " + dynamicReaderPrefix + name + "() { " + name + " }\n")
		}
	}
	var others []string
	for name, global := range prior {
		if global.Type.common() {
			others = append(others, name)
		}
	}
	sort.Strings(others)
	for _, node := range module.Body {
		assignment, ok := node.(*ast.AssignmentExpression)
		if !ok || assignment.Operator != ast.AssignmentDeclare && assignment.Operator != ast.AssignmentAssign {
			continue
		}
		for _, name := range globalPatternNames(assignment.Left) {
			reader(name.Name)
		}
	}
	for _, name := range others {
		if !replaced(module, name) {
			reader(name)
		}
	}
	return out.String()
}

// replaced reports a declaration that takes a variable's name.
func replaced(module *ast.Module, name string) bool {
	for _, node := range module.Body {
		var id *ast.Identifier
		switch declaration := node.(type) {
		case *ast.FunctionDefinition:
			id = declaration.ID
		case *ast.StructDefinition:
			id = declaration.ID
		case *ast.UnionDefinition:
			id = declaration.ID
		case *ast.InterfaceDefinition:
			id = declaration.ID
		case *ast.TypeAliasDefinition:
			id = declaration.ID
		}
		if id != nil && id.Name == name {
			return true
		}
	}
	return false
}

// common reports a type that is the same in every program: a primitive or a
// value whose type is not known.
func (wire dynamicGlobalType) common() bool {
	return wire.Kind != 0 && wire.Elem == nil && len(wire.Args) == 0 && len(wire.Variants) == 0 && wire.Definition == nil && !wire.Generator &&
		(wire.Class == "" || wire.Class == fieldValueClass || strings.HasPrefix(wire.Class, "java/lang/"))
}
