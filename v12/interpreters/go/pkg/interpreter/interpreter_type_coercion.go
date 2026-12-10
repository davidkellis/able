package interpreter

import (
	"fmt"
	"math"
	"math/big"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func (i *Interpreter) coerceValueToType(typeExpr ast.TypeExpression, value runtime.Value) (runtime.Value, error) {
	return i.coerceValueToTypeForPackage(typeExpr, value, i.currentPackage)
}

func (i *Interpreter) coerceValueToTypeInEnv(typeExpr ast.TypeExpression, value runtime.Value, env *runtime.Environment) (runtime.Value, error) {
	value, err := i.futureValueForExpectedType(typeExpr, value, env)
	if err != nil {
		return nil, err
	}
	return i.coerceValueToTypeForPackage(typeExpr, value, i.packageNameForEnvironment(env))
}

func (i *Interpreter) coerceValueToTypeForPackage(typeExpr ast.TypeExpression, value runtime.Value, packageName string) (runtime.Value, error) {
	value = bytecodeMaterializeRawValue(bytecodeSlotReadValue(value))
	if coerced, ok, err := i.tryFastArrayTypeCoercion(typeExpr, value); ok {
		return coerced, err
	}
	if i.coerceValueToTypeWouldBeNoOp(typeExpr) {
		return value, nil
	}
	if coerced, ok, err := i.tryFastSimpleTypeCoercion(typeExpr, value); ok {
		return coerced, err
	}
	switch t := typeExpr.(type) {
	case *ast.SimpleTypeExpression:
		if t.Name != nil {
			name := normalizeKernelAliasName(t.Name.Name)
			if errVal, ok := asErrorValue(value); ok {
				if errVal.Payload != nil {
					if payload, ok := errVal.Payload["value"]; ok && payload != nil {
						if structVal, ok := payload.(*runtime.StructInstanceValue); ok {
							if structVal.Definition != nil && structVal.Definition.Node != nil && structVal.Definition.Node.ID != nil {
								if structVal.Definition.Node.ID.Name == name {
									return payload, nil
								}
							}
						}
						if defVal, ok := payload.(*runtime.StructDefinitionValue); ok && isSingletonStructDef(defVal.Node) {
							if defVal.Node != nil && defVal.Node.ID != nil && defVal.Node.ID.Name == name {
								return payload, nil
							}
						}
					}
				}
			}
			targetKind := runtime.IntegerType(name)
			if _, ok := lookupIntegerInfo(targetKind); ok {
				if coerced, ok := coerceIntegerValueToTargetKindIfInRange(value, targetKind); ok {
					return coerced, nil
				}
			}
			if name == "f32" || name == "f64" {
				targetFloat := runtime.FloatType(name)
				switch val := value.(type) {
				case runtime.FloatValue:
					if val.TypeSuffix != targetFloat {
						return runtime.FloatValue{Val: normalizeFloat(targetFloat, val.Val), TypeSuffix: targetFloat}, nil
					}
				case *runtime.FloatValue:
					if val != nil && val.TypeSuffix != targetFloat {
						return runtime.FloatValue{Val: normalizeFloat(targetFloat, val.Val), TypeSuffix: targetFloat}, nil
					}
				case runtime.IntegerValue:
					f := bigIntToFloat(val.BigInt())
					return runtime.FloatValue{Val: normalizeFloat(targetFloat, f), TypeSuffix: targetFloat}, nil
				case *runtime.IntegerValue:
					if val != nil {
						f := bigIntToFloat(val.BigInt())
						return runtime.FloatValue{Val: normalizeFloat(targetFloat, f), TypeSuffix: targetFloat}, nil
					}
				}
			}
			if name == "Error" {
				if _, ok := value.(runtime.ErrorValue); ok {
					return value, nil
				}
				if errVal, ok := value.(*runtime.ErrorValue); ok && errVal != nil {
					return value, nil
				}
				return i.coerceToErrorInterfaceValue(value)
			}
			if structVal, ok := value.(*runtime.StructInstanceValue); ok {
				if structVal.Definition != nil && structVal.Definition.Node != nil && structVal.Definition.Node.ID != nil {
					if structVal.Definition.Node.ID.Name == name {
						return value, nil
					}
				}
			}
			if defVal, ok := value.(*runtime.StructDefinitionValue); ok && isSingletonStructDef(defVal.Node) {
				if defVal.Node != nil && defVal.Node.ID != nil && defVal.Node.ID.Name == name {
					return value, nil
				}
			}
			if _, ok := i.interfaces[name]; ok {
				var ifaceArgs []ast.TypeExpression
				if info, ok := parseTypeExpression(typeExpr); ok && len(info.typeArgs) > 0 {
					ifaceArgs = info.typeArgs
				}
				if i.retainedInterfaceView(value, name) {
					return value, nil
				}
				return i.coerceToInterfaceValueForPackage(name, value, ifaceArgs, packageName)
			}
		}
	case *ast.GenericTypeExpression:
		if info, ok := parseTypeExpression(typeExpr); ok && info.name != "" {
			name := normalizeKernelAliasName(info.name)
			switch name {
			case "Iterator":
				if _, ok := value.(*runtime.IteratorValue); ok {
					return value, nil
				}
			case "Future":
				if _, ok := value.(*runtime.FutureValue); ok {
					return value, nil
				}
			}
			if _, ok := i.interfaces[name]; ok {
				if i.retainedInterfaceView(value, name) {
					return value, nil
				}
				return i.coerceToInterfaceValueForPackage(name, value, info.typeArgs, packageName)
			}
		}
	}
	return value, nil
}

func primitiveArrayElementTypeName(typeExpr ast.TypeExpression) (string, bool) {
	generic, ok := typeExpr.(*ast.GenericTypeExpression)
	if !ok || generic == nil || len(generic.Arguments) != 1 || typeExpressionToString(generic.Base) != "Array" {
		return "", false
	}
	simple, ok := generic.Arguments[0].(*ast.SimpleTypeExpression)
	if !ok || simple == nil || simple.Name == nil {
		return "", false
	}
	switch name := normalizeKernelAliasName(simple.Name.Name); name {
	case string(runtime.IntegerI32),
		string(runtime.IntegerI64),
		"bool",
		"char",
		string(runtime.IntegerU8),
		string(runtime.IntegerU32),
		string(runtime.IntegerU64),
		string(runtime.FloatF64):
		return name, true
	default:
		return "", false
	}
}

func (i *Interpreter) tryFastArrayTypeCoercion(typeExpr ast.TypeExpression, value runtime.Value) (runtime.Value, bool, error) {
	targetType, ok := primitiveArrayElementTypeName(typeExpr)
	if !ok {
		return nil, false, nil
	}
	arr, ok := value.(*runtime.ArrayValue)
	if !ok || arr == nil {
		return nil, false, nil
	}
	handle := arr.Handle
	if handle == 0 {
		handle = arr.TrackedHandle
	}
	if handle == 0 {
		return nil, false, nil
	}
	if currentType, ok, err := runtime.ArrayStoreMonoElementTypeNameIfKnown(handle); err != nil {
		return nil, true, err
	} else if ok {
		if currentType != targetType {
			return nil, false, nil
		}
		if arr.State != nil || arr.Elements != nil {
			i.invalidateArrayHandleValueView(handle)
		}
		return arr, true, nil
	}
	size, err := runtime.ArrayStoreSize(handle)
	if err != nil {
		return nil, true, err
	}
	if size != 0 {
		return nil, false, nil
	}
	capacity, err := runtime.ArrayStoreCapacity(handle)
	if err != nil {
		return nil, true, err
	}
	if capacity <= 0 {
		return nil, false, nil
	}
	promoted, err := runtime.ArrayStorePromoteHandleToMonoTypeIfPossible(handle, targetType)
	if err != nil {
		return nil, true, err
	}
	if !promoted {
		return nil, false, nil
	}
	i.invalidateArrayHandleValueView(handle)
	return arr, true, nil
}

func (i *Interpreter) castValueToTypeRaw(typeExpr ast.TypeExpression, value runtime.Value) (runtime.Value, error) {
	return i.castValueToTypeRawForPackage(typeExpr, value, i.currentPackage)
}

func (i *Interpreter) castValueToTypeRawForPackage(typeExpr ast.TypeExpression, value runtime.Value, packageName string) (runtime.Value, error) {
	value = bytecodeMaterializeRawValue(bytecodeSlotReadValue(value))
	rawValue := value
	interfaceWrapped := false
	switch v := value.(type) {
	case runtime.InterfaceValue:
		rawValue, interfaceWrapped = v.Underlying, true
	case *runtime.InterfaceValue:
		if v != nil {
			rawValue, interfaceWrapped = v.Underlying, true
		}
	}
	rawValue = bytecodeMaterializeRawValue(bytecodeSlotReadValue(rawValue))
	if simple, ok := typeExpr.(*ast.SimpleTypeExpression); ok && simple != nil && simple.Name != nil {
		if casted, ok, err := castValueToCanonicalSimpleTypeFast(simple.Name.Name, rawValue); ok {
			if err != nil {
				return nil, err
			}
			if casted == nil {
				return nil, fmt.Errorf("cannot cast <nil> to %s", normalizeKernelAliasName(simple.Name.Name))
			}
			return casted, nil
		}
		target := normalizeKernelAliasName(simple.Name.Name)
		if _, aliased := i.typeAliases[target]; !aliased {
			switch val := rawValue.(type) {
			case runtime.IntegerValue:
				if target == string(val.TypeSuffix) {
					return rawValue, nil
				}
			case *runtime.IntegerValue:
				if val != nil && target == string(val.TypeSuffix) {
					return rawValue, nil
				}
			case runtime.FloatValue:
				if target == string(val.TypeSuffix) {
					return rawValue, nil
				}
			case *runtime.FloatValue:
				if val != nil && target == string(val.TypeSuffix) {
					return rawValue, nil
				}
			}
		}
	}
	if typeExpr != nil && i.typeExpressionReferencesAliasCached(typeExpr) {
		if expanded := i.expandTypeAliasesCached(typeExpr); expanded != nil {
			typeExpr = expanded
		}
	}
	switch t := typeExpr.(type) {
	case *ast.SimpleTypeExpression:
		if t.Name == nil {
			break
		}
		name := normalizeKernelAliasName(t.Name.Name)
		if errVal, ok := asErrorValue(value); ok {
			if errVal.Payload != nil {
				if payload, ok := errVal.Payload["value"]; ok && payload != nil {
					if structVal, ok := payload.(*runtime.StructInstanceValue); ok {
						if structVal.Definition != nil && structVal.Definition.Node != nil && structVal.Definition.Node.ID != nil {
							if structVal.Definition.Node.ID.Name == name {
								return payload, nil
							}
						}
					}
					if defVal, ok := payload.(*runtime.StructDefinitionValue); ok && isSingletonStructDef(defVal.Node) {
						if defVal.Node != nil && defVal.Node.ID != nil && defVal.Node.ID.Name == name {
							return payload, nil
						}
					}
				}
			}
		}
		targetKind := runtime.IntegerType(name)
		if info, ok := lookupIntegerInfo(targetKind); ok {
			switch val := rawValue.(type) {
			case runtime.IntegerValue:
				if casted, ok := castIntegerValueToTargetKindFast(val, targetKind, info); ok {
					return casted, nil
				}
				wrapped := patternToInteger(bitPattern(val.BigInt(), info), info)
				if wrapped.IsInt64() {
					return boxedOrSmallIntegerValue(targetKind, wrapped.Int64()), nil
				}
				return runtime.NewBigIntValue(new(big.Int).Set(wrapped), targetKind), nil
			case *runtime.IntegerValue:
				if val == nil {
					return nil, fmt.Errorf("cannot cast <nil> to %s", targetKind)
				}
				if casted, ok := castIntegerValueToTargetKindFast(*val, targetKind, info); ok {
					return casted, nil
				}
				wrapped := patternToInteger(bitPattern(val.BigInt(), info), info)
				if wrapped.IsInt64() {
					return boxedOrSmallIntegerValue(targetKind, wrapped.Int64()), nil
				}
				return runtime.NewBigIntValue(new(big.Int).Set(wrapped), targetKind), nil
			case runtime.FloatValue:
				return castFloatValueToInteger(targetKind, info, val.Val)
			case *runtime.FloatValue:
				if val == nil {
					return nil, fmt.Errorf("cannot cast <nil> to %s", targetKind)
				}
				return castFloatValueToInteger(targetKind, info, val.Val)
			}
		}
		if name == "f32" || name == "f64" {
			targetFloat := runtime.FloatType(name)
			switch val := rawValue.(type) {
			case runtime.FloatValue:
				if val.TypeSuffix == targetFloat {
					return rawValue, nil
				}
				return runtime.FloatValue{Val: normalizeFloat(targetFloat, val.Val), TypeSuffix: targetFloat}, nil
			case *runtime.FloatValue:
				if val == nil {
					return nil, fmt.Errorf("cannot cast <nil> to %s", name)
				}
				if val.TypeSuffix == targetFloat {
					return rawValue, nil
				}
				return runtime.FloatValue{Val: normalizeFloat(targetFloat, val.Val), TypeSuffix: targetFloat}, nil
			case runtime.IntegerValue:
				f := bigIntToFloat(val.BigInt())
				return runtime.FloatValue{Val: normalizeFloat(targetFloat, f), TypeSuffix: targetFloat}, nil
			case *runtime.IntegerValue:
				if val == nil {
					return nil, fmt.Errorf("cannot cast <nil> to %s", name)
				}
				f := bigIntToFloat(val.BigInt())
				return runtime.FloatValue{Val: normalizeFloat(targetFloat, f), TypeSuffix: targetFloat}, nil
			}
		}
		if name == "Error" {
			switch rawValue.(type) {
			case runtime.ErrorValue, *runtime.ErrorValue:
				return rawValue, nil
			}
			return i.coerceToErrorInterfaceValue(value)
		}
		if _, ok := i.interfaces[name]; ok {
			var ifaceArgs []ast.TypeExpression
			if info, ok := parseTypeExpression(typeExpr); ok && len(info.typeArgs) > 0 {
				ifaceArgs = info.typeArgs
			}
			return i.coerceToInterfaceValueForPackage(name, value, ifaceArgs, packageName)
		}
	}
	if i.matchesType(typeExpr, value) {
		return value, nil
	}
	// Narrowing an interface value to a concrete type (spec 6.3.5 rule 5).
	if interfaceWrapped && i.matchesType(typeExpr, rawValue) {
		return rawValue, nil
	}
	typeDesc := "<unknown>"
	if info, ok := i.getTypeInfoForValue(rawValue); ok {
		typeDesc = typeInfoToString(info)
	}
	return nil, fmt.Errorf("cannot cast %s to %s", typeDesc, typeExpressionToString(typeExpr))
}

func (i *Interpreter) castValueToType(typeExpr ast.TypeExpression, value runtime.Value) (runtime.Value, error) {
	return i.castValueToTypeForPackage(typeExpr, value, i.currentPackage)
}

func (i *Interpreter) castValueToTypeInEnv(typeExpr ast.TypeExpression, value runtime.Value, env *runtime.Environment) (runtime.Value, error) {
	return i.castValueToTypeForPackage(typeExpr, value, i.packageNameForEnvironment(env))
}

func (i *Interpreter) castValueToTypeForPackage(typeExpr ast.TypeExpression, value runtime.Value, packageName string) (runtime.Value, error) {
	casted, err := i.castValueToTypeRawForPackage(typeExpr, value, packageName)
	if err == nil {
		return casted, nil
	}
	return nil, raiseSignal{value: runtime.ErrorValue{Message: err.Error()}}
}

func castFloatValueToInteger(targetKind runtime.IntegerType, info integerInfo, value float64) (runtime.Value, error) {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return nil, fmt.Errorf("cannot cast non-finite float to %s", targetKind)
	}
	truncated := math.Trunc(value)
	if truncated >= math.MinInt64 && truncated <= math.MaxInt64 {
		intVal := int64(truncated)
		if err := ensureFitsInt64Type(targetKind, intVal); err == nil {
			return boxedOrSmallIntegerValue(targetKind, intVal), nil
		}
	}
	f := new(big.Float).SetFloat64(value)
	intVal, _ := f.Int(nil)
	if err := ensureFitsInteger(info, intVal); err != nil {
		return nil, err
	}
	if intVal.IsInt64() {
		return boxedOrSmallIntegerValue(targetKind, intVal.Int64()), nil
	}
	return runtime.NewBigIntValue(intVal, targetKind), nil
}

