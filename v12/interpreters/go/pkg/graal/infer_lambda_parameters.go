package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

// Reuse the canonical checker's monomorphic callable constraints. Only missing
// lambda parameter annotations are filled; JVM lowering still validates every
// operation and never substitutes an erased callable for an unknown signature.
func inferLambdaParameters(file string, module *ast.Module) error {
	var pending []*ast.LambdaExpression
	ast.Walk(module, func(node ast.Node) bool {
		lambda, ok := node.(*ast.LambdaExpression)
		if !ok || len(lambda.GenericParams) != 0 {
			return true
		}
		for _, param := range lambda.Params {
			if param != nil && param.ParamType == nil {
				if _, typed := param.Name.(*ast.TypedPattern); !typed {
					pending = append(pending, lambda)
					break
				}
			}
		}
		return true
	})
	if len(pending) == 0 {
		return nil
	}
	defer preserveLambdaProbeDeclarations(module)()
	checker := typechecker.New()
	checker.CheckWithoutImports(func(name string) bool {
		return kernelLoadNames[name] || activeGlobals != nil && activeGlobals.home != nil && activeGlobals.home.names(name)
	})
	if plainEvaluation {
		if entry := evaluationEntry(module); entry != nil {
			checker.EvaluatesExpressions(module, typechecker.EvaluatedStatements(entry.Body.Body))
		}
	}
	diags, err := checker.CheckModule(module)
	if err != nil {
		return fmt.Errorf("%s: callable inference: %w", file, err)
	}
	for _, diag := range diags {
		if diag.Code == typechecker.DiagnosticCodeCallableSignatureMismatch {
			return fmt.Errorf("%s:%d: %s", file, lineOf(diag.Node), diag.Message)
		}
	}
	facts := checker.Inference()
	for _, lambda := range pending {
		// The whole program was checked with its imports, this module was not.
		for _, param := range lambda.Params {
			if param != nil && param.ParamType == nil {
				if id, ok := param.Name.(*ast.Identifier); ok {
					key := boundReceiverKeyOf(id, originOf(id))
					if checkedLaterUse.literals != nil {
						needLiteralFacts(key)
					}
					if typ, ok := checkedLaterUse.literals[key]; ok {
						param.ParamType = typ
					}
				}
			}
		}
		shape, ok := facts[lambda].(typechecker.FunctionType)
		if !ok || len(shape.Params) != len(lambda.Params) {
			continue
		}
		for i, param := range lambda.Params {
			if param != nil && param.ParamType == nil {
				if typ, ok := factTypeExpression(shape.Params[i]); ok {
					param.ParamType = typ
				}
			}
		}
	}
	return nil
}

func factTypeExpression(typ typechecker.Type) (ast.TypeExpression, bool) {
	switch t := typ.(type) {
	case typechecker.IntegerType:
		name := t.Suffix
		if name == "" {
			name = "i32"
		}
		return ast.Ty(name), true
	case typechecker.FloatType:
		name := t.Suffix
		if name == "" {
			name = "f64"
		}
		return ast.Ty(name), true
	case typechecker.PrimitiveType:
		names := map[typechecker.PrimitiveKind]string{typechecker.PrimitiveNil: "nil", typechecker.PrimitiveBool: "bool", typechecker.PrimitiveString: "String", typechecker.PrimitiveChar: "char"}
		name := names[t.Kind]
		return ast.Ty(name), name != ""
	case typechecker.StructType:
		return ast.Ty(t.StructName), len(t.TypeParams) == 0
	case typechecker.StructInstanceType:
		return factAppliedType(ast.Ty(t.StructName), t.TypeArgs)
	case typechecker.InterfaceType:
		return ast.Ty(t.InterfaceName), len(t.TypeParams) == 0
	case typechecker.AliasType:
		return factTypeExpression(t.Target)
	case typechecker.UnionType:
		if len(t.TypeParams) != 0 {
			return nil, false
		}
		return factAppliedType(ast.Ty(t.UnionName), typechecker.UnionArguments(t))
	case typechecker.TypeParameterType:
		return ast.Ty(t.ParameterName), true
	case typechecker.ArrayType:
		return factAppliedType(ast.Ty("Array"), []typechecker.Type{t.Element})
	case typechecker.AppliedType:
		base, ok := factTypeExpression(t.Base)
		switch b := t.Base.(type) {
		case typechecker.StructType:
			base, ok = ast.Ty(b.StructName), true
		case typechecker.InterfaceType:
			base, ok = ast.Ty(b.InterfaceName), true
		case typechecker.UnionType:
			base, ok = ast.Ty(b.UnionName), true
		}
		if !ok {
			return nil, false
		}
		return factAppliedType(base, t.Arguments)
	case typechecker.FutureType:
		return factAppliedType(ast.Ty("Future"), []typechecker.Type{t.Result})
	case typechecker.IteratorType:
		return factAppliedType(ast.Ty("Iterator"), []typechecker.Type{t.Element})
	case typechecker.RangeType:
		return factAppliedType(ast.Ty("Range"), []typechecker.Type{t.Element})
	case typechecker.NullableType:
		inner, ok := factTypeExpression(t.Inner)
		if !ok {
			return nil, false
		}
		return ast.NewNullableTypeExpression(inner), true
	case typechecker.FunctionType:
		if len(t.TypeParams) != 0 {
			return nil, false
		}
		params := make([]ast.TypeExpression, len(t.Params))
		for i, param := range t.Params {
			var ok bool
			params[i], ok = factTypeExpression(param)
			if !ok {
				return nil, false
			}
		}
		ret, ok := factTypeExpression(t.Return)
		if !ok {
			return nil, false
		}
		return ast.NewFunctionTypeExpression(params, ret), true
	case typechecker.UnionLiteralType:
		members := make([]ast.TypeExpression, len(t.Members))
		for i, member := range t.Members {
			var ok bool
			members[i], ok = factTypeExpression(member)
			if !ok {
				return nil, false
			}
		}
		return ast.NewUnionTypeExpression(members), true
	}
	return nil, false
}

func factAppliedType(base ast.TypeExpression, args []typechecker.Type) (ast.TypeExpression, bool) {
	if len(args) == 0 {
		return base, true
	}
	params := make([]ast.TypeExpression, len(args))
	for i, arg := range args {
		var ok bool
		params[i], ok = factTypeExpression(arg)
		if !ok {
			return nil, false
		}
	}
	return ast.NewGenericTypeExpression(base, params), true
}
