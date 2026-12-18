package interpreter

import (
	"sync"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// `fn #name(p)` means `fn name(self: Self, p)` (spec 7.6.2), so its body may
// name the receiver as self. Such a method keeps its receiver in the call
// environment: it runs without a slot frame, and each call binds self there.

var shorthandSelfUses sync.Map // *ast.FunctionDefinition -> bool

// shorthandMethodUsesSelf reports a `fn #` method whose body names self.
// A nested binding of the same name only shadows the one bound here.
func shorthandMethodUsesSelf(def *ast.FunctionDefinition) bool {
	if def == nil || !def.IsMethodShorthand || def.Body == nil {
		return false
	}
	if cached, ok := shorthandSelfUses.Load(def); ok {
		return cached.(bool)
	}
	uses := false
	ast.Walk(def.Body, func(node ast.Node) bool {
		if id, ok := node.(*ast.Identifier); ok && id != nil && id.Name == "self" {
			uses = true
		}
		return !uses
	})
	shorthandSelfUses.Store(def, uses)
	return uses
}

// bindShorthandSelf binds self in the call environment of a `fn #` method
// whose body names it.
func bindShorthandSelf(env *runtime.Environment, def *ast.FunctionDefinition, receiver runtime.Value) {
	if env == nil || receiver == nil || !shorthandMethodUsesSelf(def) {
		return
	}
	env.Define("self", receiver)
}