func (i *Interpreter) CastValueToType(typeExpr ast.TypeExpression, value runtime.Value) (runtime.Value, error) {
	return i.castValueToType(typeExpr, value)
}

// CoerceValueToType exposes assignment-style coercion for compiler helpers.
func (i *Interpreter) CoerceValueToType(typeExpr ast.TypeExpression, value runtime.Value) (runtime.Value, error) {
	return i.coerceValueToType(typeExpr, value)
}

func (i *Interpreter) interfaceDispatchSets(info typeInfo, packageName string) (map[string]struct{}, map[string]struct{}) {
	interfaceName := info.name
	base := make(map[string]struct{})
	impls := make(map[string]struct{})
	addExpanded := func(name string, target map[string]struct{}) {
		if name == "" {
			return
		}
		for _, ifaceName := range i.interfaceSearchNames(name, make(map[string]struct{})) {
			if ifaceName != "" {
				target[ifaceName] = struct{}{}
			}
		}
	}
	addExpanded(interfaceName, base)
	addApplicable := func(entry *implEntry) {
		if entry.definition == nil || entry.definition.ImplName != nil || (entry.definition.IsPrivate && entry.packageName != packageName) {
			return
		}
		bindings, ok := i.matchImplEntry(entry, info)
		if !ok {
			return
		}
		if err := i.enforceConstraintSpecsForPackage(collectConstraintSpecs(entry.genericParams, entry.whereClause), bindings, packageName); err != nil {
			return
		}
		addExpanded(entry.interfaceName, impls)
	}
	if entries, ok := i.implMethods[interfaceName]; ok {
		for index := range entries {
			addApplicable(&entries[index])
		}
	}
	// Generic interface targets live outside the nominal bucket. Capture only
	// applicable, visible slots; an unrelated failed constraint is not an error
	// when constructing the original interface view.
	for index := range i.genericImpls {
		addApplicable(&i.genericImpls[index])
	}
	for name := range base {
		delete(impls, name)
	}
	return base, impls
}

