package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func (i *Interpreter) qualifiedInterfaceSignature(def *runtime.InterfaceDefinitionValue, name string, visited map[string]bool) *ast.FunctionSignature {
	if def == nil || def.Node == nil {
		return nil
	}
	identity := interfaceDefinitionIdentity(def)
	if visited[identity] {
		return nil
	}
	visited[identity] = true
	for _, signature := range def.Node.Signatures {
		if signature != nil && signature.Name != nil && signature.Name.Name == name {
			return signature
		}
	}
	for _, expr := range def.Node.BaseInterfaces {
		if base, ok := parseTypeExpression(expr); ok {
			if signature := i.qualifiedInterfaceSignature(i.interfaces[i.canonicalInterfaceName(base.name)], name, visited); signature != nil {
				return signature
			}
		}
	}
	return nil
}
