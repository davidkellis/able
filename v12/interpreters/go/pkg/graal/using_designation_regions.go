package graal

import "able/interpreter-go/pkg/ast"

// designationScope is one step of the lexical `using` designations
// (§10.3.5, per scope): the parent's designations plus names, which take
// precedence over the parent's overlapping ones.
type designationScope struct {
	parent *designationScope
	names  []*ast.Identifier
}

// designationRegionOf maps every node written inside a designation region to
// the scope in effect there. Lowering consults it by node, so inference and
// emission agree wherever and in whatever order they visit the node.
var designationRegionOf = map[ast.Node]*designationScope{}

// noteDesignationRegions records the designation regions of a module and
// removes its `using` statements, which have no runtime effect. A top-level
// designation covers its whole source file; a block-level one covers the
// rest of its block, nested blocks, lambdas and spawned bodies included.
func noteDesignationRegions(module *ast.Module) {
	if module == nil || !moduleHasUsingDeclaration(module) {
		return
	}
	byFile := map[string]*designationScope{}
	body := module.Body[:0:0]
	for _, statement := range module.Body {
		decl, ok := statement.(*ast.UsingDeclaration)
		if !ok {
			body = append(body, statement)
			continue
		}
		file := sourceOrigins[decl]
		scope := byFile[file]
		if scope == nil {
			scope = &designationScope{}
			byFile[file] = scope
		}
		scope.names = append(scope.names, decl.Implementations...)
	}
	module.Body = body
	for _, statement := range module.Body {
		markDesignationRegion(statement, byFile[sourceOrigins[statement]])
	}
}

func moduleHasUsingDeclaration(module *ast.Module) bool {
	found := false
	ast.Walk(module, func(node ast.Node) bool {
		if _, ok := node.(*ast.UsingDeclaration); ok {
			found = true
		}
		return !found
	})
	return found
}

func markDesignationRegion(root ast.Node, scope *designationScope) {
	ast.Walk(root, func(node ast.Node) bool {
		block, ok := node.(*ast.BlockExpression)
		if !ok || block == nil {
			if scope != nil {
				designationRegionOf[node] = scope
			}
			return true
		}
		if scope != nil {
			designationRegionOf[block] = scope
		}
		current := scope
		body := block.Body[:0:0]
		for _, statement := range block.Body {
			if decl, ok := statement.(*ast.UsingDeclaration); ok && decl != nil {
				current = &designationScope{parent: current, names: decl.Implementations}
				continue
			}
			body = append(body, statement)
			markDesignationRegion(statement, current)
		}
		block.Body = body
		return false
	})
}

// inheritDesignationRegion keeps a lowering copy of a node in its region.
func inheritDesignationRegion(source, target ast.Node) {
	if scope := designationRegionOf[source]; scope != nil {
		designationRegionOf[target] = scope
	}
}
