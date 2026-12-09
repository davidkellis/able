//go:build js && wasm

package interpreter

import "able/interpreter-go/pkg/ast"

func (i *Interpreter) staticLiteralTypeArguments(_ ast.Node, _ int) ([]string, []ast.TypeExpression, bool) {
	return nil, nil, false
}
