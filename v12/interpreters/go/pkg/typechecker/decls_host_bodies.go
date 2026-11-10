package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

type functionBodyDeclaration struct {
	typ    FunctionType
	node   *ast.FunctionDefinition
	target ast.HostTarget // Empty for the pure Able fallback.
}

// Host bodies and their fallback describe one callable, not overloads. Keep
// the Able definition when present so semantic compilation can identify it.
func (c *declarationCollector) coalesceFunctionBody(name string, typ FunctionType, node *ast.FunctionDefinition, target ast.HostTarget) bool {
	if c.functionBodies == nil {
		c.functionBodies = make(map[string][]functionBodyDeclaration)
	}
	for _, previous := range c.functionBodies[name] {
		if !functionSignaturesEquivalent(previous.typ, typ) {
			continue
		}
		message := ""
		if previous.target == target {
			message = fmt.Sprintf("typechecker: duplicate declaration '%s' (previous declaration at %s)", name, formatNodeLocation(previous.node, c.origins))
		} else if !typesEquivalentForSignature(previous.typ, typ) || len(previous.typ.TypeParams) != len(typ.TypeParams) {
			message = fmt.Sprintf("typechecker: host body for '%s' conflicts with another body signature", name)
		}
		if message != "" {
			c.diags = append(c.diags, Diagnostic{Message: message, Node: node})
			c.duplicates[node] = struct{}{}
			return true
		}
	}
	previous := c.functionBodies[name]
	c.functionBodies[name] = append(previous, functionBodyDeclaration{typ: typ, node: node, target: target})
	for _, body := range previous {
		if !functionSignaturesEquivalent(body.typ, typ) {
			continue
		}
		if target == "" {
			existing, _ := c.env.Lookup(name)
			switch current := existing.(type) {
			case FunctionType:
				c.env.Define(name, typ)
			case FunctionOverloadType:
				for index := range current.Overloads {
					if functionSignaturesEquivalent(current.Overloads[index], typ) {
						current.Overloads[index] = typ
					}
				}
				c.env.Define(name, current)
			}
			if shouldExportTopLevel(node) {
				c.recordExport(name, node)
			}
		}
		return true
	}
	return false
}
