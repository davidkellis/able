//go:build !(js && wasm)

package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
)

func (pc *ProgramChecker) collectAliasDuplicateDiagnostics(mod *driver.Module, seen map[string]aliasDeclInfo) []ModuleDiagnostic {
	if mod == nil || mod.AST == nil || len(mod.AST.Body) == 0 || seen == nil {
		return nil
	}
	var diags []ModuleDiagnostic
	for _, stmt := range mod.AST.Body {
		def, ok := stmt.(*ast.TypeAliasDefinition)
		if !ok || def == nil || def.ID == nil || def.ID.Name == "" {
			continue
		}
		name := def.ID.Name
		key := name
		if mod.Package != "" {
			key = mod.Package + "::" + name
		}
		var origin string
		if mod.NodeOrigins != nil {
			if path, ok := mod.NodeOrigins[def]; ok {
				origin = path
			}
		}
		if prev, ok := seen[key]; ok {
			if prev.path != "" && origin != "" && prev.path == origin {
				continue
			}
			location := formatNodeLocation(prev.node, prev.origins)
			msg := fmt.Sprintf("typechecker: duplicate declaration '%s' (previous declaration at %s)", name, location)
			diags = append(diags, ModuleDiagnostic{
				Package:    mod.Package,
				Files:      mod.Files,
				Diagnostic: Diagnostic{Message: msg, Node: def},
				Source:     pc.hintForNode(mod, def),
			})
			continue
		}
		seen[key] = aliasDeclInfo{node: def, origins: mod.NodeOrigins, path: origin}
	}
	return diags
}
