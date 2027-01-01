package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// LocalDeclarationMessage refuses a declaration of a type, an implementation or
// methods inside a function: they belong to the package (spec 13.5). It is empty
// for every other statement.
func LocalDeclarationMessage(stmt ast.Statement) string {
	kind, text := "", ""
	switch s := stmt.(type) {
	case *ast.StructDefinition:
		kind, text = "a struct", "struct "+identifierName(s.ID)
	case *ast.UnionDefinition:
		kind, text = "a union", "union "+identifierName(s.ID)
	case *ast.InterfaceDefinition:
		kind, text = "an interface", "interface "+identifierName(s.ID)
	case *ast.TypeAliasDefinition:
		kind, text = "a type alias", "type "+identifierName(s.ID)
	case *ast.ImplementationDefinition:
		kind, text = "an implementation", "impl "+identifierName(s.InterfaceName)+" for "+ast.TypeLabel(s.TargetType)
	case *ast.MethodsDefinition:
		kind, text = "a `methods` block", "methods "+ast.TypeLabel(s.TargetType)
	default:
		return ""
	}
	return fmt.Sprintf("%s can only be declared at package level: move `%s` out of the function (spec 13.5)", kind, text)
}

func (c *Checker) localDeclaration(env *Environment, stmt ast.Statement) []Diagnostic {
	if env == c.moduleEnv || env == c.global {
		return nil
	}
	message := LocalDeclarationMessage(stmt)
	if message == "" {
		return nil
	}
	switch s := stmt.(type) {
	case *ast.StructDefinition:
		c.defineMisplacedType(env, s.ID)
	case *ast.UnionDefinition:
		c.defineMisplacedType(env, s.ID)
	case *ast.InterfaceDefinition:
		c.defineMisplacedType(env, s.ID)
	case *ast.TypeAliasDefinition:
		c.defineMisplacedType(env, s.ID)
	}
	return []Diagnostic{{Message: "typechecker: " + message, Node: stmt}}
}

// defineMisplacedType keeps the uses of the name from being reported as well.
func (c *Checker) defineMisplacedType(env *Environment, id *ast.Identifier) {
	if id != nil && id.Name != "" {
		env.Define(id.Name, UnknownType{})
	}
}
