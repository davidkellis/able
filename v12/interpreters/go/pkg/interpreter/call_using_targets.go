//go:build !(js && wasm)

package interpreter

import "able/interpreter-go/pkg/ast"

func (i *Interpreter) installRuntimeUsingCallTargets(check ProgramCheckResult, facts bytecodeInferenceFacts) {
	var targets map[*ast.FunctionCall]*ast.FunctionDefinition
	for _, calls := range check.Calls {
		for call, definition := range calls {
			if len(call.Using) == 0 || facts[call] == nil {
				continue
			}
			if targets == nil {
				targets = make(map[*ast.FunctionCall]*ast.FunctionDefinition)
			}
			targets[call] = definition
		}
	}
	i.bytecodeInferenceFactsMu.Lock()
	i.runtimeUsingCallTargets = targets
	i.bytecodeInferenceFactsMu.Unlock()
}

func (i *Interpreter) runtimeUsingCallTarget(call *ast.FunctionCall) *ast.FunctionDefinition {
	i.bytecodeInferenceFactsMu.RLock()
	target := i.runtimeUsingCallTargets[call]
	i.bytecodeInferenceFactsMu.RUnlock()
	return target
}
