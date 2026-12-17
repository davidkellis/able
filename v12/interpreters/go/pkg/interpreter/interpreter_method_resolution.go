package interpreter

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

type implMethodContext struct {
	implName      string
	interfaceName string
	target        ast.TypeExpression
	methods       map[string]runtime.Value
	// A blanket named implementation can require an ordinary implementation
	// of its own interface for the target type.
	requiresImplicitSelf bool
	// defaultBody marks an interface default method's body, where the
	// receiver is the interface's Self: a call naming one of the interface's
	// methods means the implementation's, not a same-named inherent method.
	defaultBody bool
	// defaultInterfaceArgs maps each default method of the implementation to
	// the arguments of the interface declaring it, by parameter name, in
	// terms of the implementation's own parameters (`impl Iterator U for
	// MapAdapter T U` gives the Iterator defaults T: U).
	defaultInterfaceArgs map[string]map[string]ast.TypeExpression
	// baseDefaults names the methods the implementation takes from a base
	// interface's defaults. A separate implementation of that base for the
	// target supplies them instead, so ordinary lookup decides.
	baseDefaults map[string]bool
}

func (i *Interpreter) invalidateMethodCache() {
	i.methodCacheMu.Lock()
	defer i.methodCacheMu.Unlock()
	i.methodCacheVersion++
	if len(i.methodCache) > 0 {
		i.methodCache = make(map[methodCacheKey]methodCacheEntry)
	}
	if len(i.equalityDispatchCache) > 0 {
		i.equalityDispatchCache = make(map[equalityDispatchCacheKey]equalityDispatchCacheEntry, equalityDispatchCacheInitialEntries)
	}
	if len(i.interfaceImplCache) > 0 {
		i.interfaceImplCache = make(map[interfaceImplCacheKey]interfaceImplCacheEntry)
	}
	if len(i.selectedInterfaceImplCache) > 0 {
		i.selectedInterfaceImplCache = make(map[interfaceImplCacheKey]*selectedInterfaceImplCacheEntry)
	}
	if len(i.interfaceMethodDictionaryCache) > 0 {
		i.interfaceMethodDictionaryCache = make(map[interfaceMethodDictionaryCacheKey]interfaceMethodDictionaryCacheEntry)
	}
	if len(i.iteratorInterfaceMethodDictionaryCache) > 0 {
		i.iteratorInterfaceMethodDictionaryCache = make(map[*runtime.InterfaceDefinitionValue]iteratorInterfaceMethodDictionaryCacheEntry)
	}
	if len(i.interfaceDefaultMethodCache) > 0 {
		i.interfaceDefaultMethodCache = make(map[interfaceDefaultMethodCacheKey]interfaceDefaultMethodCacheEntry)
	}
	if len(i.implTargetMatchCache) > 0 {
		i.implTargetMatchCache = make(map[implTargetMatchCacheKey]bool)
	}
	if i.boundMethodCache != nil && len(i.boundMethodCache) > 0 {
		clear(i.boundMethodCache)
	}
	if i.methodScopeCallableCache != nil && len(i.methodScopeCallableCache) > 0 {
		clear(i.methodScopeCallableCache)
	}
	if i.methodScopeHasCache != nil && len(i.methodScopeHasCache) > 0 {
		clear(i.methodScopeHasCache)
	}
	if len(i.methodSetConstraintResultCache) > 0 {
		i.methodSetConstraintResultCache = make(map[methodSetConstraintResultCacheKey]methodSetConstraintResultCacheEntry)
	}
	if len(i.functionCallConstraintResultCache) > 0 {
		i.functionCallConstraintResultCache = make(map[functionCallConstraintResultCacheKey]functionCallConstraintResultCacheEntry)
	}
	if len(i.propagationErrorCache) > 0 {
		i.propagationErrorCache = make(map[string]bool)
	}
	if len(i.explicitCallTypeBindingCache) > 0 {
		i.explicitCallTypeBindingCacheMu.Lock()
		i.explicitCallTypeBindingCache = make(map[explicitCallTypeBindingCacheKey][]runtime.EnvironmentBinding)
		i.explicitCallTypeBindingCacheMu.Unlock()
	}
	if len(i.callLocalTypeBindingCache) > 0 {
		i.callLocalTypeBindingCacheMu.Lock()
		i.callLocalTypeBindingCache = make(map[callLocalTypeBindingCacheKey][]runtime.EnvironmentBinding)
		i.callLocalTypeBindingCacheMu.Unlock()
	}
	if len(i.reusableBytecodeCallEnvCache) > 0 {
		i.reusableBytecodeCallEnvCacheMu.Lock()
		i.reusableBytecodeCallEnvCache = make(map[reusableBytecodeCallEnvCacheKey]*runtime.Environment)
		i.reusableBytecodeCallEnvCacheMu.Unlock()
	}
	if len(i.callableExplicitRuntimeBindingUsageCache) > 0 {
		i.callableExplicitRuntimeBindingUsageCacheMu.Lock()
		i.callableExplicitRuntimeBindingUsageCache = make(map[ast.Node]bool)
		i.callableExplicitRuntimeBindingUsageCacheMu.Unlock()
	}
	if len(i.functionRuntimeGenericBindingPlanCache) > 0 {
		i.functionRuntimeGenericBindingPlanCacheMu.Lock()
		i.functionRuntimeGenericBindingPlanCache = make(map[*runtime.FunctionValue]*functionRuntimeGenericBindingPlan)
		i.functionRuntimeGenericBindingPlanCacheMu.Unlock()
	}
}

