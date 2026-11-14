package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// hoistBlockImports lowers imports written inside functions and blocks
// (spec 13.4). Each moves to the module under fresh local names, and the names
// it binds are renamed in the rest of its block, so they stay scoped to that
// block and may shadow outer names. The package's method sets become visible
// to the whole package rather than the rest of the block; the checker has
// already rejected uses outside it, so this only matters when two inherent
// methods compete for one call.
func hoistBlockImports(module *ast.Module) error {
	if module == nil {
		return nil
	}
	var blocks []*ast.BlockExpression
	ast.Walk(module, func(node ast.Node) bool {
		if block, ok := node.(*ast.BlockExpression); ok && block != nil {
			blocks = append(blocks, block)
		}
		return true
	})
	// Inner blocks first: a nested import of the same name shadows the outer
	// one, so its uses must be renamed before the outer renaming runs.
	count := 0
	for i := len(blocks) - 1; i >= 0; i-- {
		block := blocks[i]
		for index := 0; index < len(block.Body); index++ {
			imp, ok := block.Body[index].(*ast.ImportStatement)
			if !ok || imp == nil {
				continue
			}
			if imp.IsWildcard {
				return fmt.Errorf("a wildcard import inside a function or block is not supported yet")
			}
			count++
			hoisted, renames := blockImportHoist(imp, count)
			module.Imports = append(module.Imports, hoisted)
			renameBlockNames(block.Body[index+1:], renames)
			if index == len(block.Body)-1 {
				block.Body[index] = ast.ID("void") // the block's value stays void
			} else {
				block.Body = append(block.Body[:index], block.Body[index+1:]...)
				index--
			}
		}
	}
	return nil
}

// blockImportHoist gives every name the import binds a fresh module-level name.
func blockImportHoist(imp *ast.ImportStatement, count int) (*ast.ImportStatement, map[string]string) {
	renames := map[string]string{}
	fresh := func(name string) string {
		renamed := fmt.Sprintf("$import_%d_%s", count, name)
		renames[name] = renamed
		return renamed
	}
	if len(imp.Selectors) == 0 {
		local := imp.PackagePath[len(imp.PackagePath)-1].Name
		if imp.Alias != nil {
			local = imp.Alias.Name
		}
		return ast.NewImportStatement(imp.PackagePath, false, nil, ast.ID(fresh(local))), renames
	}
	selectors := make([]*ast.ImportSelector, 0, len(imp.Selectors))
	for _, selector := range imp.Selectors {
		if selector == nil || selector.Name == nil {
			continue
		}
		local := selector.Name.Name
		if selector.Alias != nil {
			local = selector.Alias.Name
		}
		selectors = append(selectors, ast.NewImportSelector(selector.Name, ast.ID(fresh(local))))
	}
	return ast.NewImportStatement(imp.PackagePath, false, selectors, nil), renames
}

// renameBlockNames renames references to imported names in the statements
// that follow a block import. Field names, labels and member names that are
// not called are not references to the import.
func renameBlockNames(statements []ast.Statement, renames map[string]string) {
	if len(renames) == 0 {
		return
	}
	skip := map[*ast.Identifier]bool{}
	callees := map[ast.Node]bool{}
	for _, statement := range statements {
		ast.Walk(statement, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.FunctionCall:
				if n.Callee != nil {
					callees[n.Callee] = true
				}
			case *ast.StructFieldInitializer:
				if n.Name != nil && n.IsShorthand {
					if renamed, ok := renames[n.Name.Name]; ok {
						// `Widget { value }` reads the variable `value`.
						n.Value, n.IsShorthand = ast.ID(renamed), false
					}
				}
				skip[n.Name] = true
			case *ast.StructPatternField:
				if id, ok := n.Pattern.(*ast.Identifier); ok && id == n.FieldName {
					n.Pattern = ast.ID(id.Name) // a distinct binding the renamer may change
				}
				skip[n.FieldName] = true
			case *ast.ImportStatement:
				return false // a later import names its own package and selectors
			case *ast.BreakStatement:
				skip[n.Label] = true
			case *ast.ContinueStatement:
				skip[n.Label] = true
			case *ast.BreakpointExpression:
				skip[n.Label] = true
			}
			return true
		})
	}
	for _, statement := range statements {
		ast.Walk(statement, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.ImportStatement:
				return false
			case *ast.MemberAccessExpression:
				if member, ok := n.Member.(*ast.Identifier); ok && !callees[n] {
					skip[member] = true // a field, not a function found through the receiver
				}
			case *ast.Identifier:
				if renamed, ok := renames[n.Name]; ok && !skip[n] {
					n.Name = renamed
				}
			}
			return true
		})
	}
}
