package interpreter

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

var reexportedSymbols = map[string]string{
	"able.collections.array.Array":        "able.kernel.Array",
	"able.collections.range.Range":        "able.kernel.Range",
	"able.collections.range.RangeFactory": "able.kernel.RangeFactory",
	"able.core.numeric.Ratio":             "able.kernel.Ratio",
	"able.concurrency.Channel":            "able.kernel.Channel",
	"able.concurrency.Mutex":              "able.kernel.Mutex",
	"able.concurrency.Awaitable":          "able.kernel.Awaitable",
	"able.concurrency.AwaitWaker":         "able.kernel.AwaitWaker",
	"able.concurrency.AwaitRegistration":  "able.kernel.AwaitRegistration",
}

func isPrivateSymbol(val runtime.Value) bool {
	switch v := val.(type) {
	case *runtime.FunctionValue, *runtime.FunctionOverloadValue:
		if fn := firstFunction(v); fn != nil {
			if def, ok := fn.Declaration.(*ast.FunctionDefinition); ok {
				return def.IsPrivate
			}
		}
	case *runtime.StructDefinitionValue:
		return v.Node != nil && v.Node.IsPrivate
	case runtime.StructDefinitionValue:
		return v.Node != nil && v.Node.IsPrivate
	case *runtime.InterfaceDefinitionValue:
		return v.Node != nil && v.Node.IsPrivate
	case runtime.InterfaceDefinitionValue:
		return v.Node != nil && v.Node.IsPrivate
	case *runtime.UnionDefinitionValue:
		return v.Node != nil && v.Node.IsPrivate
	case runtime.UnionDefinitionValue:
		return v.Node != nil && v.Node.IsPrivate
	case runtime.ImplementationNamespaceValue:
		return v.IsPrivate
	case *runtime.ImplementationNamespaceValue:
		return v != nil && v.IsPrivate
	}
	return false
}

func importPrivacyError(name string, val runtime.Value) error {
	switch v := val.(type) {
	case *runtime.FunctionValue, *runtime.FunctionOverloadValue:
		if fn := firstFunction(v); fn != nil {
			if def, ok := fn.Declaration.(*ast.FunctionDefinition); ok && def.IsPrivate {
				return fmt.Errorf("Import error: function '%s' is private", name)
			}
		}
	case *runtime.StructDefinitionValue:
		if v.Node != nil && v.Node.IsPrivate {
			return fmt.Errorf("Import error: struct '%s' is private", name)
		}
	case runtime.StructDefinitionValue:
		if v.Node != nil && v.Node.IsPrivate {
			return fmt.Errorf("Import error: struct '%s' is private", name)
		}
	case *runtime.InterfaceDefinitionValue:
		if v.Node != nil && v.Node.IsPrivate {
			return fmt.Errorf("Import error: interface '%s' is private", name)
		}
	case runtime.InterfaceDefinitionValue:
		if v.Node != nil && v.Node.IsPrivate {
			return fmt.Errorf("Import error: interface '%s' is private", name)
		}
	case *runtime.UnionDefinitionValue:
		if v.Node != nil && v.Node.IsPrivate {
			return fmt.Errorf("Import error: union '%s' is private", name)
		}
	case runtime.UnionDefinitionValue:
		if v.Node != nil && v.Node.IsPrivate {
			return fmt.Errorf("Import error: union '%s' is private", name)
		}
	case runtime.ImplementationNamespaceValue:
		if v.IsPrivate {
			return fmt.Errorf("Import error: implementation '%s' is private", name)
		}
	case *runtime.ImplementationNamespaceValue:
		if v != nil && v.IsPrivate {
			return fmt.Errorf("Import error: implementation '%s' is private", name)
		}
	}
	return fmt.Errorf("Import error: symbol '%s' is private", name)
}

