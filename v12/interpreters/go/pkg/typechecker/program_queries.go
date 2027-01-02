package typechecker

import "able/interpreter-go/pkg/ast"

// What a Checker asks the program it belongs to. These functions keep nothing
// themselves: they read the ProgramChecker and what names the package.
type (
	packagesDeclaring func(name string) []string
	declarationOf     func(pkg, name string) Type
	kernelDefinition  func(ast.Node) bool
	wildcardConflict  func(name, left, right string) bool
	blockImportBinder func(*Environment, *ast.ImportStatement) ([]ImplementationSpec, []MethodSetSpec, []Diagnostic)
)

// StatelessFunction tells a reader of a checker's state that the function has none.
func (packagesDeclaring) StatelessFunction() {}
func (declarationOf) StatelessFunction()     {}
func (kernelDefinition) StatelessFunction()  {}
func (wildcardConflict) StatelessFunction()  {}
func (blockImportBinder) StatelessFunction() {}
