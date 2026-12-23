//go:build !(js && wasm)

package typechecker

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
)

// fieldMethodDiagnostics reports the inherent methods of mod that are named
// like a field of their struct (§9.4), whichever package declares the struct.
// Functions without a receiver are reached through the type's name only, so
// they do not conflict. It runs once mod's own exports are recorded.
func (pc *ProgramChecker) fieldMethodDiagnostics(mod *driver.Module, checker *Checker) []Diagnostic {
	var diags []Diagnostic
	for _, set := range checker.methodSets {
		if set.Definition == nil || set.Package != "" {
			continue
		}
		owner, definition := pc.structNamed(mod.AST, mod.Package, set.Definition.TargetType, 0)
		if definition == nil {
			continue
		}
		fields := map[string]*ast.StructFieldDefinition{}
		for _, field := range definition.Fields {
			if field != nil && field.Name != nil {
				fields[field.Name.Name] = field
			}
		}
		overloads := map[string]int{}
		for _, fn := range set.Definition.Definitions {
			if fn == nil || fn.ID == nil {
				continue
			}
			name := fn.ID.Name
			overload := set.Overloads[name][overloads[name]]
			overloads[name]++
			if fields[name] == nil || overload.TypeQualified {
				continue
			}
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: method '%s' has the name of a field of struct '%s' (declared at %s); rename one of them (spec 9.4)",
					name, definition.ID.Name, formatNodeLocation(fields[name], pc.exports[owner].origins)),
				Node: fn,
			})
		}
	}
	return diags
}

// structNamed finds the struct a type written in module denotes, through
// imports, re-exports and aliases, and the package that declares it.
func (pc *ProgramChecker) structNamed(module *ast.Module, pkg string, expr ast.TypeExpression, depth int) (string, *ast.StructDefinition) {
	if generic, ok := expr.(*ast.GenericTypeExpression); ok && generic != nil {
		return pc.structNamed(module, pkg, generic.Base, depth)
	}
	simple, ok := expr.(*ast.SimpleTypeExpression)
	if !ok || simple == nil || simple.Name == nil || module == nil || depth > 64 {
		return "", nil
	}
	written := explicitImport{pkg, simple.Name.Name}
	candidates := []explicitImport{written}
	if dot := strings.LastIndex(written.symbol, "."); dot > 0 {
		candidates = []explicitImport{{importedPackage(module, written.symbol[:dot]), written.symbol[dot+1:]}}
	} else {
		candidates = append(candidates, pc.importedSource(module, written), explicitImport{kernelPackageName, written.symbol}, explicitImport{stringPackageName, written.symbol})
	}
	for _, candidate := range candidates {
		source := pc.definitionOf(candidate, nil)
		export := pc.exports[source.pkg]
		if export == nil || export.module == nil {
			continue
		}
		for _, stmt := range export.module.Body {
			if declaredName(stmt) != source.symbol {
				continue
			}
			switch def := stmt.(type) {
			case *ast.StructDefinition:
				return source.pkg, def
			case *ast.TypeAliasDefinition:
				return pc.structNamed(export.module, source.pkg, def.TargetType, depth+1)
			case *ast.UnionDefinition, *ast.InterfaceDefinition:
				return "", nil
			}
		}
	}
	return "", nil
}

// importedPackage is the package a module's import binds to a name.
func importedPackage(module *ast.Module, name string) string {
	for _, imp := range module.Imports {
		if imp == nil || imp.IsWildcard || len(imp.Selectors) != 0 {
			continue
		}
		bound := lastImportSegment(imp.PackagePath)
		if imp.Alias != nil && imp.Alias.Name != "" {
			bound = imp.Alias.Name
		}
		if bound == name {
			return joinImportPath(imp.PackagePath)
		}
	}
	return ""
}
