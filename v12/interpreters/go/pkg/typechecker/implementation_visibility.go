//go:build !(js && wasm)

package typechecker

import (
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// Implementation visibility (§13.5). A module uses an unnamed implementation
// that it declares, that a package it imports provides, or that its package
// declares at home (with the interface or the target type). Implementations
// elsewhere in the program are hidden; an error may name their packages.

// exposedImplementations returns the implementations importing pkg brings into
// scope: its own, those of packages it re-exports whole, and, for a type it
// re-exports, those its own imports expose (§13.4).
func (pc *ProgramChecker) exposedImplementations(pkg string) []ImplementationSpec {
	export := pc.exports[pkg]
	if export == nil {
		return nil
	}
	if export.exposed != nil {
		return export.exposed
	}
	exposed := append([]ImplementationSpec{}, export.impls...)
	export.exposed = exposed // import cycles are rejected; this only ends the recursion
	for _, name := range export.wildcards {
		exposed = append(exposed, pc.exposedImplementations(name)...)
	}
	if types := pc.reexportedTypes(pkg); len(types) > 0 {
		for _, name := range export.imports {
			for _, spec := range pc.exposedImplementations(name) {
				if types[nominalBaseName(spec.Target)] {
					exposed = append(exposed, spec)
				}
			}
		}
	}
	export.exposed = dedupeImplementations(exposed)
	return export.exposed
}

// reexportedTypes lists the types a package publishes without declaring them.
func (pc *ProgramChecker) reexportedTypes(pkg string) map[string]bool {
	types := map[string]bool{}
	export := pc.exports[pkg]
	if export == nil {
		return types
	}
	for name, typ := range export.symbols {
		if _, declared := export.nominals[name]; declared {
			continue
		}
		switch typ.(type) {
		case AliasType, StructType, UnionType, InterfaceType:
			if base := nominalBaseName(typ); base != "" {
				types[base] = true
			}
		}
	}
	prefix := pkg + "."
	for fq, target := range reexportedSymbols {
		if strings.HasPrefix(fq, prefix) {
			types[target[strings.LastIndex(target, ".")+1:]] = true
		}
	}
	return types
}

// homeImplementations returns every loaded implementation that is visible
// without an import.
func (pc *ProgramChecker) homeImplementations() []ImplementationSpec {
	var out []ImplementationSpec
	for _, name := range pc.packageNames() {
		for _, spec := range pc.exports[name].impls {
			if spec.HomePackage {
				out = append(out, spec)
			}
		}
	}
	return out
}

func (pc *ProgramChecker) packageNames() []string {
	names := make([]string, 0, len(pc.exports))
	for name, export := range pc.exports {
		if export != nil {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

// hiddenImplementations returns the loaded public unnamed implementations a
// module does not see.
func (pc *ProgramChecker) hiddenImplementations(visible []ImplementationSpec) []ImplementationSpec {
	seen := make(map[*ast.ImplementationDefinition]bool, len(visible))
	for _, spec := range visible {
		seen[spec.Definition] = true
	}
	var out []ImplementationSpec
	for _, name := range pc.packageNames() {
		for _, spec := range pc.exports[name].impls {
			if spec.ImplName == "" && !seen[spec.Definition] {
				out = append(out, spec)
			}
		}
	}
	return out
}

func dedupeImplementations(specs []ImplementationSpec) []ImplementationSpec {
	seen := make(map[*ast.ImplementationDefinition]bool, len(specs))
	out := specs[:0]
	for _, spec := range specs {
		if spec.Definition != nil {
			if seen[spec.Definition] {
				continue
			}
			seen[spec.Definition] = true
		}
		out = append(out, spec)
	}
	return out
}
