package graal

import (
	"able/interpreter-go/pkg/ast"
	"fmt"
	"maps"
	"slices"
)

func collectFunctions(filename string, module *ast.Module, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, prefix string) ([]*fnSig, map[string]*fnSig, error) {
	module, err := selectJavaExterns(filename, module, prefix, structs, ifaces)
	if err != nil {
		return nil, nil, err
	}
	var fns []*fnSig
	generics := map[string]*fnSig{}
	seen := map[string]bool{}
	groups := map[string][]*fnSig{}
	hasMain := false
	impls, err := collectErrorImpls(filename, module, structs, ifaces)
	if err != nil {
		return nil, nil, err
	}
	userImpls, err := collectUserImpls(filename, module, structs, ifaces)
	if err != nil {
		return nil, nil, err
	}
	// The package's own implementations can meet the bounds of a generic Error
	// implementation anywhere in the program.
	bounded, err := applyNotedErrorImpls(0)
	if err != nil {
		return nil, nil, err
	}
	impls = append(append(impls, userImpls...), bounded...)
	for _, fn := range impls {
		if seen[fn.name] {
			return nil, nil, fmt.Errorf("%s:%d: duplicate function %s", filename, lineOf(fn.fn), fn.name)
		}
		seen[fn.name] = true
		fns = append(fns, fn)
	}
	for _, stmt := range module.Body {
		fn, ok := stmt.(*ast.FunctionDefinition)
		if !ok {
			if err := allowDeclaration(filename, stmt); err != nil {
				return nil, nil, err
			}
			continue
		}
		if fn.ID == nil || fn.Body == nil {
			return nil, nil, fmt.Errorf("%s:%d: function is missing a name or body", filename, lineOf(fn))
		}
		if !producerSignatureAvailable(fn, structs, ifaces) {
			continue
		}
		name := fn.ID.Name
		external := javaExternDefinitions[fn]
		if name == "main" && prefix == "" && (len(fn.Params) != 0 || fn.IsPrivate || len(fn.GenericParams) != 0 || len(fn.InferredGenericParams) != 0) {
			return nil, nil, fmt.Errorf("%s:%d: main must be public, non-generic, and take no parameters", filename, lineOf(fn))
		}
		if seen[name] && (len(groups[name]) == 0 || name == "main") {
			return nil, nil, fmt.Errorf("%s:%d: duplicate function %s", filename, lineOf(fn), name)
		}
		seen[name] = true
		fn = inferFunctionParameters(fn)
		inferFreeGenerics(fn, nil, structs, ifaces)
		if len(fn.GenericParams) > 0 || len(fn.InferredGenericParams) > 0 {
			tmpl, err := genericTemplate(filename, fn, structs, ifaces)
			if err != nil {
				return nil, nil, err
			}
			if prefix != "" {
				tmpl.jvm = prefix + "_" + name
			}
			generics[name] = tmpl
			groups[name] = append(groups[name], tmpl)
			continue
		}
		ret := valType{kind: kindVoid}
		var err error
		if fn.ReturnType != nil {
			ret, err = resolveTypeEnv(fn.ReturnType, structs, ifaces, nil)
			if err != nil {
				return nil, nil, fmt.Errorf("%s:%d: %w", filename, lineOf(fn), err)
			}
		}
		params := make([]valType, len(fn.Params))
		for i, param := range fn.Params {
			_, params[i], err = paramType(param, structs, valType{}, ifaces, nil)
			if err != nil {
				return nil, nil, fmt.Errorf("%s:%d: %w", filename, lineOf(param), err)
			}
		}
		if name == "main" && prefix == "" {
			hasMain = true
			ret = mainResultType(ret)
			if len(fn.Params) != 0 || !mainReturnTypeAllowed(ret) {
				return nil, nil, fmt.Errorf("%s:%d: main must take no parameters and return void, i32, !void or !i32", filename, lineOf(fn))
			}
		}
		jvm := name
		if prefix != "" {
			jvm = prefix + "_" + name
		}
		if name == "main" && prefix == "" {
			jvm = "able_main"
		}
		sig := &fnSig{
			extern:      external,
			inferReturn: fn.ReturnType == nil && (name != "main" || prefix != ""),
			name:        name,
			jvm:         jvm,
			params:      params,
			ret:         ret,
			desc:        methodDesc(params, ret),
			fn:          fn,
		}
		if compilingDynamicGlobals != nil {
			sig.importedProducer = compilingDynamicGlobals.producerFunctions[fn]
		}
		if external != nil {
			if err := external.bind(sig); err != nil {
				return nil, nil, fmt.Errorf("%s:%d: %w", filename, lineOf(fn), err)
			}
		}
		fns = append(fns, sig)
		groups[name] = append(groups[name], sig)
	}
	if err := linkFunctionGroups(filename, groups, structs, ifaces); err != nil {
		return nil, nil, err
	}
	if !hasMain && prefix == "" {
		return nil, nil, fmt.Errorf("%s: program needs a main function", filename)
	}
	specs := map[string]*fnSig{}
	if err := specializeAll(filename, fns, generics, specs, structs, ifaces); err != nil {
		return nil, nil, err
	}
	// Map order would make the class file (method order, source-site and
	// lambda numbering) differ from build to build.
	for _, name := range slices.Sorted(maps.Keys(specs)) {
		fns = append(fns, specs[name])
	}
	return fns, generics, nil
}