func (i *Interpreter) currentMethodCacheVersion() uint64 {
	if i == nil {
		return 0
	}
	if i.envSingleThread {
		return i.methodCacheVersion
	}
	i.methodCacheMu.RLock()
	defer i.methodCacheMu.RUnlock()
	return i.methodCacheVersion
}

type methodCacheKey struct {
	typeName    string
	methodName  string
	ifaceFilter string
	packageName string
	hostScope   bool
}

type methodCacheEntry struct {
	method runtime.Value
	err    error
}

type interfaceImplCacheKey struct {
	typeName      string
	interfaceName string
	ifaceArgs     typeExpressionSliceKey
	packageName   string
	hostScope     bool
}

type interfaceImplCacheEntry struct {
	ok  bool
	err error
}

type selectedInterfaceImplCacheEntry struct {
	found     bool
	candidate implCandidate
	err       error
}

type interfaceMethodDictionaryCacheKey struct {
	typeName      string
	interfaceName string
	ifaceArgs     typeExpressionSliceKey
	packageName   string
	hostScope     bool
}

type interfaceMethodDictionaryCacheEntry struct {
	methods map[string]runtime.Value
	err     error
}

type boundMethodCacheKey struct {
	receiver      any
	methodName    string
	ifaceFilter   string
	allowInherent bool
	packageName   string
	hostScope     bool
}

const boundMethodCacheMaxEntries = 2048
const boundMethodCacheInitialEntries = boundMethodCacheMaxEntries / 2

type opaqueHostMethodKey string

func boundMethodReceiverKey(receiver runtime.Value) (any, bool) {
	switch r := receiver.(type) {
	case *runtime.HostHandleValue:
		if r == nil || r.HandleType != "IoHandle" && r.HandleType != "ProcHandle" {
			return nil, false
		}
		return opaqueHostMethodKey(r.HandleType), true
	case runtime.StringValue:
		return primitiveMethodCacheKeyString, true
	case *runtime.StringValue:
		if r == nil {
			return nil, false
		}
		return primitiveMethodCacheKeyString, true
	case runtime.BoolValue:
		return primitiveMethodCacheKeyBool, true
	case runtime.CharValue:
		return primitiveMethodCacheKeyChar, true
	case runtime.NilValue:
		return primitiveMethodCacheKeyNil, true
	case *runtime.NilValue:
		if r == nil {
			return nil, false
		}
		return primitiveMethodCacheKeyNil, true
	case runtime.IntegerValue:
		return primitiveMethodCacheKeyForIntegerSuffix(r.TypeSuffix)
	case *runtime.IntegerValue:
		if r == nil {
			return nil, false
		}
		return primitiveMethodCacheKeyForIntegerSuffix(r.TypeSuffix)
	case runtime.FloatValue:
		return primitiveMethodCacheKeyForFloatSuffix(r.TypeSuffix)
	case *runtime.FloatValue:
		if r == nil {
			return nil, false
		}
		return primitiveMethodCacheKeyForFloatSuffix(r.TypeSuffix)
	case *runtime.ArrayValue:
		if r == nil {
			return nil, false
		}
		return r, true
	case *runtime.StructInstanceValue:
		if r == nil {
			return nil, false
		}
		return r, true
	case *runtime.IteratorValue:
		if r == nil {
			return nil, false
		}
		return r, true
	case *runtime.FutureValue:
		if r == nil {
			return nil, false
		}
		return r, true
	case *runtime.HasherValue:
		if r == nil {
			return nil, false
		}
		return r, true
	case *runtime.ErrorValue:
		if r == nil {
			return nil, false
		}
		return r, true
	case *runtime.InterfaceValue:
		if r == nil {
			return nil, false
		}
		return boundMethodReceiverKey(r.Underlying)
	default:
		return nil, false
	}
}

