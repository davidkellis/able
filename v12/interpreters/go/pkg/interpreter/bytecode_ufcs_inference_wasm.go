//go:build js && wasm

package interpreter

import "able/interpreter-go/pkg/ast"

func bytecodeInferenceIsCallable(_ bytecodeInferenceFacts, _ ast.Node) bool { return false }