func dynImportPrivacyError(name string, val runtime.Value) error {
	switch v := val.(type) {
	case *runtime.FunctionValue, *runtime.FunctionOverloadValue:
		if fn := firstFunction(v); fn != nil {
			if def, ok := fn.Declaration.(*ast.FunctionDefinition); ok && def.IsPrivate {
				return fmt.Errorf("dynimport error: function '%s' is private", name)
			}
		}
	case *runtime.StructDefinitionValue:
		if v.Node != nil && v.Node.IsPrivate {
			return fmt.Errorf("dynimport error: struct '%s' is private", name)
		}
	case runtime.StructDefinitionValue:
		if v.Node != nil && v.Node.IsPrivate {
			return fmt.Errorf("dynimport error: struct '%s' is private", name)
		}
	case *runtime.InterfaceDefinitionValue:
		if v.Node != nil && v.Node.IsPrivate {
			return fmt.Errorf("dynimport error: interface '%s' is private", name)
		}
	case runtime.InterfaceDefinitionValue:
		if v.Node != nil && v.Node.IsPrivate {
			return fmt.Errorf("dynimport error: interface '%s' is private", name)
		}
	case *runtime.UnionDefinitionValue:
		if v.Node != nil && v.Node.IsPrivate {
			return fmt.Errorf("dynimport error: union '%s' is private", name)
		}
	case runtime.UnionDefinitionValue:
		if v.Node != nil && v.Node.IsPrivate {
			return fmt.Errorf("dynimport error: union '%s' is private", name)
		}
	case runtime.ImplementationNamespaceValue:
		if v.IsPrivate {
			return fmt.Errorf("dynimport error: implementation '%s' is private", name)
		}
	case *runtime.ImplementationNamespaceValue:
		if v != nil && v.IsPrivate {
			return fmt.Errorf("dynimport error: implementation '%s' is private", name)
		}
	}
	return fmt.Errorf("dynimport error: symbol '%s' is private", name)
}

func copyPublicSymbols(bucket map[string]runtime.Value) map[string]runtime.Value {
	public := make(map[string]runtime.Value)
	for name, val := range bucket {
		if isPrivateSymbol(val) {
			continue
		}
		public[name] = val
	}
	return public
}

func addReexportsToEnv(i *Interpreter, pkg string, env *runtime.Environment) {
	prefix := pkg + "."
	for fq, target := range reexportedSymbols {
		if !strings.HasPrefix(fq, prefix) {
			continue
		}
		name := strings.TrimPrefix(fq, prefix)
		val, err := i.global.Get(target)
		if err != nil || val == nil {
			continue
		}
		i.defineInEnv(env, name, val)
		defineStructBinding(env, name, val)
	}
}

func addReexportsToSymbols(i *Interpreter, pkg string, symbols map[string]runtime.Value) {
	prefix := pkg + "."
	for fq, target := range reexportedSymbols {
		if !strings.HasPrefix(fq, prefix) {
			continue
		}
		name := strings.TrimPrefix(fq, prefix)
		if _, exists := symbols[name]; exists {
			continue
		}
		val, err := i.global.Get(target)
		if err != nil || val == nil {
			continue
		}
		symbols[name] = val
	}
}

func resolveReexportedSymbol(i *Interpreter, pkg, name string) (runtime.Value, bool) {
	target, ok := reexportedSymbols[pkg+"."+name]
	if !ok {
		return nil, false
	}
	val, err := i.global.Get(target)
	if err != nil || val == nil {
		return nil, false
	}
	return val, true
}

func defineStructBinding(env *runtime.Environment, name string, val runtime.Value) {
	if env == nil || name == "" || val == nil {
		return
	}
	switch v := val.(type) {
	case *runtime.StructDefinitionValue:
		env.DefineStruct(name, v)
	case runtime.StructDefinitionValue:
		env.DefineStruct(name, &v)
	}
}

func (i *Interpreter) evaluateImportStatement(imp *ast.ImportStatement, env *runtime.Environment) (runtime.Value, error) {
	return i.processImport(imp.PackagePath, imp.IsWildcard, imp.Selectors, imp.Alias, env, false)
}