func (i *Interpreter) lookupBoundMethodCache(key boundMethodCacheKey) (runtime.Value, bool) {
	if i == nil {
		return nil, false
	}
	if i.envSingleThread {
		method, ok := i.boundMethodCache[key]
		return method, ok
	}
	i.methodCacheMu.RLock()
	defer i.methodCacheMu.RUnlock()
	method, ok := i.boundMethodCache[key]
	return method, ok
}

func (i *Interpreter) storeBoundMethodCache(key boundMethodCacheKey, method runtime.Value) {
	if i == nil {
		return
	}
	if method == nil {
		return
	}
	if i.envSingleThread {
		if i.boundMethodCache == nil {
			i.boundMethodCache = make(map[boundMethodCacheKey]runtime.Value, boundMethodCacheInitialEntries)
		}
		if len(i.boundMethodCache) >= boundMethodCacheMaxEntries {
			clear(i.boundMethodCache)
		}
		i.boundMethodCache[key] = method
		return
	}
	i.methodCacheMu.Lock()
	defer i.methodCacheMu.Unlock()
	if i.boundMethodCache == nil {
		i.boundMethodCache = make(map[boundMethodCacheKey]runtime.Value, boundMethodCacheInitialEntries)
	}
	if len(i.boundMethodCache) >= boundMethodCacheMaxEntries {
		clear(i.boundMethodCache)
	}
	i.boundMethodCache[key] = method
}

type methodResolutionAccumulator struct {
	singleFunction     *runtime.FunctionValue
	functionCandidates []*runtime.FunctionValue
	singleNative       runtime.Value
	singleNativeKey    string
	nativeCandidates   []runtime.Value
	nativeKeys         []string
}

func (a *methodResolutionAccumulator) count() int {
	if a == nil {
		return 0
	}
	return a.functionCount() + a.nativeCount()
}

func (a *methodResolutionAccumulator) functionCount() int {
	if a == nil {
		return 0
	}
	if len(a.functionCandidates) > 0 {
		return len(a.functionCandidates)
	}
	if a.singleFunction != nil {
		return 1
	}
	return 0
}

func (a *methodResolutionAccumulator) nativeCount() int {
	if a == nil {
		return 0
	}
	if len(a.nativeCandidates) > 0 {
		return len(a.nativeCandidates)
	}
	if a.singleNative != nil {
		return 1
	}
	return 0
}

func (a *methodResolutionAccumulator) hasFunction(fn *runtime.FunctionValue) bool {
	if fn == nil {
		return false
	}
	if a.singleFunction == fn {
		return true
	}
	for _, existing := range a.functionCandidates {
		if existing == fn {
			return true
		}
	}
	return false
}

func (a *methodResolutionAccumulator) hasNativeKey(key string) bool {
	if key == "" {
		return false
	}
	if a.singleNativeKey == key {
		return true
	}
	for _, existing := range a.nativeKeys {
		if existing == key {
			return true
		}
	}
	return false
}

