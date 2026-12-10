//go:build !(js && wasm)

package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
	"able/interpreter-go/pkg/typechecker"
)

// staticTypeHint memoizes the type expression built from one node's checked
// fact. Alias and canonicalization caches key on expression identity, so
// building a fresh expression on every evaluation of an assignment grows
// them without bound over a long run.
type staticTypeHint struct{ expr ast.TypeExpression }

func (i *Interpreter) cachedStaticTypeHint(node ast.Node, build func() ast.TypeExpression) ast.TypeExpression {
	if cached, ok := i.staticTypeHints.Load(node); ok {
		return cached.(staticTypeHint).expr
	}
	actual, _ := i.staticTypeHints.LoadOrStore(node, staticTypeHint{expr: build()})
	return actual.(staticTypeHint).expr
}

func (i *Interpreter) checkedArrayUnionElementType(node *ast.ArrayLiteral) ast.TypeExpression {
	if node == nil {
		return nil
	}
	return i.cachedStaticTypeHint(node, func() ast.TypeExpression { return i.buildCheckedArrayUnionElementType(node) })
}

func (i *Interpreter) buildCheckedArrayUnionElementType(node *ast.ArrayLiteral) ast.TypeExpression {
	array, ok := i.runtimeInferenceFactsSnapshot()[node].(typechecker.ArrayType)
	if !ok {
		return nil
	}
	switch array.Element.(type) {
	case typechecker.UnionType, typechecker.UnionLiteralType, typechecker.NullableType:
		return inferredTypeExpression(array.Element)
	default:
		return nil
	}
}

func (i *Interpreter) staticAssignmentDestinationType(target ast.AssignmentTarget) ast.TypeExpression {
	var node ast.Node
	switch left := target.(type) {
	case *ast.MemberAccessExpression:
		node = left
	case *ast.ImplicitMemberExpression:
		node = left
	case *ast.IndexExpression:
		node = left
	case *ast.Identifier:
		node = typechecker.BindingTarget{Identifier: left}
	default:
		return nil
	}
	return i.cachedStaticTypeHint(node, func() ast.TypeExpression { return i.buildStaticAssignmentDestinationType(target, node) })
}

func (i *Interpreter) buildStaticAssignmentDestinationType(target ast.AssignmentTarget, node ast.Node) ast.TypeExpression {
	typ := i.runtimeInferenceFactsSnapshot()[node]
	if _, indexed := target.(*ast.IndexExpression); indexed {
		if result, ok := typ.(typechecker.AppliedType); ok && len(result.Arguments) == 1 {
			typ = result.Arguments[0]
		} else {
			return nil
		}
	}
	if typ == nil {
		return nil
	}
	if _, unknown := typ.(typechecker.UnknownType); unknown {
		return nil
	}
	expression := inferredTypeExpression(typ)
	if !assignmentTypeIsConcrete(expression) {
		return nil
	}
	return expression
}

// staticReceiverTypeForCall exposes a checked receiver type to generic union
// methods. It is intentionally call-local: dynamically typed and unchecked
// evaluation keeps the existing runtime-only dispatch behaviour.
func (i *Interpreter) staticReceiverTypeForCall(call *ast.FunctionCall, env *runtime.Environment) ast.TypeExpression {
	if i == nil || call == nil {
		return nil
	}
	if registered := i.registeredStaticCallReceiverType(call); registered != nil {
		return resolveRuntimeTypeBindings(registered, env, make(map[string]struct{}))
	}
	member, ok := call.Callee.(*ast.MemberAccessExpression)
	if !ok || member == nil || member.Object == nil {
		return nil
	}
	facts := i.runtimeInferenceFactsSnapshot()
	typ, ok := facts[member.Object]
	if !ok || typ == nil {
		return nil
	}
	return resolveRuntimeTypeBindings(inferredTypeExpression(typ), env, make(map[string]struct{}))
}

