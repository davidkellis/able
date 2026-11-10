//go:build !(js && wasm)

package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// Extern registration precedes module evaluation, so target selection does not
// depend on whether the fallback appears before or after the host body.
func (i *Interpreter) matchingGoExtern(fallback *ast.FunctionDefinition, env *runtime.Environment) *ast.ExternFunctionBody {
	packageName := i.currentPackage
	if packageName == "" {
		packageName = "<root>"
	}
	i.externHostMu.Lock()
	defer i.externHostMu.Unlock()
	pack := i.externHostPackages[packageName]
	if pack == nil || pack.targets[ast.HostTargetGo] == nil {
		return nil
	}
	state := pack.targets[ast.HostTargetGo]
	index, found := state.externByID[fallback.ID.Name]
	if !found {
		return nil
	}
	external := state.externs[index]
	if len(external.Signature.Params) != len(fallback.Params) || len(external.Signature.GenericParams) != len(fallback.GenericParams) {
		return nil
	}
	for index, param := range fallback.Params {
		left := canonicalizeTypeExpression(param.ParamType, env, i.typeAliases)
		right := canonicalizeTypeExpression(external.Signature.Params[index].ParamType, env, i.typeAliases)
		if !typeExpressionsEqual(left, right) {
			return nil
		}
	}
	return external
}
