package graal

import "able/interpreter-go/pkg/ast"

// designationScope is one step of the lexical `using` designations
// (§10.3.5, per scope): the parent's designations plus names, which take
// precedence over the parent's overlapping ones.
type designationScope struct {
	parent *designationScope
	names  []*ast.Identifier
	// call marks the `using` clause of one call: what its implementations
	// require themselves comes from the designations around the call.
	call bool
}

// designationRegionOf maps every node written inside a designation region to
// the scope in effect there. Lowering consults it by node, so inference and
// emission agree wherever and in whatever order they visit the node.
var designationRegionOf = map[ast.Node]*designationScope{}

// noteDesignationRegions records the designation regions of a module and
// removes its `using` statements, which have no runtime effect. A top-level
// designation covers its whole source file; a block-level one covers the
// rest of its block, nested blocks, lambdas and spawned bodies included.
// It returns the scopes, to be checked once the implementations are known.
func noteDesignationRegions(module *ast.Module) []*designationScope {
	if module == nil || !moduleHasUsingDeclaration(module) {
		return nil
	}
	var scopes []*designationScope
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
			scopes = append(scopes, scope)
		}
		scope.names = append(scope.names, decl.Implementations...)
	}
	module.Body = body
	for _, statement := range module.Body {
		scopes = append(scopes, markDesignationRegion(statement, byFile[sourceOrigins[statement]])...)
	}
	return scopes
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

func markDesignationRegion(root ast.Node, scope *designationScope) []*designationScope {
	var scopes []*designationScope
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
				scopes = append(scopes, current)
				continue
			}
			body = append(body, statement)
			scopes = append(scopes, markDesignationRegion(statement, current)...)
		}
		block.Body = body
		return false
	})
	return scopes
}

// inheritDesignationRegion keeps a lowering copy of a node in its regions.
func inheritDesignationRegion(source, target ast.Node) {
	if region := importRegionOf[source]; region != nil {
		importRegionOf[target] = region
	}
	if scope := designationRegionOf[source]; scope != nil {
		designationRegionOf[target] = scope
	}
}
