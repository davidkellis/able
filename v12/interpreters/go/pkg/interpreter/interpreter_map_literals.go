package interpreter

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func (i *Interpreter) evaluateMapLiteral(lit *ast.MapLiteral, env *runtime.Environment) (runtime.Value, error) {
	var explicit []ast.TypeExpression
	if lit != nil && len(lit.TypeArguments) != 0 {
		if len(lit.TypeArguments) != 2 {
			return nil, fmt.Errorf("map literal requires two type arguments")
		}
		for _, typ := range lit.TypeArguments {
			typ = resolveRuntimeTypeBindings(typ, env, make(map[string]struct{}))
			explicit = append(explicit, i.canonicalizeTypeExpressionCached(typ, env, i.typeExpressionReferencesAliasCached(typ)))
		}
		for _, name := range []string{"Hash", "Eq"} {
			qualified := "able.kernel." + name
			if _, ok := i.interfaces[qualified]; ok {
				name = qualified
			}
			if info, ok := parseTypeExpression(explicit[0]); ok {
				if err := i.ensureTypeSatisfiesInterfaceForPackage(info, ast.Ty(name), "map literal key", make(map[string]struct{}), i.packageNameForEnvironment(env)); err != nil {
					return nil, fmt.Errorf("map literal key: %w", err)
				}
			}
		}
	}
	i.ensureHashMapBuiltins()
	defVal, err := env.Get("HashMap")
	if err != nil {
		return nil, err
	}
	structDef, err := toStructDefinitionValue(defVal, "HashMap")
	if err != nil {
		return nil, err
	}
	elementCount := 0
	if lit != nil {
		elementCount = len(lit.Elements)
	}
	handle := i.newHashMapHandle(elementCount)
	state, err := i.hashMapStateForHandle(handle)
	if err != nil {
		return nil, err
	}
	handleValue := runtime.NewSmallInt(handle, runtime.IntegerI64)
	instance := &runtime.StructInstanceValue{
		Definition: structDef,
		Fields:     map[string]runtime.Value{"handle": handleValue},
	}
	if structDef.Node != nil {
		// A map literal uses the implicit Hash and Eq of its scope (§6.1.9).
		captured, err := i.captureLiteralImplementations(i.structCaptureBounds(structDef.Node), len(structDef.Node.GenericParams), lit, env)
		if err != nil {
			return nil, err
		}
		if captured != nil {
			instance.Implementations = captured
			i.setHashMapKeyImplementations(state, captured)
		}
	}
	if lit == nil || elementCount == 0 {
		instance.TypeArguments = []ast.TypeExpression{
			ast.NewWildcardTypeExpression(),
			ast.NewWildcardTypeExpression(),
		}
		if explicit != nil {
			instance.TypeArguments = explicit
		}
		return instance, nil
	}
	mergeType := func(current, next ast.TypeExpression) ast.TypeExpression {
		if current == nil {
			return next
		}
		if next == nil {
			return current
		}
		if _, ok := current.(*ast.WildcardTypeExpression); ok {
			return current
		}
		if _, ok := next.(*ast.WildcardTypeExpression); ok {
			return next
		}
		if typeExpressionsEqual(current, next) {
			return current
		}
		return ast.NewWildcardTypeExpression()
	}

	var keyType ast.TypeExpression
	var valueType ast.TypeExpression
	if explicit != nil {
		keyType, valueType = explicit[0], explicit[1]
	}
	for _, element := range lit.Elements {
		switch entry := element.(type) {
		case *ast.MapLiteralEntry:
			keyVal, err := i.evaluateMapLiteralComponent(entry.Key, explicit, 0, env)
			if err != nil {
				return nil, err
			}
			valueVal, err := i.evaluateMapLiteralComponent(entry.Value, explicit, 1, env)
			if err != nil {
				return nil, err
			}
			if err := i.hashMapInsertEntry(state, keyVal, valueVal); err != nil {
				return nil, err
			}
			if explicit == nil {
				keyType = mergeType(keyType, i.typeExpressionFromValue(keyVal))
				valueType = mergeType(valueType, i.typeExpressionFromValue(valueVal))
			}
		case *ast.MapLiteralSpread:
			spreadVal, err := i.evaluateExpression(entry.Expression, env)
			if err != nil {
				return nil, err
			}
			source, ok := i.hashMapInstanceFromValue(spreadVal)
			if !ok {
				return nil, fmt.Errorf("map literal spread expects HashMap value")
			}
			sourceHandle, err := i.hashMapHandleFromInstance(source)
			if err != nil {
				return nil, err
			}
			sourceState, err := i.hashMapStateForHandle(sourceHandle)
			if err != nil {
				return nil, err
			}
			for _, existing := range sourceState.Entries {
				if existing.Removed {
					continue
				}
				key, value := existing.Key, existing.Value
				if explicit != nil {
					key, err = i.coerceMapLiteralComponent(explicit[0], key, 0, env, false)
					if err != nil {
						return nil, err
					}
					value, err = i.coerceMapLiteralComponent(explicit[1], value, 1, env, false)
					if err != nil {
						return nil, err
					}
				}
				if err := i.hashMapInsertEntry(state, key, value); err != nil {
					return nil, err
				}
			}
			if explicit == nil && len(source.TypeArguments) >= 2 {
				keyType = mergeType(keyType, source.TypeArguments[0])
				valueType = mergeType(valueType, source.TypeArguments[1])
			}
		default:
			return nil, fmt.Errorf("unsupported map literal element %T", element)
		}
	}
	if keyType == nil {
		keyType = ast.NewWildcardTypeExpression()
	}
	if valueType == nil {
		valueType = ast.NewWildcardTypeExpression()
	}
	instance.TypeArguments = []ast.TypeExpression{keyType, valueType}
	return instance, nil
}