func (i *Interpreter) buildInterfaceMethodDictionary(interfaceName string, ifaceArgs []ast.TypeExpression, info typeInfo) (map[string]runtime.Value, bool, error) {
	return i.buildInterfaceMethodDictionaryForPackage(interfaceName, ifaceArgs, info, i.currentPackage)
}

func (i *Interpreter) buildInterfaceMethodDictionaryForPackage(interfaceName string, ifaceArgs []ast.TypeExpression, info typeInfo, packageName string) (map[string]runtime.Value, bool, error) {
	cacheKey := i.makeInterfaceMethodDictionaryCacheKeyForPackage(info, interfaceName, ifaceArgs, packageName)
	if cached, ok := i.lookupInterfaceMethodDictionaryCache(cacheKey); ok {
		if cached.err != nil {
			return nil, false, cached.err
		}
		return cached.methods, true, nil
	}

	methods := map[string]runtime.Value{}
	typeArgs := ifaceArgs
	if len(typeArgs) == 0 && len(info.typeArgs) > 0 {
		typeArgs = info.typeArgs
	}
	baseInterfaceArgs := make(map[string][]ast.TypeExpression)
	i.boundInterfaceHierarchy(interfaceName, i.cachedTypeExpressionFromInfo(info), typeArgs, baseInterfaceArgs)
	base, impls := i.interfaceDispatchSets(typeInfo{name: interfaceName, typeArgs: typeArgs}, packageName)
	collect := func(ifaceName string, targetInfo typeInfo, ifaceArgs []ast.TypeExpression) error {
		ifaceDef, ok := i.interfaces[ifaceName]
		if !ok || ifaceDef == nil || ifaceDef.Node == nil {
			return nil
		}
		for _, sig := range ifaceDef.Node.Signatures {
			if sig == nil || sig.Name == nil {
				continue
			}
			methodName := sig.Name.Name
			if methodName == "" || methods[methodName] != nil {
				continue
			}
			var method runtime.Value
			var err error
			if len(ifaceArgs) == 0 {
				method, err = i.findMethodCachedForPackage(targetInfo, methodName, ifaceName, packageName)
			} else {
				method, err = i.findMethodForPackage(targetInfo, methodName, ifaceName, ifaceArgs, packageName)
			}
			if err != nil {
				return err
			}
			if method == nil {
				if ifaceName == interfaceName {
					return fmt.Errorf("No method '%s' for interface %s", methodName, interfaceName)
				}
				continue
			}
			methods[methodName] = method
		}
		return nil
	}
	for ifaceName := range base {
		args := ifaceArgs
		if ifaceName != interfaceName {
			args = baseInterfaceArgs[ifaceName]
		}
		if err := collect(ifaceName, info, args); err != nil {
			i.storeInterfaceMethodDictionaryCache(cacheKey, nil, err)
			return nil, false, err
		}
	}
	for ifaceName := range impls {
		targetInfo := typeInfo{name: interfaceName, typeArgs: typeArgs}
		if err := collect(ifaceName, targetInfo, nil); err != nil {
			i.storeInterfaceMethodDictionaryCache(cacheKey, nil, err)
			return nil, false, err
		}
	}
	if len(methods) == 0 {
		i.storeInterfaceMethodDictionaryCache(cacheKey, nil, nil)
		return nil, true, nil
	}
	i.storeInterfaceMethodDictionaryCache(cacheKey, methods, nil)
	return methods, false, nil
}

