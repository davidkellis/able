package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// Interface names identify single signatures even when a generic interface is
// never instantiated. Free and inherent overload groups follow other rules.
func checkInterfaceMethodNames(filename string, signatures []*ast.FunctionSignature) error {
	seen := make(map[string]bool, len(signatures))
	for _, signature := range signatures {
		if signature == nil || signature.Name == nil {
			return fmt.Errorf("%s:%d: interface method is missing a name", filename, lineOf(signature))
		}
		name := signature.Name.Name
		if seen[name] {
			return fmt.Errorf("%s:%d: duplicate method %s", filename, lineOf(signature), name)
		}
		seen[name] = true
	}
	return nil
}
