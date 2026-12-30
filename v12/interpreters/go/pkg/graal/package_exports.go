package graal

import "fmt"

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
	// Generic structs the package only imported are not its public names
	// (only an explicit export below re-exports them): `import pkg.*` must not
	// bring in the `Pair` that pkg imports and meet a local `struct Pair`.
	for name, template := range view.types.structTemplates {
		if template.home != nil && template.home != scope {
			delete(view.types.structTemplates, name)
		}
	}
	if err := exportPackageGlobals(view, scope); err != nil {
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
		if err := exportPackageGlobals(view, target); err != nil {
			return err
		}
		view.imports = append(view.imports, target)
	}
	scope.exports = view
	return nil
}

func exportPackageGlobals(dst, src *pkgScope) error {
	from, to := src.types.globals, dst.types.globals
	if from == nil {
		return nil
	}
	for name, field := range from.byName {
		if src.private[name] {
			continue
		}
		if prior := to.byName[name]; prior != nil && prior != field {
			return fmt.Errorf("%s: exported value %s conflicts with an existing name", dst.full, name)
		}
		to.byName[name], to.byID[field.id] = field, field
	}
	for name, canonical := range from.bridgeNames {
		if !src.private[name] {
			to.bridgeNames[name] = canonical
		}
	}
	for name := range from.methodNames {
		if !src.private[name] {
			importMethodBindings(to, from, name, name)
		}
	}
	return nil
}
