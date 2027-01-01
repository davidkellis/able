package graal

import (
	"fmt"
	"slices"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// hoistBlockImports lowers imports written inside functions and blocks
// (spec 13.4). Each moves to the module under fresh local names, and the names
// it binds are renamed in the rest of its block, so they stay scoped to that
// block and may shadow outer names. Its implementations stay in the block too
// (importRegion). The package's method sets become visible
// to the whole package rather than the rest of the block; the checker has
// already rejected uses outside it, so this only matters when two inherent
// methods compete for one call.
func hoistBlockImports(module *ast.Module, units map[string]*pkgScope) error {
	if module == nil {
		return nil
	}
	for _, statement := range module.Body {
		markImportRegions(statement, nil)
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
		declared := map[string]bool{} // by the statements of the block so far
		for index := 0; index < len(block.Body); index++ {
			imp, ok := block.Body[index].(*ast.ImportStatement)
			if !ok || imp == nil {
				noteBlockDeclaration(declared, block.Body[index])
				continue
			}
			region := blockImportRegions[imp]
			wildcard := imp.IsWildcard
			if wildcard {
				var err error
				imp, err = blockWildcardSelectors(imp, block.Body[index+1:], units)
				if err != nil {
					return err
				}
				imp.Selectors = slices.DeleteFunc(imp.Selectors, func(selector *ast.ImportSelector) bool {
					return declared[selector.Name.Name] // the block's own names win
				})
			}
			count++
			hoisted, renames := blockImportHoist(imp, count)
			if wildcard && len(imp.Selectors) == 0 {
				renames = nil // retain method-set visibility without binding the package name
			}
			blockImportRegions[hoisted] = region
			module.Imports = append(module.Imports, hoisted)
			if wildcard {
				renameUntilSelected(block.Body[index+1:], renames)
			}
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

func noteBlockDeclaration(declared map[string]bool, statement ast.Statement) {
	switch n := statement.(type) {
	case *ast.FunctionDefinition:
		if n.ID != nil {
			declared[n.ID.Name] = true
		}
	case *ast.AssignmentExpression:
		if n.Operator == ast.AssignmentDeclare {
			for _, name := range ast.PatternNames(n.Left) {
				declared[name.Name] = true
			}
		}
	}
}

// renameUntilSelected renames the names of a wildcard import that a later
// import of the block brings by name, up to that import (spec 13.4), and takes
// them out of renames.
func renameUntilSelected(rest []ast.Statement, renames map[string]string) {
	for index, statement := range rest {
		later, ok := statement.(*ast.ImportStatement)
		if !ok || later == nil {
			continue
		}
		for _, name := range ast.SelectedNames(later) {
			if renamed, ok := renames[name]; ok {
				renameBlockNames(rest[:index], map[string]string{name: renamed})
				delete(renames, name)
			}
		}
	}
}

// Expand only referenced public names; unused exports need no fresh bindings.
func blockWildcardSelectors(imp *ast.ImportStatement, rest []ast.Statement, units map[string]*pkgScope) (*ast.ImportStatement, error) {
	name := joinPath(imp.PackagePath)
	scope := units[name]
	if scope == nil {
		return nil, fmt.Errorf("wildcard import inside a function or block: package %s is not loaded", name)
	}
	used := map[string]bool{}
	rewriteBlockNames(rest, func(name string) string {
		used[name] = true
		return name
	})
	selectors := []*ast.ImportSelector{}
	for _, name := range blockImportNames(scope) {
		if used[name] {
			selectors = append(selectors, ast.NewImportSelector(ast.ID(name), nil))
		}
	}
	return ast.NewImportStatement(imp.PackagePath, false, selectors, nil), nil
}

// blockImportNames lists what a wildcard import of a compiled package brings.
func blockImportNames(scope *pkgScope) []string {
	scope = publicPackageScope(scope)
	var names []string
	for _, name := range sortedKeys(publicNames(scope)) {
		if !scope.private[name] && publicMeaning(scope, name) != nil {
			names = append(names, name)
		}
	}
	return names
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
	rewriteBlockNames(statements, func(name string) string {
		if renamed, ok := renames[name]; ok {
			return renamed
		}
		return name
	})
}

// Share reference selection between wildcard discovery and import renaming.
func rewriteBlockNames(statements []ast.Statement, rename func(string) string) {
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
				if n.Name != nil && n.IsShorthand && n.Value == nil {
					if renamed := rename(n.Name.Name); renamed != n.Name.Name {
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
				if member, ok := n.Member.(*ast.Identifier); ok {
					skip[member] = true
					if callees[n] && n.FreeName == "" {
						// A method of the receiver keeps its name; only a function
						// found through the receiver has the import's.
						if renamed := rename(member.Name); renamed != member.Name {
							n.FreeName = renamed
						}
					}
				}
			case *ast.Identifier:
				if skip[n] {
					break
				}
				// A qualified type name (`lib.Point`) refers to the package alias.
				if dot := strings.IndexByte(n.Name, '.'); dot > 0 {
					n.Name = rename(n.Name[:dot]) + n.Name[dot:]
				} else {
					n.Name = rename(n.Name)
				}
			}
			return true
		})
	}
}
