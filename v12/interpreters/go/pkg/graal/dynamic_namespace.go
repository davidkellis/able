package graal

import (
	"fmt"
	"os"
	"strings"

	"able/interpreter-go/internal/dynpackage"
	"able/interpreter-go/pkg/parser"
)

// Routing uses the ordinary parser before selecting a namespace's retained
// declarations. No host lexer or parent snapshot may reinterpret the source.
func dynamicPackageRoute(path, base string) (string, error) {
	source, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	p, err := parser.NewModuleParser()
	if err != nil {
		return "", err
	}
	defer p.Close()
	module, err := p.ParseModule(source)
	if err != nil {
		return "", fmt.Errorf("%s: %w", path, err)
	}
	var target []string
	if module.Package != nil {
		for _, name := range module.Package.NamePath {
			target = append(target, name.Name)
		}
	}
	return strings.Join(dynpackage.Resolve(strings.Split(base, "."), target), "."), nil
}