func (i *Interpreter) coerceToInterfaceValue(interfaceName string, value runtime.Value, ifaceArgs []ast.TypeExpression) (runtime.Value, error) {
	return i.coerceToInterfaceValueForPackage(interfaceName, value, ifaceArgs, i.currentPackage)
}

func (i *Interpreter) coerceToInterfaceValueForPackage(interfaceName string, value runtime.Value, ifaceArgs []ast.TypeExpression, packageName string) (runtime.Value, error) {
	interfaceName = i.canonicalInterfaceName(interfaceName)
	if ifaceVal, ok := value.(*runtime.InterfaceValue); ok {
		if i.interfaceMatches(ifaceVal, interfaceName, ifaceArgs) {
			return value, nil
		}
	}
	if ifaceVal, ok := value.(runtime.InterfaceValue); ok {
		if i.interfaceMatches(&ifaceVal, interfaceName, ifaceArgs) {
			return value, nil
		}
	}
	ifaceDef, ok := i.interfaces[interfaceName]
	if !ok {
		return nil, fmt.Errorf("Interface '%s' is not defined", interfaceName)
	}
	if interfaceName == "Iterator" {
		switch value.(type) {
		case *runtime.IteratorValue:
			methods, err := i.iteratorInterfaceMethodDictionary(ifaceDef)
			if err != nil {
				return nil, err
			}
			return &runtime.InterfaceValue{
				Interface:     ifaceDef,
				Underlying:    value,
				SharedMethods: methods,
				InterfaceArgs: ifaceArgs,
			}, nil
		}
	}
	if interfaceName == "Future" {
		switch value.(type) {
		case *runtime.FutureValue:
			methods, err := i.futureInterfaceMethodDictionary(ifaceDef, value)
			if err != nil {
				return nil, err
			}
			return &runtime.InterfaceValue{
				Interface:     ifaceDef,
				Underlying:    value,
				Methods:       methods,
				InterfaceArgs: ifaceArgs,
			}, nil
		}
	}
	if inst, ok := value.(*runtime.StructInstanceValue); ok && inst != nil && (inst.Definition == nil || inst.Definition.Node == nil) {
		methods, err := i.interfaceMethodDictionaryFromStruct(inst, ifaceDef)
		if err == nil && methods != nil {
			return &runtime.InterfaceValue{
				Interface:     ifaceDef,
				Underlying:    value,
				Methods:       methods,
				InterfaceArgs: ifaceArgs,
			}, nil
		}
	}
	info, ok := i.getTypeInfoForValue(value)
	if !ok {
		if blanket, ok, err := i.blanketInterfaceValue(value, ifaceDef, interfaceName, ifaceArgs); ok || err != nil {
			return blanket, err
		}
		return nil, fmt.Errorf("Value does not implement interface %s", interfaceName)
	}
	okImpl, err := i.typeImplementsInterfaceForPackage(info, interfaceName, ifaceArgs, make(map[interfaceImplCacheKey]struct{}), packageName)
	if err != nil {
		return nil, err
	}
	if !okImpl && packageName != i.currentPackage {
		// Generic library code upcasts values whose impls its own package
		// cannot see; the impl visible where the program bound the type
		// applies (see resolveMethodCallableFromPool).
		if okProgram, errProgram := i.typeImplementsInterfaceForPackage(info, interfaceName, ifaceArgs, make(map[interfaceImplCacheKey]struct{}), i.currentPackage); errProgram == nil && okProgram {
			okImpl, packageName = true, i.currentPackage
		}
	}
	if !okImpl {
		if blanket, ok, err := i.blanketInterfaceValue(value, ifaceDef, interfaceName, ifaceArgs); ok || err != nil {
			return blanket, err
		}
		typeDesc := typeInfoToString(info)
		if typeDesc == "<unknown>" {
			typeDesc = info.name
		}
		return nil, fmt.Errorf("Type '%s' does not implement interface %s", typeDesc, interfaceName)
	}
	implEntry, implErr := i.lookupImplEntryForPackage(info, interfaceName, ifaceArgs, packageName)
	if implErr != nil || implEntry == nil {
		// In compiled no-bootstrap mode, build interface value using the compiled
		// interface method resolver instead of the interpreter's impl registry.
		if i.interfaceMethodResolver != nil && i.compiledImplChecker != nil && i.compiledImplChecker(info.name, interfaceName) {
			// For generic interfaces (ifaceArgs present), don't populate Methods cache.
			// The interfaceMethodResolver doesn't filter by InterfaceArgs, so the cached
			// methods could be from the wrong specialization (e.g., Formatter<String>.format
			// cached for Formatter<i32>). The dispatch table correctly filters each time.
			// For non-generic interfaces, populating Methods is safe and provides caching.
			var methods map[string]runtime.Value
			if len(ifaceArgs) == 0 {
				methods = make(map[string]runtime.Value)
				if ifaceDef.Node != nil {
					for _, sig := range ifaceDef.Node.Signatures {
						if sig == nil || sig.Name == nil {
							continue
						}
						if method, found := i.interfaceMethodResolver(value, interfaceName, sig.Name.Name); found && method != nil {
							// interfaceMethodResolver returns NativeFunctionValue with arity+1 (includes self),
							// but interfaceMember will wrap in NativeBoundMethodValue which also injects receiver.
							// Adjust arity down by 1 to prevent double-counting.
							if native, ok := method.(*runtime.NativeFunctionValue); ok && native.Arity > 0 {
								adjusted := *native
								adjusted.Arity = native.Arity - 1
								methods[sig.Name.Name] = &adjusted
							} else {
								methods[sig.Name.Name] = method
							}
						}
					}
				}
			}
			return &runtime.InterfaceValue{
				Interface:     ifaceDef,
				Underlying:    value,
				Methods:       methods,
				InterfaceArgs: ifaceArgs,
			}, nil
		}
		if implErr != nil {
			return nil, implErr
		}
	}
	methods, sharedMethods, err := i.buildInterfaceMethodDictionaryForPackage(interfaceName, ifaceArgs, info, packageName)
	if err != nil {
		return nil, err
	}
	ifaceVal := &runtime.InterfaceValue{
		Interface:     ifaceDef,
		Underlying:    value,
		InterfaceArgs: ifaceArgs,
	}
	if sharedMethods {
		ifaceVal.SharedMethods = methods
	} else {
		ifaceVal.Methods = methods
	}
	return ifaceVal, nil
}