func (i *Interpreter) evaluateDynImportStatement(imp *ast.DynImportStatement, env *runtime.Environment) (runtime.Value, error) {
	return i.processImport(imp.PackagePath, imp.IsWildcard, imp.Selectors, imp.Alias, env, true)
}

func (i *Interpreter) processImport(packagePath []*ast.Identifier, isWildcard bool, selectors []*ast.ImportSelector, alias *ast.Identifier, env *runtime.Environment, dynamic bool) (result runtime.Value, err error) {
	pkgParts := identifiersToStrings(packagePath)
	pkgName := strings.Join(pkgParts, ".")
	defer func() {
		if err == nil {
			i.recordImplementationImport(i.packageNameForEnvironment(env), pkgName)
			i.recordMethodSetImport(env, pkgName)
		}
	}()

	if dynamic {
		return i.processDynImport(pkgName, pkgParts, isWildcard, selectors, alias, env)
	}
	bindImport := func(name string, value runtime.Value) error {
		if name == "" {
			return nil
		}
		if existing, ok := env.LookupInCurrentScope(name); ok &&
			(namedImplementationNamespaceValue(existing) || namedImplementationNamespaceValue(value)) {
			if sameNamedImplementationNamespace(existing, value) {
				return nil
			}
			return fmt.Errorf("Import error: named implementation binding '%s' conflicts with an existing import; use a selector alias", name)
		}
		i.defineInEnv(env, name, value)
		defineStructBinding(env, name, value)
		return nil
	}

	if alias != nil && !isWildcard && len(selectors) == 0 {
		bucket, ok := i.packageRegistry[pkgName]
		if !ok {
			return nil, fmt.Errorf("Import error: package '%s' not found", pkgName)
		}
		public := copyPublicSymbols(bucket)
		meta := i.getPackageMeta(pkgName, pkgParts)
		i.defineInEnv(env, alias.Name, runtime.PackageValue{
			Name:        pkgName,
			NamePath:    meta.namePath,
			IdentityKey: bytecodePackageIdentityKey(pkgName, meta.namePath),
			IsPrivate:   meta.isPrivate,
			Public:      public,
		})
		return runtime.NilValue{}, nil
	}

	if isWildcard {
		bucket, ok := i.packageRegistry[pkgName]
		if !ok {
			return nil, fmt.Errorf("Import error: package '%s' not found", pkgName)
		}
		for name, val := range bucket {
			if isPrivateSymbol(val) {
				continue
			}
			if err := bindImport(name, val); err != nil {
				return nil, err
			}
		}
		addReexportsToEnv(i, pkgName, env)
		return runtime.NilValue{}, nil
	}

	if len(selectors) > 0 {
		for _, sel := range selectors {
			if sel == nil || sel.Name == nil {
				return nil, fmt.Errorf("Import selector missing name")
			}
			original := sel.Name.Name
			aliasName := original
			if sel.Alias != nil {
				aliasName = sel.Alias.Name
			}
			val, err := i.lookupImportSymbol(pkgName, original)
			if err != nil {
				if aliasDef, ok := i.typeAliases[original]; ok {
					if aliasDef == nil {
						continue
					}
					if aliasDef.IsPrivate {
						return nil, fmt.Errorf("Import error: type alias '%s' is private", original)
					}
					if aliasName != "" && aliasName != original {
						clone := *aliasDef
						clone.ID = ast.ID(aliasName)
						i.setTypeAlias(aliasName, &clone)
					}
					continue
				}
				return nil, err
			}
			if isPrivateSymbol(val) {
				return nil, importPrivacyError(original, val)
			}
			if existing, exists := env.LookupInCurrentScope(aliasName); exists && !i.dynamicDefinitionMode {
				if namedImplementationNamespaceValue(existing) || namedImplementationNamespaceValue(val) {
					if sameNamedImplementationNamespace(existing, val) {
						continue
					}
					return nil, fmt.Errorf("Import error: named implementation binding '%s' conflicts with an existing import; use a selector alias", aliasName)
				}
				continue
			}
			if err := bindImport(aliasName, val); err != nil {
				return nil, err
			}
		}
		return runtime.NilValue{}, nil
	}

	if pkgName != "" && alias == nil {
		bucket, ok := i.packageRegistry[pkgName]
		if !ok {
			return nil, fmt.Errorf("Import error: package '%s' not found", pkgName)
		}
		public := copyPublicSymbols(bucket)
		addReexportsToSymbols(i, pkgName, public)
		meta := i.getPackageMeta(pkgName, pkgParts)
		aliasName := pkgName
		if len(pkgParts) > 0 {
			aliasName = pkgParts[len(pkgParts)-1]
		}
		i.defineInEnv(env, aliasName, runtime.PackageValue{
			Name:        pkgName,
			NamePath:    meta.namePath,
			IdentityKey: bytecodePackageIdentityKey(pkgName, meta.namePath),
			IsPrivate:   meta.isPrivate,
			Public:      public,
		})
	}

	return runtime.NilValue{}, nil
}

