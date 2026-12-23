package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// staticImportDiagnostics checks the function an `import pkg.{Type.fn}`
// selector names (spec 9.3). A type the package only re-exports is checked
// where the function is used.
func staticImportDiagnostics(export *packageExports, pkgName string, sel *ast.ImportSelector) []Diagnostic {
	if sel.Member == nil || export.symbols[sel.Name.Name] == nil {
		return nil
	}
	name := sel.Name.Name + "." + sel.Member.Name
	if export.symbols[name] != nil {
		return nil
	}
	problem := fmt.Sprintf("typechecker: package '%s' has no symbol '%s'", pkgName, name)
	if _, private := export.private[name]; private {
		problem = fmt.Sprintf("typechecker: package '%s' symbol '%s' is private", pkgName, name)
	}
	return []Diagnostic{{Message: problem, Node: sel}}
}
