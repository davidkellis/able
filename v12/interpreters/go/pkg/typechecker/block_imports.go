package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// blockImportFrame tracks what imports inside one block added to the
// checker's implementation and method-set pools.
type blockImportFrame struct {
	impls   map[*ast.ImplementationDefinition]struct{}
	methods map[*ast.MethodsDefinition]struct{}
	// designations in effect when the block began; restored when it ends.
	designations *designationSet
	// names the block's imports bound; types among them resolve in annotations.
	names []*Environment
}

func (c *Checker) pushBlockImportFrame() {
	c.blockImports = append(c.blockImports, blockImportFrame{designations: c.designations})
}

// popBlockImportFrame removes everything the block's imports contributed.
func (c *Checker) popBlockImportFrame() {
	if len(c.blockImports) == 0 {
		return
	}
	frame := c.blockImports[len(c.blockImports)-1]
	c.blockImports = c.blockImports[:len(c.blockImports)-1]
	c.designations = frame.designations
	if len(frame.impls) > 0 {
		kept := c.implementations[:0]
		for _, impl := range c.implementations {
			if _, added := frame.impls[impl.Definition]; !added {
				kept = append(kept, impl)
			}
		}
		c.implementations = kept
		c.constraintProofs = nil // proved with the block's implementations
	}
	if len(frame.methods) > 0 {
		kept := c.methodSets[:0]
		for _, spec := range c.methodSets {
			if _, added := frame.methods[spec.Definition]; !added {
				kept = append(kept, spec)
			}
		}
		c.methodSets = kept
	}
}

// checkBlockImport binds a function- or block-scoped import (§13.4). Its
// names go into the block's environment; its package's method sets and impls
// are visible until the block ends.
func (c *Checker) checkBlockImport(env *Environment, imp *ast.ImportStatement) []Diagnostic {
	if imp == nil {
		return nil
	}
	if c.importBinder == nil {
		return []Diagnostic{{
			Message: fmt.Sprintf("typechecker: cannot resolve import '%s' outside a program check", joinImportPath(imp.PackagePath)),
			Node:    imp,
		}}
	}
	bound := NewEnvironment(nil)
	impls, methods, diags := c.importBinder(bound, imp)
	bound.ForEach(func(name string, typ Type) {
		env.Define(name, typ)
		if bound.isTypeNamespace(name) {
			env.typeNamespaces[name] = true
		}
	})
	if len(c.blockImports) == 0 {
		c.pushBlockImportFrame()
	}
	frame := &c.blockImports[len(c.blockImports)-1]
	frame.names = append(frame.names, bound)
	existingImpls := make(map[*ast.ImplementationDefinition]struct{}, len(c.implementations))
	for _, impl := range c.implementations {
		existingImpls[impl.Definition] = struct{}{}
	}
	for _, impl := range impls {
		if impl.Definition == nil {
			continue
		}
		if _, exists := existingImpls[impl.Definition]; exists {
			continue
		}
		existingImpls[impl.Definition] = struct{}{}
		if frame.impls == nil {
			frame.impls = make(map[*ast.ImplementationDefinition]struct{})
		}
		frame.impls[impl.Definition] = struct{}{}
		c.implementations = append(c.implementations, impl)
	}
	if len(frame.impls) > 0 {
		c.constraintProofs = nil // more implementations are in scope now
	}
	existingMethods := make(map[*ast.MethodsDefinition]struct{}, len(c.methodSets))
	for _, spec := range c.methodSets {
		existingMethods[spec.Definition] = struct{}{}
	}
	for _, spec := range methods {
		if spec.Definition == nil {
			continue
		}
		if _, exists := existingMethods[spec.Definition]; exists {
			continue
		}
		existingMethods[spec.Definition] = struct{}{}
		if frame.methods == nil {
			frame.methods = make(map[*ast.MethodsDefinition]struct{})
		}
		frame.methods[spec.Definition] = struct{}{}
		c.methodSets = append(c.methodSets, spec)
	}
	return diags
}