func (i *Interpreter) evaluateMapLiteralComponent(expr ast.Expression, types []ast.TypeExpression, index int, env *runtime.Environment) (runtime.Value, error) {
	if len(types) == 2 {
		if literal, ok := expr.(*ast.MapLiteral); ok && len(literal.TypeArguments) == 0 {
			if info, ok := parseTypeExpression(types[index]); ok && info.name == "HashMap" && len(info.typeArgs) == 2 {
				copy := *literal
				copy.TypeArguments = info.typeArgs
				expr = &copy
			}
		}
	}
	value, err := i.evaluateExpression(expr, env)
	if err != nil || len(types) == 0 {
		return value, err
	}
	return i.coerceMapLiteralComponent(types[index], value, index, env, unsuffixedMapInteger(expr))
}

func unsuffixedMapInteger(expr ast.Expression) bool {
	switch node := expr.(type) {
	case *ast.IntegerLiteral:
		return node.IntegerType == nil
	case *ast.UnaryExpression:
		return node.Operator == ast.UnaryOperatorNegate && unsuffixedMapInteger(node.Operand)
	}
	return false
}

func (i *Interpreter) coerceMapLiteralComponent(typ ast.TypeExpression, value runtime.Value, index int, env *runtime.Environment, literal bool) (runtime.Value, error) {
	if !literal && !numericPatternAllowed(typ, value) {
		return nil, fmt.Errorf("map literal component does not match %s", typeExpressionToString(typ))
	}
	value, err := i.coerceValueToTypeInEnv(typ, value, env)
	if err != nil {
		return nil, err
	}
	if !i.matchesType(typ, value) {
		label := "key"
		if index == 1 {
			label = "value"
		}
		return nil, fmt.Errorf("map literal %s does not match %s", label, typeExpressionToString(typ))
	}
	return value, nil
}

func (i *Interpreter) hashMapInstanceFromValue(value runtime.Value) (*runtime.StructInstanceValue, bool) {
	switch v := value.(type) {
	case *runtime.StructInstanceValue:
		if v != nil && structInstanceName(v) == "HashMap" {
			return v, true
		}
	case *runtime.InterfaceValue:
		if v == nil {
			return nil, false
		}
		return i.hashMapInstanceFromValue(v.Underlying)
	case runtime.InterfaceValue:
		return i.hashMapInstanceFromValue(&v)
	}
	return nil, false
}

func (i *Interpreter) hashMapHandleFromInstance(inst *runtime.StructInstanceValue) (int64, error) {
	if inst == nil || inst.Fields == nil {
		return 0, fmt.Errorf("hash map handle missing")
	}
	raw, ok := inst.Fields["handle"]
	if !ok {
		return 0, fmt.Errorf("hash map handle missing")
	}
	switch v := raw.(type) {
	case runtime.IntegerValue:
		if h, ok := v.ToInt64(); ok {
			return h, nil
		}
		return 0, fmt.Errorf("hash map handle is invalid")
	case *runtime.IntegerValue:
		if v == nil {
			return 0, fmt.Errorf("hash map handle is invalid")
		}
		if h, ok := v.ToInt64(); ok {
			return h, nil
		}
		return 0, fmt.Errorf("hash map handle is invalid")
	default:
		return 0, fmt.Errorf("hash map handle must be an integer")
	}
}
