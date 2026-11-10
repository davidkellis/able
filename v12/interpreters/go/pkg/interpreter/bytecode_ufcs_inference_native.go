//go:build !(js && wasm)

package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

func bytecodeInferenceIsCallable(inferred bytecodeInferenceFacts, node ast.Node) bool {
	switch inferred[node].(type) {
	case typechecker.FunctionType, typechecker.FunctionOverloadType:
		return true
	}
	return false
}
