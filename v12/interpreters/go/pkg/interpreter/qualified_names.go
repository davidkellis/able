package interpreter

import (
	"strings"

	"able/interpreter-go/pkg/runtime"
)

// lookupQualifiedValue finds a name, including a package-qualified one
// (`lib.Oops`, spec 13.4) through the package alias bound by an import.
func lookupQualifiedValue(env *runtime.Environment, name string) (runtime.Value, bool) {
	if value, ok := env.Lookup(name); ok {
		return value, true
	}
	dot := strings.LastIndexByte(name, '.')
	if dot <= 0 || dot == len(name)-1 {
		return nil, false
	}
	owner, ok := env.Lookup(name[:dot])
	if !ok {
		return nil, false
	}
	var public map[string]runtime.Value
	switch pkg := owner.(type) {
	case runtime.PackageValue:
		public = pkg.Public
	case *runtime.PackageValue:
		if pkg != nil {
			public = pkg.Public
		}
	}
	value, ok := public[name[dot+1:]]
	return value, ok
}