func namedImplementationNamespaceValue(value runtime.Value) bool {
	switch namespace := value.(type) {
	case runtime.ImplementationNamespaceValue:
		return namespace.Name != nil && namespace.Name.Name != ""
	case *runtime.ImplementationNamespaceValue:
		return namespace != nil && namespace.Name != nil && namespace.Name.Name != ""
	default:
		return false
	}
}

// Static imports may reach the same declaration through several re-export
// paths. Same-spelled declarations from different packages remain distinct.
func sameNamedImplementationNamespace(left, right runtime.Value) bool {
	namespace := func(value runtime.Value) (runtime.ImplementationNamespaceValue, bool) {
		switch value := value.(type) {
		case runtime.ImplementationNamespaceValue:
			return value, value.Name != nil
		case *runtime.ImplementationNamespaceValue:
			if value != nil {
				return *value, value.Name != nil
			}
		}
		return runtime.ImplementationNamespaceValue{}, false
	}
	a, aOK := namespace(left)
	b, bOK := namespace(right)
	return aOK && bOK && a.Name == b.Name && a.InterfaceName == b.InterfaceName &&
		a.TargetType == b.TargetType && a.IsPrivate == b.IsPrivate
}

func (i *Interpreter) processDynImport(pkgName string, pkgParts []string, isWildcard bool, selectors []*ast.ImportSelector, alias *ast.Identifier, env *runtime.Environment) (runtime.Value, error) {
	bucket, ok := i.packageRegistry[pkgName]
	if !ok {
		if isWildcard {
			return nil, fmt.Errorf("dynimport error: package '%s' not found", pkgName)
		}
		if len(selectors) > 0 {
			for _, sel := range selectors {
				if sel == nil || sel.Name == nil {
					return nil, fmt.Errorf("dynimport selector missing name")
				}
				original := sel.Name.Name
				aliasName := original
				if sel.Alias != nil {
					aliasName = sel.Alias.Name
				}
				if env.HasInCurrentScope(aliasName) && !i.dynamicDefinitionMode {
					continue
				}
				i.defineInEnv(env, aliasName, runtime.DynRefValue{Package: pkgName, Name: original})
			}
			return runtime.NilValue{}, nil
		}
		if alias != nil {
			i.defineInEnv(env, alias.Name, runtime.DynPackageValue{
				Name:        pkgName,
				NamePath:    append([]string{}, pkgParts...),
				IdentityKey: bytecodePackageIdentityKey(pkgName, pkgParts),
				IsPrivate:   false,
			})
			return runtime.NilValue{}, nil
		}
		if pkgName != "" && alias == nil {
			aliasName := pkgName
			if len(pkgParts) > 0 {
				aliasName = pkgParts[len(pkgParts)-1]
			}
			i.defineInEnv(env, aliasName, runtime.DynPackageValue{
				Name:        pkgName,
				NamePath:    append([]string{}, pkgParts...),
				IdentityKey: bytecodePackageIdentityKey(pkgName, pkgParts),
				IsPrivate:   false,
			})
		}
		return runtime.NilValue{}, nil
	}

	if alias != nil && !isWildcard && len(selectors) == 0 {
		meta := i.getPackageMeta(pkgName, pkgParts)
		i.defineInEnv(env, alias.Name, runtime.DynPackageValue{
			Name:        pkgName,
			NamePath:    meta.namePath,
			IdentityKey: bytecodePackageIdentityKey(pkgName, meta.namePath),
			IsPrivate:   meta.isPrivate,
		})
		return runtime.NilValue{}, nil
	}

	if isWildcard {
		for name, val := range bucket {
			if isPrivateDynamicSymbol(val) {
				continue
			}
			i.defineInEnv(env, name, runtime.DynRefValue{Package: pkgName, Name: name})
		}
		return runtime.NilValue{}, nil
	}

	if len(selectors) > 0 {
		for _, sel := range selectors {
			if sel == nil || sel.Name == nil {
				return nil, fmt.Errorf("dynimport selector missing name")
			}
			original := sel.Name.Name
			aliasName := original
			if sel.Alias != nil {
				aliasName = sel.Alias.Name
			}
			if sym, ok := bucket[original]; ok {
				if isPrivateDynamicSymbol(sym) {
					return nil, dynImportPrivacyError(original, sym)
				}
			}
			if env.HasInCurrentScope(aliasName) && !i.dynamicDefinitionMode {
				continue
			}
			i.defineInEnv(env, aliasName, runtime.DynRefValue{Package: pkgName, Name: original})
		}
		return runtime.NilValue{}, nil
	}

	if pkgName != "" && alias == nil {
		meta := i.getPackageMeta(pkgName, pkgParts)
		aliasName := pkgName
		if len(pkgParts) > 0 {
			aliasName = pkgParts[len(pkgParts)-1]
		}
		i.defineInEnv(env, aliasName, runtime.DynPackageValue{
			Name:        pkgName,
			NamePath:    meta.namePath,
			IdentityKey: bytecodePackageIdentityKey(pkgName, meta.namePath),
			IsPrivate:   meta.isPrivate,
		})
	}

	return runtime.NilValue{}, nil
}

