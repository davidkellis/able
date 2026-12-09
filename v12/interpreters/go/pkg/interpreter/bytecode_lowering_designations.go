package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
	"able/interpreter-go/pkg/typechecker"
)

// operatorDesignated reports whether a `using` designation in effect at node
// may supply the implementation of an operator dispatched through the given
// interfaces for the operand. Designations are static, so the decision is
// made while lowering: covered operators take the generic instruction, which
// consults the designations; every other operator keeps its fast path.
func (ctx *bytecodeLoweringContext) operatorDesignated(node ast.Node, operand ast.Expression, dispatches []operatorDispatch) bool {
	if ctx == nil || ctx.interp == nil || len(dispatches) == 0 {
		return false
	}
	i := ctx.interp
	scope := i.designationScopeFor(node)
	if scope == nil {
		return false
	}
	env := ctx.definitionEnv
	if env == nil {
		env = i.global
	}
	impls, err := i.resolveDesignationScope(scope, env)
	if err != nil {
		// Unresolved names are reported at run time by the generic path.
		return true
	}
	primitive := bytecodeStaticPrimitiveName(ctx.inferenceFacts[operand])
	for _, impl := range impls {
		if !i.designationProvidesOperator(impl, dispatches) {
			continue
		}
		if primitive != "" && !i.designationMayCoverPrimitive(impl, primitive) {
			continue
		}
		return true
	}
	return false
}

func (i *Interpreter) designationProvidesOperator(impl runtime.ImplementationNamespaceValue, dispatches []operatorDispatch) bool {
	return i.selectedOperatorMethod([]runtime.ImplementationNamespaceValue{impl}, dispatches[0]) != nil ||
		(len(dispatches) > 1 && i.selectedOperatorMethod([]runtime.ImplementationNamespaceValue{impl}, dispatches[1]) != nil)
}

func (i *Interpreter) designationMayCoverPrimitive(impl runtime.ImplementationNamespaceValue, primitive string) bool {
	return i.designationCoversType(impl, ast.Ty(primitive))
}

func bytecodeStaticPrimitiveName(t typechecker.Type) string {
	switch typed := t.(type) {
	case typechecker.IntegerType:
		return typed.Suffix
	case typechecker.FloatType:
		return typed.Suffix
	}
	return ""
}

func binaryOperatorDispatches(operator string) []operatorDispatch {
	switch operator {
	case "==", "!=":
		return equalityInterfaces
	case "<", "<=", ">", ">=":
		return orderingInterfaces
	}
	if dispatch, ok := operatorInterfaces[operator]; ok {
		return []operatorDispatch{dispatch}
	}
	return nil
}

// binaryDesignated reports whether a binary operator must use the generic
// instruction because a designation may supply its implementation.
func (ctx *bytecodeLoweringContext) binaryDesignated(expr *ast.BinaryExpression) bool {
	if expr == nil || ctx == nil || ctx.interp == nil || !ctx.interp.hasDesignations.Load() {
		return false
	}
	return ctx.operatorDesignated(expr, expr.Left, binaryOperatorDispatches(expr.Operator))
}

// unaryDesignated is binaryDesignated for unary operators.
func (ctx *bytecodeLoweringContext) unaryDesignated(expr *ast.UnaryExpression) bool {
	if expr == nil || ctx == nil || ctx.interp == nil || !ctx.interp.hasDesignations.Load() {
		return false
	}
	dispatch, ok := unaryInterfaces[string(expr.Operator)]
	if !ok {
		return false
	}
	return ctx.operatorDesignated(expr, expr.Operand, []operatorDispatch{dispatch})
}

// callDesignated reports a call written in a designation region. Such calls
// take the general call instruction, which binds designated implementations
// to the callee's bounds and upcasts its interface-typed arguments.
func (ctx *bytecodeLoweringContext) callDesignated(call *ast.FunctionCall) bool {
	if ctx == nil || ctx.interp == nil || ctx.interp.designationScopeFor(call) == nil {
		return false
	}
	// `Interface.method(value, ...)` keeps its static member instruction,
	// which consults the designations for the first argument.
	if member, ok := call.Callee.(*ast.MemberAccessExpression); ok {
		if object, ok := member.Object.(*ast.Identifier); ok && object != nil {
			env := ctx.definitionEnv
			if env == nil {
				env = ctx.interp.global
			}
			if env != nil {
				if value, found := env.Lookup(object.Name); found {
					switch value.(type) {
					case *runtime.InterfaceDefinitionValue, runtime.InterfaceDefinitionValue:
						return false
					}
				}
			}
		}
	}
	return true
}
