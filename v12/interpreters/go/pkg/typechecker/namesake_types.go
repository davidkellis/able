//go:build !(js && wasm)

package typechecker

import "able/interpreter-go/pkg/ast"

// The checker tells structs apart by their packages, and unions, the kernel's
// types and those of the host by their names alone. Where a module imports one
// of these that another loaded package has a type of the same name beside, the
// methods and implementations of the imported one come first: the other's of the
// same name are left out.

// importedTypeHomes gives the package that declares each type the imports bring
// by name; "" where they bring two of one name.
func (pc *ProgramChecker) importedTypeHomes(imports []*ast.ImportStatement) map[string]string {
	homes := map[string]string{}
	note := func(symbol explicitImport) {
		found := pc.definitionOf(symbol, nil)
		export := pc.exports[found.pkg]
		if export == nil {
			return
		}
		if _, declared := export.nominals[found.symbol]; !declared {
			return
		}
		if known, taken := homes[found.symbol]; taken && known != found.pkg {
			homes[found.symbol] = ""
			return
		}
		homes[found.symbol] = found.pkg
	}
	for _, imp := range imports {
		if imp == nil {
			continue
		}
		for _, selected := range imp.Selectors {
			if selected != nil && selected.Name != nil && selected.Member == nil {
				note(explicitImport{joinImportPath(imp.PackagePath), selected.Name.Name})
			}
		}
	}
	return homes
}

func (pc *ProgramChecker) withoutNamesakes(imports []*ast.ImportStatement, impls []ImplementationSpec, methods []MethodSetSpec) ([]ImplementationSpec, []MethodSetSpec) {
	homes := pc.importedTypeHomes(imports)
	if len(homes) == 0 {
		return impls, methods
	}
	// other reports that pkg declares a type called name that is not the one
	// imported from home.
	other := func(target Type, pkg, name, home string) bool {
		if ownIdentity(target) || home == "" || pkg == "" || pkg == home || pc.exports[pkg] == nil {
			return false
		}
		_, declares := pc.exports[pkg].nominals[name]
		return declares
	}
	own := map[string]map[string]bool{} // the imported type's methods
	provided := map[[2]string]bool{}    // its interfaces
	contested := false
	for _, spec := range methods {
		name := nominalBaseName(spec.Target)
		home, imported := homes[name]
		if !imported {
			continue
		}
		if spec.Package == home {
			if own[name] == nil {
				own[name] = map[string]bool{}
			}
			for method := range spec.Methods {
				own[name][method] = true
			}
		}
		contested = contested || other(spec.Target, spec.Package, name, home)
	}
	for i := range impls {
		name := nominalBaseName(impls[i].Target)
		home, imported := homes[name]
		if !imported {
			continue
		}
		if impls[i].Package == home && impls[i].ImplName == "" {
			provided[[2]string{name, impls[i].InterfaceName}] = true
		}
		contested = contested || other(impls[i].Target, impls[i].Package, name, home)
	}
	if !contested {
		return impls, methods
	}
	keptImpls := impls[:0]
	for _, spec := range impls {
		name := nominalBaseName(spec.Target)
		if home, imported := homes[name]; imported && other(spec.Target, spec.Package, name, home) && provided[[2]string{name, spec.InterfaceName}] {
			continue
		}
		keptImpls = append(keptImpls, spec)
	}
	keptMethods := methods[:0]
	for _, spec := range methods {
		name := nominalBaseName(spec.Target)
		if home, imported := homes[name]; imported && other(spec.Target, spec.Package, name, home) {
			spec = methodSetWithout(spec, own[name])
		}
		keptMethods = append(keptMethods, spec)
	}
	return keptImpls, keptMethods
}

func methodSetWithout(spec MethodSetSpec, names map[string]bool) MethodSetSpec {
	methods, overloads := map[string]FunctionType{}, map[string][]MethodOverloadSpec{}
	for name, method := range spec.Methods {
		if !names[name] {
			methods[name] = method
		}
	}
	for name, list := range spec.Overloads {
		if !names[name] {
			overloads[name] = list
		}
	}
	spec.Methods, spec.Overloads = methods, overloads
	return spec
}