func (i *Interpreter) buildIteratorInterfaceMethodDictionary(ifaceDef *runtime.InterfaceDefinitionValue) (map[string]runtime.Value, error) {
	if ifaceDef == nil || ifaceDef.Node == nil || ifaceDef.Node.ID == nil {
		return nil, fmt.Errorf("Iterator interface is not defined")
	}
	methods := make(map[string]runtime.Value)
	for _, sig := range ifaceDef.Node.Signatures {
		if sig == nil || sig.Name == nil {
			continue
		}
		name := sig.Name.Name
		if name == "" || methods[name] != nil {
			continue
		}
		method, ok, err := i.iteratorInterfaceMethodValue(ifaceDef, name)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, fmt.Errorf("No method '%s' for interface %s", name, ifaceDef.Node.ID.Name)
		}
		methods[name] = method
	}
	if len(methods) == 0 {
		return nil, nil
	}
	return methods, nil
}

func (i *Interpreter) iteratorInterfaceMethodValue(ifaceDef *runtime.InterfaceDefinitionValue, name string) (runtime.Value, bool, error) {
	if ifaceDef == nil || ifaceDef.Node == nil || ifaceDef.Node.ID == nil {
		return nil, false, fmt.Errorf("Iterator interface is not defined")
	}
	for _, sig := range ifaceDef.Node.Signatures {
		if sig == nil || sig.Name == nil || sig.Name.Name != name {
			continue
		}
		if name == "next" {
			return iteratorNextNativeMethod(), true, nil
		}
		if name == "close" {
			return iteratorCloseNativeMethod(), true, nil
		}
		if sig.DefaultImpl == nil {
			return nil, false, nil
		}
		return i.interfaceDefaultMethodValue(ifaceDef, name)
	}
	return nil, false, nil
}