func (i *Interpreter) lookupImportSymbol(pkgName, symbol string) (runtime.Value, error) {
	if pkgName != "" {
		if bucket, ok := i.packageRegistry[pkgName]; ok {
			if val, ok := bucket[symbol]; ok {
				return val, nil
			}
		}
		if val, err := i.global.Get(pkgName + "." + symbol); err == nil {
			return val, nil
		}
	}
	if val, err := i.global.Get(symbol); err == nil {
		return val, nil
	}
	if pkgName != "" {
		if val, ok := resolveReexportedSymbol(i, pkgName, symbol); ok {
			return val, nil
		}
	}
	if val, ok := i.standardErrorStandIn(pkgName, symbol); ok {
		return val, nil
	}
	if pkgName != "" {
		return nil, fmt.Errorf("Import error: symbol '%s' from '%s' not found in globals", symbol, pkgName)
	}
	return nil, fmt.Errorf("Import error: symbol '%s' not found in globals", symbol)
}

func (i *Interpreter) evaluateRethrowStatement(_ *ast.RethrowStatement, env *runtime.Environment) (runtime.Value, error) {
	state := i.stateFromEnv(env)
	if val, ok := state.peekRaise(); ok {
		return nil, raiseSignal{value: val}
	}
	return nil, raiseSignal{value: runtime.ErrorValue{Message: "Unknown rethrow"}}
}
