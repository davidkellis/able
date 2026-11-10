package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// The ordinary method pool reads lexical bindings from Environment. A flat
// frame cannot hide a binding that is also used through dot syntax.
func bytecodeLexicalMemberNames(def *ast.FunctionDefinition, env *runtime.Environment, inferred bytecodeInferenceFacts) map[string]bool {
	bindings := make(map[string]int)
	callables := make(map[string]bool)
	markCallable := func(target ast.AssignmentTarget) {
		if pattern, ok := target.(ast.Pattern); ok {
			names := make(map[string]int)
			collectScopedPatternBindings(pattern, names)
			for name := range names {
				callables[name] = true
			}
		}
	}
	ast.Walk(def, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FunctionParameter:
			collectScopedPatternBindings(n.Name, bindings)
			if _, ok := n.ParamType.(*ast.FunctionTypeExpression); ok {
				if id, ok := n.Name.(*ast.Identifier); ok {
					callables[id.Name] = true
				}
			}
		case *ast.AssignmentExpression:
			if pattern, ok := n.Left.(ast.Pattern); ok {
				collectScopedPatternBindings(pattern, bindings)
			}
			if bytecodeInferenceIsCallable(inferred, n.Right) {
				markCallable(n.Left)
			}
			if typed, ok := n.Left.(*ast.TypedPattern); ok {
				if _, ok := typed.TypeAnnotation.(*ast.FunctionTypeExpression); ok {
					markCallable(n.Left)
				}
			}
			if id, ok := n.Left.(*ast.Identifier); ok {
				switch right := n.Right.(type) {
				case *ast.LambdaExpression:
					callables[id.Name] = true
				case *ast.Identifier:
					if callables[right.Name] {
						callables[id.Name] = true
					}
					if env != nil {
						if value, ok := env.Lookup(right.Name); ok && isCallableRuntimeValue(value) {
							callables[id.Name] = true
						}
					}
				}
			}
		case *ast.FunctionDefinition:
			if n != def && n.ID != nil {
				bindings[n.ID.Name]++
				callables[n.ID.Name] = true
			}
		}
		return true
	})
	names := make(map[string]bool)
	ast.Walk(def.Body, func(node ast.Node) bool {
		var name string
		switch n := node.(type) {
		case *ast.MemberAccessExpression:
			name = bytecodeIdentifierMemberName(n.Member)
		case *ast.ImplicitMemberExpression:
			if n.Member != nil {
				name = n.Member.Name
			}
		}
		if name == "" {
			return true
		}
		if bindings[name] > 0 && callables[name] {
			names[name] = true
		} else if env != nil {
			// A captured alias retains the declaration's original name.
			if value, ok := env.Lookup(name); ok {
				for _, fn := range functionOverloadsView(value) {
					if declaration, ok := fn.Declaration.(*ast.FunctionDefinition); !ok || declaration.ID == nil || declaration.ID.Name != name {
						names[name] = true
					}
				}
			}
		}
		return true
	})
	return names
}

func emitLexicalMemberCall(ctx *bytecodeLoweringContext, i *Interpreter, call *ast.FunctionCall, member *ast.MemberAccessExpression) error {
	if err := emitExpression(ctx, i, member.Object); err != nil {
		return err
	}
	jump := -1
	if member.Safe {
		ctx.emit(bytecodeInstruction{op: bytecodeOpDup})
		jump = ctx.emit(bytecodeInstruction{op: bytecodeOpJumpIfNil, target: -1})
	}
	ctx.emit(bytecodeInstruction{
		op:            bytecodeOpMemberAccess,
		name:          bytecodeIdentifierMemberName(member.Member),
		node:          member,
		preferMethods: true,
	})
	for _, arg := range call.Arguments {
		if err := emitExpression(ctx, i, arg); err != nil {
			return err
		}
	}
	ctx.emit(bytecodeInstruction{op: bytecodeOpCall, argCount: len(call.Arguments), node: call})
	if jump >= 0 {
		ctx.patchJump(jump, len(ctx.instructions))
	}
	return nil
}
