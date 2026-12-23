package graal

import (
	"slices"

	"able/interpreter-go/pkg/ast"
)

// importRegion is the rest of a block after an import in it: the
// implementations of the imported package are in scope there only (§13.5).
// The import itself moves to the module (hoistBlockImports).
type importRegion struct {
	parent  *importRegion
	site    *globalScope // of the module, once it is linked
	imports []*pkgScope
}

// importRegionOf maps every node after a block import to its region;
// blockImportRegions maps the import, and later its hoisted form.
var importRegionOf = map[ast.Node]*importRegion{}
var blockImportRegions = map[*ast.ImportStatement]*importRegion{}

// activeImportRegion holds while code of its site is lowered. It says nothing
// while activeGlobals is another package's.
var activeImportRegion *importRegion

func resetImportRegions() {
	importRegionOf = map[ast.Node]*importRegion{}
	blockImportRegions = map[*ast.ImportStatement]*importRegion{}
	activeImportRegion = nil
}

func markImportRegions(root ast.Node, region *importRegion) {
	ast.Walk(root, func(node ast.Node) bool {
		if region != nil {
			importRegionOf[node] = region
		}
		block, ok := node.(*ast.BlockExpression)
		if !ok || block == nil {
			return true
		}
		current := region
		for _, statement := range block.Body {
			if imp, ok := statement.(*ast.ImportStatement); ok && imp != nil {
				current = &importRegion{parent: current}
				blockImportRegions[imp] = current
				continue
			}
			markImportRegions(statement, current)
		}
		return false
	})
}

// enterImportRegion makes the region of node current until the returned call.
// Synthesized nodes, which no region lists, stay in the current one.
func enterImportRegion(node ast.Node) func() {
	if len(importRegionOf) == 0 {
		return func() {}
	}
	region := importRegionOf[node]
	if region == nil || region == activeImportRegion {
		return func() {}
	}
	previous := activeImportRegion
	activeImportRegion = region
	return func() { activeImportRegion = previous }
}

// outsideImportRegions leaves the current region: another declaration's code
// does not see the imports of the block that uses it.
func outsideImportRegions() func() {
	previous := activeImportRegion
	activeImportRegion = nil
	return func() { activeImportRegion = previous }
}

// currentImportRegion is the region in effect for the active package.
func currentImportRegion() *importRegion {
	if activeImportRegion != nil && activeImportRegion.site == activeGlobals {
		return activeImportRegion
	}
	return nil
}

func (region *importRegion) seesImplementation(site *globalScope, definition *ast.ImplementationDefinition, contract *pkgScope) bool {
	for current := region; current != nil; current = current.parent {
		query := &exposureQuery{site: site, definition: definition, seen: map[*pkgScope]bool{}}
		if slices.ContainsFunc(current.imports, query.exposedBy) ||
			homeImplementation(site.home, definition) && dependsOnInterface(current.imports, nil, contract) {
			return true
		}
	}
	return false
}
