//go:build !(js && wasm)

package typechecker

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// explicitImport is a name a module's selective import binds.
type explicitImport struct {
	pkg, symbol string
}

// importConflictDiagnostics reports a name that two imports, or an import and
// a declaration of the module, bind to different definitions (spec 13.4).
// Names a wildcard import brings are left out: the spec does not order them.
func (pc *ProgramChecker) importConflictDiagnostics(module *ast.Module, pkgName string) []Diagnostic {
	var diags []Diagnostic
	bound := map[string]explicitImport{}
	aliases := map[string]string{}
	conflict := func(node ast.Node, name, other string) {
		diags = append(diags, Diagnostic{
			Message: fmt.Sprintf("typechecker: '%s' is already imported from package '%s'; rename one of them (`import pkg.{name::other}`)", name, other),
			Node:    node,
		})
	}
	for _, imp := range module.Imports {
		if imp == nil || imp.IsWildcard {
			continue
		}
		pkg := joinImportPath(imp.PackagePath)
		if len(imp.Selectors) == 0 {
			alias := lastImportSegment(imp.PackagePath)
			if imp.Alias != nil && imp.Alias.Name != "" {
				alias = imp.Alias.Name
			}
			if previous, taken := aliases[alias]; taken && previous != pkg {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: '%s' already names the imported package '%s'; rename one of them (`import pkg::other`)", alias, previous),
					Node:    imp,
				})
			} else {
				aliases[alias] = pkg
			}
			continue
		}
		for _, sel := range imp.Selectors {
			if sel == nil || sel.Name == nil || sel.Member != nil {
				continue
			}
			name := sel.Name.Name
			if sel.Alias != nil && sel.Alias.Name != "" {
				name = sel.Alias.Name
			}
			next := explicitImport{pkg, sel.Name.Name}
			if previous, taken := bound[name]; taken && pc.differentDefinitions(previous, next) {
				conflict(sel, name, previous.pkg)
				continue
			}
			bound[name] = next
		}
	}
	reported := map[string]bool{}
	for _, stmt := range module.Body {
		name := declaredName(stmt)
		imported, taken := bound[name]
		if name == "" || !taken || reported[name] || !pc.differentDefinitions(imported, explicitImport{pkgName, name}) {
			continue
		}
		reported[name] = true
		conflict(stmt, name, imported.pkg)
	}
	return diags
}

// exportConflict reports a name that a package publishes with two
// definitions, at the second `export` (spec 13.4). first and second are where
// the package has them from, with their types.
func (pc *ProgramChecker) exportConflict(pkgName string, first, second explicitImport, firstType, secondType Type, node ast.Node) *Diagnostic {
	one, other := pc.definitionOf(first, nil), pc.definitionOf(second, nil)
	if one == other {
		return nil
	}
	if sameType(firstType, secondType) {
		_, firstAlias := firstType.(AliasType)
		_, secondAlias := secondType.(AliasType)
		if firstAlias || secondAlias || isNamedImplementationNamespaceType(firstType) {
			return nil // two names of one type (spec 4.7)
		}
	}
	return &Diagnostic{
		Message: fmt.Sprintf("typechecker: package '%s' exports '%s' twice, from '%s' and from '%s'; rename one of them, or export the names of '%s' singly (`import %s.{name}`, `export name`)", pkgName, second.symbol, one.pkg, other.pkg, second.pkg, second.pkg),
		Node:    node,
	}
}

// differentDefinitions reports two known symbols that are not one definition
// reached along two paths. Named implementations have their own diagnostic.
func (pc *ProgramChecker) differentDefinitions(a, b explicitImport) bool {
	first, known := pc.symbolType(a)
	if !known || isNamedImplementationNamespaceType(first) {
		return false
	}
	if second, known := pc.symbolType(b); known {
		if isNamedImplementationNamespaceType(second) {
			return false
		}
		_, firstAlias := first.(AliasType)
		_, secondAlias := second.(AliasType)
		if (firstAlias || secondAlias) && sameType(expandAliasForUnion(first), expandAliasForUnion(second)) {
			return false // two names of one type (spec 4.7)
		}
	}
	return pc.definitionOf(a, nil) != pc.definitionOf(b, nil)
}

func (pc *ProgramChecker) symbolType(sym explicitImport) (Type, bool) {
	if export := pc.exports[sym.pkg]; export != nil && export.symbols[sym.symbol] != nil {
		return export.symbols[sym.symbol], true
	}
	return pc.resolveReexportedSymbol(sym.pkg, sym.symbol)
}

// definitionOf follows re-exports to the package that declares the symbol.
func (pc *ProgramChecker) definitionOf(sym explicitImport, seen map[explicitImport]bool) explicitImport {
	if seen == nil {
		seen = map[explicitImport]bool{}
	}
	if seen[sym] {
		return sym
	}
	seen[sym] = true
	if target := reexportedSymbols[sym.pkg+"."+sym.symbol]; target != "" {
		split := strings.LastIndex(target, ".")
		return pc.definitionOf(explicitImport{target[:split], target[split+1:]}, seen)
	}
	export := pc.exports[sym.pkg]
	if export == nil || export.module == nil {
		return sym
	}
	for _, stmt := range export.module.Body {
		if declaredName(stmt) == sym.symbol {
			return sym
		}
	}
	for _, stmt := range export.module.Exports {
		if stmt == nil {
			continue
		}
		if stmt.IsWildcard {
			source := explicitImport{joinImportPath(stmt.PackagePath), sym.symbol}
			if _, ok := pc.symbolType(source); ok {
				return pc.definitionOf(source, seen)
			}
		} else if stmt.Name != nil && stmt.Name.Name == sym.symbol {
			return pc.definitionOf(pc.importedSource(export.module, sym), seen)
		}
	}
	return sym
}

// importedSource is the symbol a module's import binds to a name.
func (pc *ProgramChecker) importedSource(module *ast.Module, sym explicitImport) explicitImport {
	for _, imp := range module.Imports {
		if imp == nil {
			continue
		}
		pkg := joinImportPath(imp.PackagePath)
		for _, sel := range imp.Selectors {
			if sel == nil || sel.Name == nil {
				continue
			}
			if sel.Alias != nil && sel.Alias.Name == sym.symbol || sel.Alias == nil && sel.Name.Name == sym.symbol {
				return explicitImport{pkg, sel.Name.Name}
			}
		}
	}
	for _, imp := range module.Imports {
		if imp != nil && imp.IsWildcard {
			source := explicitImport{joinImportPath(imp.PackagePath), sym.symbol}
			if _, ok := pc.symbolType(source); ok {
				return source
			}
		}
	}
	return sym
}

// declaredName is the name a top-level definition binds.
func declaredName(stmt ast.Statement) string {
	var id *ast.Identifier
	switch def := stmt.(type) {
	case *ast.StructDefinition:
		id = def.ID
	case *ast.UnionDefinition:
		id = def.ID
	case *ast.InterfaceDefinition:
		id = def.ID
	case *ast.TypeAliasDefinition:
		id = def.ID
	case *ast.FunctionDefinition:
		id = def.ID
	case *ast.ExternFunctionBody:
		if def.Signature != nil {
			id = def.Signature.ID
		}
	}
	if id == nil {
		return ""
	}
	return id.Name
}