func (a *methodResolutionAccumulator) addNativeCandidate(key string, candidate runtime.Value) {
	if key != "" {
		if a.hasNativeKey(key) {
			return
		}
		if len(a.nativeCandidates) > 0 {
			a.nativeKeys = append(a.nativeKeys, key)
		}
	}
	if len(a.nativeCandidates) > 0 {
		a.nativeCandidates = append(a.nativeCandidates, candidate)
		return
	}
	if a.singleNative == nil {
		a.singleNative = candidate
		a.singleNativeKey = key
		return
	}
	a.nativeCandidates = append(a.nativeCandidates, a.singleNative, candidate)
	if a.singleNativeKey != "" {
		a.nativeKeys = append(a.nativeKeys, a.singleNativeKey)
	}
	if key != "" {
		a.nativeKeys = append(a.nativeKeys, key)
	}
	a.singleNative = nil
	a.singleNativeKey = ""
}

func (a *methodResolutionAccumulator) addFunctionCandidate(fn *runtime.FunctionValue) {
	if fn == nil {
		return
	}
	if len(a.functionCandidates) > 0 {
		if a.hasFunction(fn) {
			return
		}
		a.functionCandidates = append(a.functionCandidates, fn)
		return
	}
	if a.singleFunction == nil {
		a.singleFunction = fn
		return
	}
	if a.singleFunction == fn {
		return
	}
	a.functionCandidates = append(a.functionCandidates, a.singleFunction, fn)
	a.singleFunction = nil
}

func (a *methodResolutionAccumulator) addCallable(funcName string, method runtime.Value, privacyContext string, lexical bool) error {
	switch fn := method.(type) {
	case *runtime.FunctionValue:
		if fn == nil {
			return nil
		}
		if fnDecl, ok := fn.Declaration.(*ast.FunctionDefinition); ok && fnDecl != nil && fnDecl.IsPrivate && !lexical {
			name := privacyContext
			if name == "" {
				name = "<unknown>"
			}
			return fmt.Errorf("Method '%s' on %s is private", funcName, name)
		}
		a.addFunctionCandidate(fn)
	case *runtime.FunctionOverloadValue:
		if fn == nil {
			return nil
		}
		for _, entry := range fn.Overloads {
			if entry == nil {
				continue
			}
			if err := a.addCallable(funcName, entry, privacyContext, lexical); err != nil {
				return err
			}
		}
	case runtime.NativeFunctionValue:
		key := fn.Name
		if key == "" {
			key = fmt.Sprintf("%p", &fn)
		}
		a.addNativeCandidate(key, fn)
	case *runtime.NativeFunctionValue:
		if fn == nil {
			return nil
		}
		key := fn.Name
		if key == "" {
			key = fmt.Sprintf("%p", fn)
		}
		a.addNativeCandidate(key, *fn)
	case runtime.NativeBoundMethodValue:
		key := fn.Method.Name
		if key == "" {
			key = fmt.Sprintf("%p", &fn)
		}
		a.addNativeCandidate(key, fn.Method)
	case *runtime.NativeBoundMethodValue:
		if fn == nil {
			return nil
		}
		key := fn.Method.Name
		if key == "" {
			key = fmt.Sprintf("%p", fn)
		}
		a.addNativeCandidate(key, fn.Method)
	}
	return nil
}

func (i *Interpreter) resolveMethodFromPool(env *runtime.Environment, funcName string, receiver runtime.Value, ifaceFilter string) (runtime.Value, error) {
	callable, found, err := i.resolveMethodCallableFromPool(env, funcName, receiver, ifaceFilter)
	if err != nil || !found {
		return nil, err
	}
	bound, ok := bindMemberMethodTemplate(receiver, callable)
	if !ok {
		return nil, nil
	}
	return bound, nil
}

func (i *Interpreter) resolveMethodCallableFromPool(env *runtime.Environment, funcName string, receiver runtime.Value, ifaceFilter string) (runtime.Value, bool, error) {
	callable, found, err := i.resolveMethodCallableFromPoolIn(env, funcName, receiver, ifaceFilter)
	if err == nil && !found && env != nil && i.currentPackage != "" && i.packageNameForEnvironment(env) != i.currentPackage {
		// Generic library code (an Iterable default in able.core.iteration)
		// calls methods on values whose types its own package cannot see. The
		// method is the one visible where the program bound those types: look
		// it up from the program's package, as host-scope calls already do
		// after initialization.
		return i.resolveMethodCallableFromPoolIn(nil, funcName, receiver, ifaceFilter)
	}
	return callable, found, err
}