func inferredTypeExpression(typ typechecker.Type) ast.TypeExpression {
	switch value := typ.(type) {
	case typechecker.PrimitiveType:
		switch value.Kind {
		case typechecker.PrimitiveBool:
			return ast.Ty("bool")
		case typechecker.PrimitiveChar:
			return ast.Ty("char")
		case typechecker.PrimitiveString:
			return ast.Ty("String")
		case typechecker.PrimitiveIoHandle:
			return ast.Ty("IoHandle")
		case typechecker.PrimitiveProcHandle:
			return ast.Ty("ProcHandle")
		case typechecker.PrimitiveNil:
			return ast.Ty("nil")
		}
	case typechecker.IntegerType:
		if value.Suffix != "" {
			return ast.Ty(value.Suffix)
		}
	case typechecker.FloatType:
		if value.Suffix != "" {
			return ast.Ty(value.Suffix)
		}
	case typechecker.TypeParameterType:
		if value.ParameterName != "" {
			return ast.Ty(value.ParameterName)
		}
	case typechecker.StructType:
		if value.StructName != "" {
			return ast.Ty(value.StructName)
		}
	case typechecker.StructInstanceType:
		return inferredAppliedTypeExpression(value.StructName, value.TypeArgs)
	case typechecker.InterfaceType:
		if value.InterfaceName != "" {
			return ast.Ty(value.InterfaceName)
		}
	case typechecker.ArrayType:
		return ast.Gen(ast.Ty("Array"), inferredTypeExpression(value.Element))
	case typechecker.RangeType:
		return ast.Gen(ast.Ty("Range"), inferredTypeExpression(value.Element))
	case typechecker.IteratorType:
		return ast.Gen(ast.Ty("Iterator"), inferredTypeExpression(value.Element))
	case typechecker.FutureType:
		return ast.Gen(ast.Ty("Future"), inferredTypeExpression(value.Result))
	case typechecker.NullableType:
		return ast.NewNullableTypeExpression(inferredTypeExpression(value.Inner))
	case typechecker.UnionType:
		return inferredUnionTypeExpression(value.Variants)
	case typechecker.UnionLiteralType:
		return inferredUnionTypeExpression(value.Members)
	case typechecker.FunctionType:
		params := make([]ast.TypeExpression, len(value.Params))
		for index, param := range value.Params {
			params[index] = inferredTypeExpression(param)
		}
		return ast.NewFunctionTypeExpression(params, inferredTypeExpression(value.Return))
	case typechecker.AppliedType:
		base := inferredTypeExpression(value.Base)
		if base == nil || len(value.Arguments) == 0 {
			return base
		}
		args := make([]ast.TypeExpression, len(value.Arguments))
		for index, arg := range value.Arguments {
			args[index] = inferredTypeExpression(arg)
		}
		return ast.NewGenericTypeExpression(base, args)
	case typechecker.AliasType:
		if value.Target != nil {
			return inferredTypeExpression(value.Target)
		}
		if value.AliasName != "" {
			return ast.Ty(value.AliasName)
		}
	}
	return ast.NewWildcardTypeExpression()
}

func inferredAppliedTypeExpression(name string, args []typechecker.Type) ast.TypeExpression {
	if name == "" {
		return ast.NewWildcardTypeExpression()
	}
	if len(args) == 0 {
		return ast.Ty(name)
	}
	expressions := make([]ast.TypeExpression, len(args))
	for index, arg := range args {
		expressions[index] = inferredTypeExpression(arg)
	}
	return ast.Gen(ast.Ty(name), expressions...)
}

func inferredUnionTypeExpression(members []typechecker.Type) ast.TypeExpression {
	if len(members) == 0 {
		return ast.NewWildcardTypeExpression()
	}
	expressions := make([]ast.TypeExpression, len(members))
	for index, member := range members {
		expressions[index] = inferredTypeExpression(member)
	}
	return ast.NewUnionTypeExpression(expressions)
}
