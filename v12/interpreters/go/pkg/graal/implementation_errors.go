package graal

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// These errors say what the checker says of the same implementation: code
// defined at run time is compiled without it.

// unknownInterface explains an interface name that means nothing; with a
// package before the dot, which of the two is unknown.
func unknownInterface(name string, module *ast.Module, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) string {
	dot := strings.LastIndexByte(name, '.')
	if dot < 0 {
		return unknownName("impl references unknown interface '"+name+"'", name)
	}
	qualifier, member := name[:dot], name[dot+1:]
	for _, imported := range module.Imports {
		if imported == nil || len(imported.PackagePath) == 0 {
			continue
		}
		bound := imported.PackagePath[len(imported.PackagePath)-1].Name
		if imported.Alias != nil {
			bound = imported.Alias.Name
		}
		if bound == qualifier {
			return fmt.Sprintf("package '%s' has no interface '%s'", joinPath(imported.PackagePath), member)
		}
	}
	// An earlier definition of the package may have the import.
	for _, known := range []bool{hasQualified(structs, qualifier), hasQualified(ifaces, qualifier)} {
		if known {
			return fmt.Sprintf("package '%s' has no interface '%s'", qualifier, member)
		}
	}
	return fmt.Sprintf("unknown package '%s' in %s: import it first", qualifier, name)
}

func hasQualified[V any](names map[string]V, qualifier string) bool {
	for name := range names {
		if strings.HasPrefix(name, qualifier+".") {
			return true
		}
	}
	return false
}

func implementationMethodLabel(iface *ifaceLayout, target fmt.Stringer, method string) string {
	return fmt.Sprintf("impl %s for %s method '%s'", iface.name, target, method)
}