func (i *Interpreter) resolveMethodCallableFromPoolIn(env *runtime.Environment, funcName string, receiver runtime.Value, ifaceFilter string) (runtime.Value, bool, error) {
	packageName := i.packageNameForEnvironment(env)
	acc := methodResolutionAccumulator{}
	cacheReceiver, cacheableReceiver := boundMethodReceiverKey(receiver)
	primitiveReceiver := isPrimitiveReceiver(receiver)
	var implCtx *implMethodContext
	if env != nil {
		if data := i.runtimeDataFromEnv(env); data != nil {
			if ctx, ok := data.(*implMethodContext); ok && ctx != nil && ctx.target != nil && receiver != nil {
				implCtx = ctx
			}
		}
	}
	hasImplMethodContext := implCtx != nil
	_, _, scopedName := i.lookupMethodScopeCallable(env, funcName)
	blockImports := i.blockMethodImports(env)
	scopedName = scopedName || blockImports != nil
	if cacheableReceiver && !hasImplMethodContext && primitiveReceiver && !scopedName {
		earlyCacheKey := boundMethodCacheKey{
			packageName:   packageName,
			hostScope:     i.currentPackage == "",
			receiver:      cacheReceiver,
			methodName:    funcName,
			ifaceFilter:   ifaceFilter,
			allowInherent: true,
		}
		if cached, ok := i.lookupBoundMethodCache(earlyCacheKey); ok {
			return cached, true, nil
		}
		if callable, found, err := i.resolvePrimitiveInterfaceMethodCallable(receiver, funcName, ifaceFilter); err != nil || found {
			if err != nil {
				return nil, false, err
			}
			i.storeBoundMethodCache(earlyCacheKey, callable)
			return callable, true, nil
		}
	}
	var info typeInfo
	var hasInfo bool
	infoLoaded := false
	receiverTypeName, hasReceiverTypeName := methodReceiverNominalTypeName(receiver)
	var scopeCallable runtime.Value
	var scopeFilter functionScopeFilter
	nameInScope := false
	// Inherent methods are filtered per method set by visibility (§9.4), not
	// by whether their names are in scope.
	allowInherent := true
	if !primitiveReceiver && env != nil {
		if val, filter, ok := i.lookupMethodScopeCallable(env, funcName); ok {
			nameInScope = true
			scopeCallable = val
			scopeFilter = filter
		}
	}
	cacheKey := boundMethodCacheKey{
		packageName:   packageName,
		hostScope:     i.currentPackage == "",
		receiver:      cacheReceiver,
		methodName:    funcName,
		ifaceFilter:   ifaceFilter,
		allowInherent: allowInherent,
	}

	inherentFilter := i.dynamicInherentMethodScopeFilter(env, funcName, scopeFilter)
	if implCtx != nil {
		fromImpl := func() (runtime.Value, bool, error) {
			if ifaceFilter == "" || ifaceFilter == implCtx.interfaceName {
				if method := implCtx.methods[funcName]; method != nil && !implCtx.baseDefaults[funcName] {
					matchesTarget, decided := i.implContextTargetMatchesReceiverNominal(implCtx.target, receiverTypeName, hasReceiverTypeName)
					if !decided {
						i.ensureMethodReceiverTypeInfo(receiver, &info, &hasInfo, &infoLoaded)
						matchesTarget = i.implContextTargetMatchesReceiver(implCtx.target, receiver, info, hasInfo)
					}
					if matchesTarget {
						if callable, ok := i.selectUfcsCallable(method, receiver, true, functionScopeFilter{}); ok {
							if err := i.checkPrivateMethodFrom(packageName, funcName, implCtx.implName, callable); err != nil {
								return nil, false, err
							}
							return callable, true, nil
						}
					}
				}
			}
			return nil, false, nil
		}
		if implCtx.defaultBody {
			// A default body calls through the interface view of self (spec 10.3.4).
			if callable, found, err := fromImpl(); err != nil || found {
				return callable, found, err
			}
		}
		// Inside an impl method body, plain member syntax on the concrete
		// receiver should still prefer an inherent method with the same name.
		// This avoids impl methods that forward to inherent methods (for example,
		// operator trait impls delegating to an inherent method) recursively
		// re-entering the impl method itself.
		if ifaceFilter == "" && allowInherent && hasReceiverTypeName {
			for _, name := range i.canonicalTypeNames(receiverTypeName) {
				if bucket, ok := i.inherentMethods[name]; ok {
					if method := i.visibleInherentCallable(bucket[funcName], name, packageName, blockImports); method != nil {
						if callable, ok := i.selectUfcsCallable(method, receiver, true, inherentFilter); ok {
							if err := i.checkPrivateMethodFrom(packageName, funcName, name, callable); err != nil {
								return nil, false, err
							}
							return callable, true, nil
						}
					}
				}
			}
		} else if ifaceFilter == "" && allowInherent && i.ensureMethodReceiverTypeInfo(receiver, &info, &hasInfo, &infoLoaded) {
			for _, name := range i.canonicalTypeNames(info.name) {
				if bucket, ok := i.inherentMethods[name]; ok {
					if method := i.visibleInherentCallable(bucket[funcName], name, packageName, blockImports); method != nil {
						if callable, ok := i.selectUfcsCallable(method, receiver, true, inherentFilter); ok {
							if err := i.checkPrivateMethodFrom(packageName, funcName, name, callable); err != nil {
								return nil, false, err
							}
							return callable, true, nil
						}
					}
				}
			}
		}
		// A named implementation is never implicit, in its own body too
		// (§10.3.5, no self-use): its receiver's methods resolve as anywhere
		// else, unless a designation in effect selects it.
		if !implCtx.defaultBody && !implCtx.requiresImplicitSelf && implCtx.implName == "" {
			if callable, found, err := fromImpl(); err != nil || found {
				return callable, found, err
			}
		}
	}
	if cacheableReceiver && !hasImplMethodContext && !scopedName {
		if cached, ok := i.lookupBoundMethodCache(cacheKey); ok {
			return cached, true, nil
		}
	}

	if i.ensureMethodReceiverTypeInfo(receiver, &info, &hasInfo, &infoLoaded) {
		if allowInherent {
			for _, name := range i.canonicalTypeNames(info.name) {
				if bucket, ok := i.inherentMethods[name]; ok {
					if method := i.visibleInherentCallable(bucket[funcName], name, packageName, blockImports); method != nil {
						if callable, ok := i.selectUfcsCallable(method, receiver, true, inherentFilter); ok {
							if err := acc.addCallable(funcName, callable, name, i.declaredInPackage(callable, packageName)); err != nil {
								return nil, false, err
							}
						}
					}
				}
			}
		}
		existing := acc.count()
		if method, err := i.findMethodInLexicalOrHostScope(info, funcName, ifaceFilter, packageName); err == nil && method != nil {
			if callable, ok := i.selectUfcsCallable(method, receiver, true, functionScopeFilter{}); ok {
				if err := acc.addCallable(funcName, callable, info.name, i.declaredInPackage(callable, packageName)); err != nil {
					return nil, false, err
				}
			}
		} else if err != nil {
			if existing == 0 {
				return nil, false, err
			}
		}
		if acc.count() == 0 && i.compiledInstanceMethodFn != nil {
			if method, found := i.compiledInstanceMethodFn(info.name, funcName); found && method != nil {
				if err := acc.addCallable(funcName, method, info.name, false); err != nil {
					return nil, false, err
				}
			}
		}
		if acc.count() == 0 && i.interfaceMethodResolver != nil {
			if ifaceFilter != "" {
				if resolved, found := i.interfaceMethodResolver(receiver, ifaceFilter, funcName); found && resolved != nil {
					if err := acc.addCallable(funcName, resolved, info.name, false); err != nil {
						return nil, false, err
					}
				}
			}
		}
		if acc.count() == 0 && i.compiledInterfaceMemberFn != nil {
			if resolved, found := i.compiledInterfaceMemberFn(receiver, funcName); found && resolved != nil {
				if err := acc.addCallable(funcName, resolved, info.name, false); err != nil {
					return nil, false, err
				}
			}
		}
	}

	hasMethodCandidate := acc.count() > 0

	if primitiveReceiver && env != nil {
		if val, filter, ok := i.lookupMethodScopeCallable(env, funcName); ok {
			nameInScope = true
			scopeCallable = val
			scopeFilter = filter
		}
	}

	// A host builtin in scope (such as `same`) never competes with the
	// receiver's own method of that name.
	if _, native := scopeCallable.(*runtime.NativeFunctionValue); native && hasMethodCandidate {
		scopeCallable = nil
	}
	if env != nil && nameInScope {
		if scopeCallable != nil {
			if callable, ok := i.selectUfcsCallable(scopeCallable, receiver, false, scopeFilter); ok {
				// Lexical lookup already enforces import visibility. A private function
				// in that scope (or an explicitly passed value) remains callable via UFCS.
				if err := acc.addCallable(funcName, callable, "", true); err != nil {
					return nil, false, err
				}
				i.preferNamedFunction(&acc, callable, i.methodReceiverTypeName(receiver, receiverTypeName, hasReceiverTypeName, &info, &hasInfo, &infoLoaded))
			}
		}
	}

	if acc.functionCount() > 0 && acc.nativeCount() > 0 {
		return nil, false, fmt.Errorf("Ambiguous overload for %s", funcName)
	}
	canStoreBoundCache := cacheableReceiver && !hasImplMethodContext && !scopedName && (!primitiveReceiver || hasMethodCandidate)
	if acc.functionCount() > 0 {
		var callable runtime.Value
		switch {
		case len(acc.functionCandidates) > 1:
			callable = &runtime.FunctionOverloadValue{Overloads: acc.functionCandidates}
		case len(acc.functionCandidates) == 1:
			callable = acc.functionCandidates[0]
		default:
			callable = acc.singleFunction
		}
		if callable == nil {
			return nil, false, nil
		}
		callable = i.preserveDynamicMethodReference(env, funcName, callable, scopeFilter)
		if canStoreBoundCache {
			i.storeBoundMethodCache(cacheKey, callable)
		}
		return callable, true, nil
	}
	if acc.nativeCount() > 0 {
		if acc.nativeCount() > 1 {
			return nil, false, fmt.Errorf("Ambiguous overload for %s", funcName)
		}
		var callable runtime.Value
		if len(acc.nativeCandidates) == 1 {
			callable = acc.nativeCandidates[0]
		} else {
			callable = acc.singleNative
		}
		if canStoreBoundCache {
			i.storeBoundMethodCache(cacheKey, callable)
		}
		return callable, true, nil
	}
	return nil, false, nil
}

