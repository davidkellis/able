package graal

import (
	"strings"

	"able/interpreter-go/pkg/ast"
)

// dynamicReaderPrefix names the exported function that reads a package
// variable. `dynimport p.{base}` cannot tell a variable from a function when
// it is compiled, so the runtime binds a variable's name to its reader.
const dynamicReaderPrefix = "__able_read_"

// dynamicVariableReaders is Able source with one reader for each variable the
// module declares or assigns.
func dynamicVariableReaders(module *ast.Module) string {
	var out strings.Builder
	seen := map[string]bool{}
	for _, node := range module.Body {
		assignment, ok := node.(*ast.AssignmentExpression)
		if !ok || assignment.Operator != ast.AssignmentDeclare && assignment.Operator != ast.AssignmentAssign {
			continue
		}
		for _, name := range globalPatternNames(assignment.Left) {
			if name.Name == "_" || seen[name.Name] {
				continue
			}
			seen[name.Name] = true
			out.WriteString("fn " + dynamicReaderPrefix + name.Name + "() { " + name.Name + " }\n")
		}
	}
	return out.String()
}
