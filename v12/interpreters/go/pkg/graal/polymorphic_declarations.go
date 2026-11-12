package graal

import "able/interpreter-go/pkg/ast"

type polymorphicDeclaration struct {
	key, origin, method string
	ordinal             int
	node                ast.Node
}

// Dynamic replacement stores each method name separately. Locate a closure
// within its original method, then count overload declarations in that group.
// Grouping changes neither the user's parameter list nor lexical bindings.
func polymorphicDeclarations(scope *pkgScope) []polymorphicDeclaration {
	var result []polymorphicDeclaration
	counts := map[string]int{}
	add := func(key, origin, method string, node ast.Node) {
		group := key + "\x00" + origin + "\x00" + method
		result = append(result, polymorphicDeclaration{key: key, origin: origin, method: method, ordinal: counts[group], node: node})
		counts[group]++
	}
	for _, root := range scope.ast.Body {
		key := dynamicDeclarationKey(root)
		if methods, ok := root.(*ast.MethodsDefinition); ok {
			for _, fn := range methods.Definitions {
				origin := polymorphicDeclarationOrigin(scope, root)
				file := sourceFile(root, scope.full)
				if context := dynamicDeclarationContext; context != nil && (file == context.file || sourceOrigins[root] == context.file) {
					if retained := context.origins[key+":"+fn.ID.Name]; retained != "" {
						origin = retained
					}
				}
				add(key, origin, fn.ID.Name, fn)
			}
		} else {
			add(key, polymorphicDeclarationOrigin(scope, root), "", root)
		}
	}
	return result
}