func (i *Interpreter) futureInterfaceMethodDictionary(ifaceDef *runtime.InterfaceDefinitionValue, value runtime.Value) (map[string]runtime.Value, error) {
	if ifaceDef == nil || ifaceDef.Node == nil || ifaceDef.Node.ID == nil {
		return nil, fmt.Errorf("Future interface is not defined")
	}
	methods := make(map[string]runtime.Value)
	for _, sig := range ifaceDef.Node.Signatures {
		if sig == nil || sig.Name == nil {
			continue
		}
		name := sig.Name.Name
		if name == "" || methods[name] != nil {
			continue
		}
		if member, err := i.futureMember(value.(*runtime.FutureValue), ast.NewIdentifier(name)); err == nil && member != nil {
			methods[name] = member
			continue
		}
		if sig.DefaultImpl != nil {
			method, ok, err := i.interfaceDefaultMethodValue(ifaceDef, name)
			if err != nil {
				return nil, err
			}
			if ok {
				methods[name] = method
			}
			continue
		}
		return nil, fmt.Errorf("No method '%s' for interface %s", name, ifaceDef.Node.ID.Name)
	}
	if len(methods) == 0 {
		return nil, nil
	}
	return methods, nil
}

func (i *Interpreter) interfaceMethodDictionaryFromStruct(inst *runtime.StructInstanceValue, ifaceDef *runtime.InterfaceDefinitionValue) (map[string]runtime.Value, error) {
	if inst == nil || ifaceDef == nil || ifaceDef.Node == nil {
		return nil, fmt.Errorf("interface is not defined")
	}
	if !structUsesNamedFieldStorage(inst) {
		return nil, fmt.Errorf("interface requires named struct instance")
	}
	methods := make(map[string]runtime.Value)
	for _, sig := range ifaceDef.Node.Signatures {
		if sig == nil || sig.Name == nil {
			continue
		}
		name := sig.Name.Name
		if name == "" || methods[name] != nil {
			continue
		}
		if val, ok := structNamedFieldValue(inst, name); ok {
			if isCallableValue(val) {
				methods[name] = val
				continue
			}
			return nil, fmt.Errorf("Interface method '%s' is not callable", name)
		}
		if sig.DefaultImpl != nil {
			method, ok, err := i.interfaceDefaultMethodValue(ifaceDef, name)
			if err != nil {
				return nil, err
			}
			if ok {
				methods[name] = method
			}
			continue
		}
		return nil, fmt.Errorf("No method '%s' for interface %s", name, ifaceDef.Node.ID.Name)
	}
	if len(methods) == 0 {
		return nil, nil
	}
	return methods, nil
}

func (i *Interpreter) structImplementsInterfaceByFields(inst *runtime.StructInstanceValue, ifaceDef *runtime.InterfaceDefinitionValue) bool {
	methods, err := i.interfaceMethodDictionaryFromStruct(inst, ifaceDef)
	return err == nil && methods != nil
}

func rangeEndpoint(val runtime.Value) (int, error) {
	switch v := val.(type) {
	case runtime.IntegerValue:
		n, ok := v.ToInt64()
		if !ok {
			return 0, fmt.Errorf("Range endpoint must be within int range")
		}
		return int(n), nil
	case runtime.FloatValue:
		if math.IsNaN(v.Val) || math.IsInf(v.Val, 0) {
			return 0, fmt.Errorf("Range endpoint must be finite")
		}
		return int(math.Trunc(v.Val)), nil
	default:
		// Bytecode slots may hold an unboxed integer for a local endpoint.
		if _, raw, ok := bytecodeRawIntegerValueInfo(val); ok {
			return int(raw), nil
		}
		return 0, fmt.Errorf("range endpoint must be numeric, got %s", val.Kind())
	}
}
