package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// Source nominal identities precede ambient defaults. All identities must exist
// before resolving union variants or struct fields that refer to runtime types.
func prepareModuleTypes(filename string, module *ast.Module, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, prefix string, order []*structLayout) ([]*structLayout, error) {
	if compileUnions == nil {
		compileUnions = map[string]*unionLayout{}
	}
	if unionTemplates == nil {
		unionTemplates = map[string]*unionTemplate{}
	}
	unions, err := collectUnionDeclarations(filename, module, ifaces, prefix)
	if err != nil {
		return nil, err
	}
	order = addBuiltinErrors(structs, order)
	// Retain source declaration order for deterministic diagnostics.
	for _, stmt := range module.Body {
		def, ok := stmt.(*ast.UnionDefinition)
		if !ok || len(def.GenericParams) > 0 {
			continue
		}
		if err := resolveUnionVariants(unions[def.ID.Name], structs, ifaces); err != nil {
			return nil, fmt.Errorf("%s:%d: union %s: %w", filename, lineOf(def), def.ID.Name, err)
		}
	}
	if err := noteUnionMethods(filename, module, structs, ifaces); err != nil {
		return nil, err
	}
	return order, nil
}
