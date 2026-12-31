package typechecker

import (
	"fmt"
	"slices"
	"strings"
)

// packageHint says how to reach a name that is not in scope but that a package
// imported as a whole has: `HashSet` after `import able.std`.
func packageHint(env *Environment, name string) string {
	if env == nil || name == "" {
		return ""
	}
	var forms []string
	env.ForEach(func(alias string, typ Type) {
		if pkg, ok := typ.(PackageType); ok && pkg.Symbols[name] != nil && pkg.Package != "" {
			forms = append(forms, fmt.Sprintf("`%s.%s`, or import it with `import %s.{%s}`", alias, name, pkg.Package, name))
		}
	})
	if len(forms) == 0 || len(forms) > 2 {
		return ""
	}
	slices.Sort(forms)
	return "; write " + strings.Join(forms, ", or ")
}

func undefinedIdentifierMessage(env *Environment, name string) string {
	return fmt.Sprintf("typechecker: undefined identifier '%s'", name) + packageHint(env, name)
}
