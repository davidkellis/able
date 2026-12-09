package interpreter

import (
	"sync"

	"able/interpreter-go/pkg/ast"
)

// designationScope is one step of the lexical `using` designations
// (§10.3.5, per scope): the designations of parent plus names, which hide
// the parent's overlapping ones. Scopes are static facts about the source.
type designationScope struct {
	parent *designationScope
	names  []*ast.Identifier
}

// designationRegions maps every node written inside a designation region to
// the scope in effect there.
type designationRegions map[ast.Node]*designationScope

var designationRegionCache sync.Map // *ast.Module -> designationRegions (nil when none)

// moduleDesignationRegions computes the designation regions of a module once
// per AST. A top-level designation covers its whole file (by node origin); a
// block-level one covers the rest of its block, including nested blocks.
func moduleDesignationRegions(module *ast.Module, origins map[ast.Node]string) designationRegions {
	if module == nil {
		return nil
	}
	if cached, ok := designationRegionCache.Load(module); ok {
		return cached.(designationRegions)
	}
	var regions designationRegions
	if moduleHasUsingDeclaration(module) {
		regions = make(designationRegions)
		byFile := make(map[string]*designationScope)
		for _, stmt := range module.Body {
			decl, ok := stmt.(*ast.UsingDeclaration)
			if !ok || decl == nil {
				continue
			}
			file := origins[decl]
			scope := byFile[file]
			if scope == nil {
				scope = &designationScope{}
				byFile[file] = scope
			}
			scope.names = append(scope.names, decl.Implementations...)
		}
		for _, stmt := range module.Body {
			if _, ok := stmt.(*ast.UsingDeclaration); ok {
				continue
			}
			regions.mark(stmt, byFile[origins[stmt]])
		}
	}
	actual, _ := designationRegionCache.LoadOrStore(module, regions)
	return actual.(designationRegions)
}

func moduleHasUsingDeclaration(module *ast.Module) bool {
	found := false
	ast.Walk(module, func(node ast.Node) bool {
		if found {
			return false
		}
		if _, ok := node.(*ast.UsingDeclaration); ok {
			found = true
		}
		return !found
	})
	return found
}

func (r designationRegions) mark(root ast.Node, scope *designationScope) {
	ast.Walk(root, func(node ast.Node) bool {
		if block, ok := node.(*ast.BlockExpression); ok && block != nil {
			if scope != nil {
				r[block] = scope
			}
			current := scope
			for _, stmt := range block.Body {
				if decl, ok := stmt.(*ast.UsingDeclaration); ok && decl != nil {
					current = &designationScope{parent: current, names: decl.Implementations}
					continue
				}
				r.mark(stmt, current)
			}
			return false
		}
		if scope != nil {
			r[node] = scope
		}
		return true
	})
}
