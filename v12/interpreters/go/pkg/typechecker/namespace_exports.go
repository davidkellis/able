package typechecker

import "strings"

// An interface-valued binding has the same Type as an interface declaration.
// Preserve declaration provenance through imports rather than guessing by type.
func (pc *ProgramChecker) exportTypeNamespace(pkg, name string) bool {
	seen := map[string]bool{}
	for {
		key := pkg + "." + name
		if seen[key] {
			return false
		}
		seen[key] = true
		if exports := pc.exports[pkg]; exports != nil && exports.typeNamespaces[name] {
			return true
		}
		target := reexportedSymbols[key]
		split := strings.LastIndex(target, ".")
		if split < 0 {
			return false
		}
		pkg, name = target[:split], target[split+1:]
	}
}