type functionScopeFilter struct {
	enabled   bool
	single    *runtime.FunctionValue
	overloads []*runtime.FunctionValue
}

func functionScopeFilterFromValue(scope runtime.Value) functionScopeFilter {
	switch v := scope.(type) {
	case *runtime.FunctionValue:
		if v != nil {
			return functionScopeFilter{enabled: true, single: v}
		}
	case *runtime.FunctionOverloadValue:
		if v != nil && len(v.Overloads) > 0 {
			return functionScopeFilter{enabled: true, overloads: v.Overloads}
		}
	}
	return functionScopeFilter{}
}

func (f functionScopeFilter) contains(fn *runtime.FunctionValue) bool {
	if !f.enabled {
		return true
	}
	if fn == nil {
		return false
	}
	if f.single != nil {
		return f.single == fn
	}
	for _, candidate := range f.overloads {
		if candidate == fn {
			return true
		}
	}
	return false
}

func (i *Interpreter) selectUfcsCallable(method runtime.Value, receiver runtime.Value, requireSelf bool, scopeFilter functionScopeFilter) (runtime.Value, bool) {
	switch fn := method.(type) {
	case *runtime.FunctionValue:
		if !scopeFilter.contains(fn) {
			return nil, false
		}
		if (!requireSelf || functionExpectsSelf(fn)) && i.functionFirstParamMatches(fn, receiver) {
			if !requireSelf && fn.TypeQualified {
				return nil, false
			}
			if !i.methodTargetMatchesReceiver(fn, receiver) {
				return nil, false
			}
			return fn, true
		}
		return nil, false
	case *runtime.FunctionOverloadValue:
		filtered := make([]*runtime.FunctionValue, 0, len(fn.Overloads))
		for _, entry := range fn.Overloads {
			if entry == nil {
				continue
			}
			if !scopeFilter.contains(entry) {
				continue
			}
			if !requireSelf && entry.TypeQualified {
				continue
			}
			if requireSelf && !functionExpectsSelf(entry) {
				continue
			}
			if !i.functionFirstParamMatches(entry, receiver) {
				continue
			}
			if !i.methodTargetMatchesReceiver(entry, receiver) {
				continue
			}
			filtered = append(filtered, entry)
		}
		if len(filtered) > 1 {
			targetFiltered := make([]*runtime.FunctionValue, 0, len(filtered))
			for _, entry := range filtered {
				if i.methodTargetMatchesReceiver(entry, receiver) {
					targetFiltered = append(targetFiltered, entry)
				}
			}
			if len(targetFiltered) == 1 {
				return targetFiltered[0], true
			}
			if len(targetFiltered) > 0 {
				filtered = targetFiltered
			}
		}
		if len(filtered) > 1 {
			if recvType := i.typeExpressionFromValue(receiver); recvType != nil {
				narrowed := make([]*runtime.FunctionValue, 0, len(filtered))
				for _, entry := range filtered {
					if def, ok := entry.Declaration.(*ast.FunctionDefinition); ok && def != nil {
						if len(def.Params) > 0 && def.Params[0] != nil && def.Params[0].ParamType != nil {
							if typeExpressionsEqual(def.Params[0].ParamType, recvType) {
								narrowed = append(narrowed, entry)
							}
						}
					}
				}
				if len(narrowed) == 1 {
					return narrowed[0], true
				}
				if len(narrowed) > 0 {
					filtered = narrowed
				}
			}
		}
		if len(filtered) == 0 {
			return nil, false
		}
		if len(filtered) == 1 {
			return filtered[0], true
		}
		return &runtime.FunctionOverloadValue{Overloads: filtered}, true
	case runtime.NativeFunctionValue:
		if requireSelf {
			return fn, true
		}
		if fn.Arity <= 0 {
			return nil, false
		}
		adjusted := fn
		adjusted.Arity--
		return runtime.NativeBoundMethodValue{Receiver: receiver, Method: adjusted}, true
	case *runtime.NativeFunctionValue:
		if fn == nil {
			return nil, false
		}
		if requireSelf {
			return fn, true
		}
		if fn.Arity <= 0 {
			return nil, false
		}
		adjusted := *fn
		adjusted.Arity--
		return runtime.NativeBoundMethodValue{Receiver: receiver, Method: adjusted}, true
	default:
		return nil, false
	}
}

