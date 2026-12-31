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

// eachHomeImplementation adds every loaded implementation that a module with
// these imports sees without importing its package: those at home, for the
// interfaces of its direct and indirect dependencies.
func (pc *ProgramChecker) eachHomeImplementation(imports []*ast.ImportStatement, currentPackage string, add func(*ImplementationSpec)) {
	reached := map[string]bool{kernelPackageName: true, "": true}
	var reach func(string)
	reach = func(name string) {
		if reached[name] {
			return
		}
		reached[name] = true
		if export := pc.exports[name]; export != nil {
			for _, next := range export.dependencies {
				reach(next)
			}
		}
	}
	for _, imp := range imports {
		if imp != nil {
			reach(joinImportPath(imp.PackagePath))
		}
	}
	for _, name := range pc.packageNames() {
		if pc.outsideProgram(name, currentPackage) {
			continue
		}
		export := pc.exports[name]
		if export.interfacePackages == nil {
			export.interfacePackages = make([]string, len(export.impls))
			for i, spec := range export.impls {
				export.interfacePackages[i] = pc.interfacePackage(name, spec)
			}
		}
		for i := range export.impls {
			if spec := &export.impls[i]; spec.HomePackage && reached[export.interfacePackages[i]] {
				add(spec)
			}
		}
	}
}

// interfacePackage is the package that declares the interface of an
// implementation in pkg ("" when only the prelude names it).
func (pc *ProgramChecker) interfacePackage(pkg string, spec ImplementationSpec) string {
	if spec.Definition == nil || spec.Definition.InterfaceName == nil || pc.exports[pkg] == nil {
		return ""
	}
	module := pc.exports[pkg].module
	written := explicitImport{pkg, spec.Definition.InterfaceName.Name}
	if dot := strings.LastIndex(written.symbol, "."); dot > 0 {
		written = explicitImport{importedPackage(module, written.symbol[:dot]), written.symbol[dot+1:]}
	} else if _, own := pc.exports[pkg].nominals[written.symbol]; !own {
		written = pc.importedSource(module, written)
		if written.pkg == pkg {
			return ""
		}
	}
	return pc.definitionOf(written, nil).pkg
}

// moduleDependencies lists the packages a module imports anywhere or
// re-exports.
func moduleDependencies(module *ast.Module) []string {
	var names []string
	if module == nil {
		return nil
	}
	for _, exported := range module.Exports {
		if exported != nil && len(exported.PackagePath) != 0 {
			names = append(names, joinImportPath(exported.PackagePath))
		}
	}
	ast.Walk(module, func(node ast.Node) bool {
		if imp, ok := node.(*ast.ImportStatement); ok && imp != nil {
			names = append(names, joinImportPath(imp.PackagePath))
		}
		return true
	})
	return uniqueSortedStrings(names)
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
	for i := range visible {
		seen[visible[i].Definition] = true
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
