package graal

import (
	"fmt"
	"maps"

	"able/interpreter-go/pkg/ast"
)

// Runtime fallback layouts are ambient language context, not declarations in
// every package that uses them. Explicit source declarations keep their identity.
func exportableStruct(layout *structLayout) bool {
	return !layout.ambient
}

func publicPackageScope(scope *pkgScope) *pkgScope {
	if scope != nil && scope.exports != nil {
		return scope.exports
	}
	return scope
}

// The lexical environment and the public package namespace share declaration
// objects. Exporting a dependency does not import its names into local bodies.
func collectPackageExports(scope *pkgScope, units map[string]*pkgScope) error {
	view := &pkgScope{full: scope.full, types: emptyTypes(),
		structs: map[string]*structLayout{}, ifaces: map[string]*ifaceLayout{},
		fnByName: map[string]*fnSig{}, generics: map[string]*fnSig{}, specs: map[string]*fnSig{},
		aliases: map[string]*pkgScope{}, private: scope.private, errorExports: map[string]bool{},
		imports: []*pkgScope{scope}}
	view.types.globals = &globalScope{byName: map[string]*globalField{}, byID: map[string]*globalField{},
		bridgeNames: map[string]string{}, methodNames: map[string][]*methodTarget{}}
	if err := exportAll(view, scope, nil); err != nil {
		return err
	}
	for name := range scope.kernelNames {
		view.removeName(name)
	}
	// What the package only imported is not its public name (only an explicit
	// export below re-exports it): `import pkg.*` must not bring in the `Pair`
	// that pkg imports and meet a local `struct Pair`.
	imported := importedNames(scope, units)
	for name := range ast.OwnNames(scope.ast) {
		delete(imported, name)
	}
	for name := range imported {
		view.removeName(name)
	}
	exported := map[string]bool{}
	for _, export := range scope.ast.Exports {
		if export != nil && !export.IsWildcard && export.Name != nil {
			exported[export.Name.Name] = true
		}
	}
	if err := exportPackageGlobals(view, scope, func(name string) bool { return imported[name] && !exported[name] }); err != nil {
		return err
	}
	for _, export := range scope.ast.Exports {
		if export == nil {
			continue
		}
		if !export.IsWildcard {
			if export.Name == nil {
				return fmt.Errorf("%s: named export requires a binding", scope.full)
			}
			name := export.Name.Name
			if err := exportOne(view, scope, name, name); err != nil {
				return err
			}
			continue
		}
		name := joinPath(export.PackagePath)
		target := publicPackageScope(units[name])
		if target == nil {
			return fmt.Errorf("%s: exported package %s is not loaded", scope.full, name)
		}
		if err := exportAll(view, target, nil); err != nil {
			return err
		}
		if err := exportPackageGlobals(view, target, nil); err != nil {
			return err
		}
		view.imports = append(view.imports, target)
	}
	scope.exports = view
	return nil
}

// exportPackageGlobals adds the values and methods of src to dst, but for its
// private names and those that hidden reports.
func exportPackageGlobals(dst, src *pkgScope, hidden func(string) bool) error {
	from, to := src.types.globals, dst.types.globals
	if from == nil {
		return nil
	}
	skip := func(name string) bool { return src.private[name] || hidden != nil && hidden(name) }
	for name, field := range from.byName {
		if skip(name) {
			continue
		}
		if prior := to.byName[name]; prior != nil && prior != field {
			return fmt.Errorf("%s: exported value %s conflicts with an existing name", dst.full, name)
		}
		to.byName[name], to.byID[field.id] = field, field
	}
	for name, canonical := range from.bridgeNames {
		if !skip(name) {
			to.bridgeNames[name] = canonical
		}
	}
	for name := range from.methodNames {
		if !skip(name) {
			importMethodBindings(to, from, name, name)
		}
	}
	return nil
}

// importedNames are the names that the imports of a package bind in it.
func importedNames(scope *pkgScope, units map[string]*pkgScope) map[string]bool {
	names := map[string]bool{}
	for _, imp := range scope.ast.Imports {
		if imp == nil {
			continue
		}
		for _, selected := range imp.Selectors {
			if selected != nil && selected.Name != nil && selected.Alias == nil {
				names[selected.Name.Name] = true
			} else if selected != nil && selected.Alias != nil {
				names[selected.Alias.Name] = true
			}
		}
		if source := publicPackageScope(units[joinPath(imp.PackagePath)]); imp.IsWildcard && source != nil {
			maps.Copy(names, publicNames(source))
		}
	}
	return names
}

// publicNames are the names in the public scope of a package.
func publicNames(source *pkgScope) map[string]bool {
	names := map[string]bool{}
	for name := range source.structs {
		names[name] = true
	}
	for name := range source.ifaces {
		names[name] = true
	}
	for name := range source.types.structTemplates {
		names[name] = true
	}
	for name := range source.types.unions {
		names[name] = true
	}
	for name := range source.types.unionTemplates {
		names[name] = true
	}
	for name := range source.types.aliases {
		names[name] = true
	}
	for name := range source.types.aliasTemplates {
		names[name] = true
	}
	for name := range source.fnByName {
		names[name] = true
	}
	for name := range source.generics {
		names[name] = true
	}
	if values := source.types.globals; values != nil {
		for name := range values.byName {
			names[name] = true
		}
		for name := range values.methodNames {
			names[name] = true
		}
		for name := range values.namedImpls {
			names[name] = true
		}
	}
	return names
}