func checkPrivateMethod(funcName, context string, callable runtime.Value) error {
	name := context
	if name == "" {
		name = "<unknown>"
	}
	switch fn := callable.(type) {
	case *runtime.FunctionValue:
		if fn == nil {
			return nil
		}
		if def, ok := fn.Declaration.(*ast.FunctionDefinition); ok && def != nil && def.IsPrivate {
			return fmt.Errorf("Method '%s' on %s is private", funcName, name)
		}
	case *runtime.FunctionOverloadValue:
		if fn == nil {
			return nil
		}
		for _, entry := range fn.Overloads {
			if entry == nil {
				continue
			}
			if def, ok := entry.Declaration.(*ast.FunctionDefinition); ok && def != nil && def.IsPrivate {
				return fmt.Errorf("Method '%s' on %s is private", funcName, name)
			}
		}
	}
	return nil
}

func functionExpectsSelf(fn *runtime.FunctionValue) bool {
	if fn == nil {
		return false
	}
	decl, ok := fn.Declaration.(*ast.FunctionDefinition)
	return ok && functionDefinitionExpectsSelf(decl)
}

func (i *Interpreter) functionFirstParamMatches(fn *runtime.FunctionValue, receiver runtime.Value) bool {
	if fn == nil || fn.Declaration == nil {
		return false
	}
	switch decl := fn.Declaration.(type) {
	case *ast.FunctionDefinition:
		if decl.IsMethodShorthand {
			return true
		}
		if len(decl.Params) == 0 {
			return false
		}
		first := decl.Params[0]
		if first == nil {
			return false
		}
		if first.ParamType == nil {
			return true
		}
		return i.matchesType(first.ParamType, receiver)
	case *ast.LambdaExpression:
		if len(decl.Params) == 0 {
			return false
		}
		first := decl.Params[0]
		if first == nil {
			return false
		}
		if first.ParamType == nil {
			return true
		}
		return i.matchesType(first.ParamType, receiver)
	default:
		return false
	}
}
