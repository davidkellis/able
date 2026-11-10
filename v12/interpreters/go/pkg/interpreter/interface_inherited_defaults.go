package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// Resolve the declaration that owns a default, retaining its lexical scope and
// generic parameters. A redeclared requirement shadows the inherited default.
func (i *Interpreter) interfaceDefaultDeclaration(def *runtime.InterfaceDefinitionValue, name string, active map[string]bool) (*runtime.InterfaceDefinitionValue, *ast.FunctionSignature) {
	if def == nil || def.Node == nil {
		return nil, nil
	}
	identity := interfaceDefinitionIdentity(def)
	if active[identity] {
		return nil, nil
	}
	active[identity] = true
	defer delete(active, identity)
	for _, signature := range def.Node.Signatures {
		if signature != nil && signature.Name != nil && signature.Name.Name == name {
			if signature.DefaultImpl != nil {
				return def, signature
			}
			return nil, nil
		}
	}
	for _, expression := range i.boundInterfaceBases(def, nil, nil) {
		base, ok := parseTypeExpression(expression)
		if !ok {
			continue
		}
		owner, signature := i.interfaceDefaultDeclaration(i.interfaces[i.canonicalInterfaceName(base.name)], name, active)
		if signature != nil {
			return owner, signature
		}
	}
	return nil, nil
}

func (i *Interpreter) boundInterfaceHierarchy(name string, self ast.TypeExpression, args []ast.TypeExpression, views map[string][]ast.TypeExpression) {
	name = i.canonicalInterfaceName(name)
	if _, seen := views[name]; seen {
		return
	}
	views[name] = args
	for _, expression := range i.boundInterfaceBases(i.interfaces[name], self, args) {
		base, ok := parseTypeExpression(expression)
		if ok {
			i.boundInterfaceHierarchy(base.name, self, base.typeArgs, views)
		}
	}
}
