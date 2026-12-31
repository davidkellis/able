package derive

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// ExpandPackage resolves derives through the same package-level declaration
// scope as ordinary implementations, including qualified and selective imports.
func ExpandPackage(module *ast.Module, packages map[string]*ast.Module, origins map[ast.Node]string) error {
	if module == nil {
		return nil
	}
	kernelNames := map[string]bool{}
	if owner := packages["able.kernel"]; owner != nil {
		addSingletonImplementations(module, origins, kernelNames, owner == module)
		if owner != module && expandRangeTargets(module, moduleScope(module, packageLookup{packages: packages}.importScope(module)), packages, origins) {
			module.Imports = append(module.Imports, integerRangeImport())
		}
	}
	if len(kernelNames) == 0 && !hasDerives(module) && len(moduleRules(module)) == 0 {
		return nil
	}
	constructors := map[*ast.StructDefinition]string{}
	var imports []*ast.ImportStatement
	constructor := func(declaration *ast.StructDefinition) string {
		if name := constructors[declaration]; name != "" {
			return name
		}
		for owner, candidate := range packages {
			if candidate == nil || candidate == module || declaration.IsPrivate {
				continue
			}
			for _, statement := range candidate.Body {
				if statement != declaration {
					continue
				}
				name := fmt.Sprintf("$deriveConstructor%d", len(imports))
				constructors[declaration] = name
				var path []*ast.Identifier
				for _, part := range strings.Split(owner, ".") {
					path = append(path, ast.ID(part))
				}
				selector := ast.NewImportSelector(declaration.ID, ast.ID(name))
				imports = append(imports, ast.NewImportStatement(path, false, []*ast.ImportSelector{selector}, nil))
				return name
			}
		}
		return ""
	}
	lookup := packageLookup{packages: packages}
	kernel := func(name string) (ast.Statement, Lookup) {
		return lookup.exported(packages["able.kernel"], name, map[lookupKey]bool{})
	}
	set := newPackageSet(module, packages)
	if err := expand(set, lookup.importScope(module), kernel, origins, constructor, kernelNames); err != nil {
		return err
	}
	module.Imports = append(module.Imports, imports...)
	return nil
}

type packageLookup struct {
	packages map[string]*ast.Module
}

func (lookup packageLookup) importScope(module *ast.Module) Lookup {
	return func(name string) (ast.Statement, Lookup) {
		return lookup.imported(module, name, map[lookupKey]bool{})
	}
}

type lookupKey struct {
	module *ast.Module
	name   string
	export bool
}

func (lookup packageLookup) exported(module *ast.Module, name string, visiting map[lookupKey]bool) (ast.Statement, Lookup) {
	if module == nil {
		return nil, nil
	}
	key := lookupKey{module: module, name: name, export: true}
	if visiting[key] {
		return nil, nil
	}
	visiting[key] = true
	defer delete(visiting, key)
	for _, stmt := range module.Body {
		id, private := typeDeclaration(stmt)
		if id != nil && id.Name == name {
			if private {
				return nil, nil
			}
			return stmt, moduleScope(module, lookup.importScope(module))
		}
	}
	for _, export := range module.Exports {
		if export == nil {
			continue
		}
		if export.IsWildcard {
			other := lookup.packages[pathName(export.PackagePath)]
			if statement, scope := lookup.exported(other, name, visiting); statement != nil {
				return statement, scope
			}
		} else if export.Name != nil && export.Name.Name == name {
			return lookup.imported(module, name, visiting)
		}
	}
	return nil, nil
}

func (lookup packageLookup) imported(module *ast.Module, name string, visiting map[lookupKey]bool) (ast.Statement, Lookup) {
	if module == nil {
		return nil, nil
	}
	key := lookupKey{module: module, name: name}
	if visiting[key] {
		return nil, nil
	}
	visiting[key] = true
	defer delete(visiting, key)
	for _, imp := range module.Imports {
		if imp == nil || len(imp.PackagePath) == 0 {
			continue
		}
		pkg := lookup.packages[pathName(imp.PackagePath)]
		qualifier := imp.PackagePath[len(imp.PackagePath)-1].Name
		if imp.Alias != nil {
			qualifier = imp.Alias.Name
		}
		if member, qualified := strings.CutPrefix(name, qualifier+"."); qualified {
			if stmt, scope := lookup.exported(pkg, member, visiting); stmt != nil {
				return stmt, scope
			}
		}
		if imp.IsWildcard {
			if stmt, scope := lookup.exported(pkg, name, visiting); stmt != nil {
				return stmt, scope
			}
		}
		for _, selector := range imp.Selectors {
			if selector == nil || selector.Name == nil {
				continue
			}
			local := selector.Name
			if selector.Alias != nil {
				local = selector.Alias
			}
			if local.Name == name {
				return lookup.exported(pkg, selector.Name.Name, visiting)
			}
		}
	}
	return nil, nil
}

func pathName(path []*ast.Identifier) string {
	parts := make([]string, len(path))
	for index, id := range path {
		parts[index] = id.Name
	}
	return strings.Join(parts, ".")
}
