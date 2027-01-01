package graal

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"os"
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/parser"
)

const dynamicTypeImportsPath = "META-INF/able-jvm-type-imports"
const dynamicTypeImportsHeader = "ABLE-JVM-TYPE-IMPORTS-1"
const unavailableProducerPrefix = "$unavailable_producer$"
const unavailableProducerWildcard = "$wildcard_import$"

func unavailableProducerBinding(name string) error {
	if strings.HasPrefix(name, unavailableProducerPrefix) {
		return fmt.Errorf("unavailable producer binding %s requires its original executable scope", strings.TrimPrefix(name, unavailableProducerPrefix))
	}
	return nil
}

type dynamicTypeImport struct{ pkg, declarations, imports string }
type dynamicTypeImportContext struct {
	available map[string]dynamicTypeImport
	retained  map[string]dynamicTypeImport
	used      map[string]dynamicTypeImport
	scopes    map[string]*pkgScope
	loading   map[string]bool
}

var incomingDynamicTypeImports *dynamicTypeImportContext

// The records are parser-owned snapshots, never source fragments guessed by
// the host. A binding retains its original generation across later definitions.
func readDynamicTypeImports(path string) (*dynamicTypeImportContext, error) {
	if path == "" {
		return nil, nil
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	context := &dynamicTypeImportContext{available: map[string]dynamicTypeImport{}, retained: map[string]dynamicTypeImport{},
		used: map[string]dynamicTypeImport{}, scopes: map[string]*pkgScope{}, loading: map[string]bool{}}
	if err := context.decode(string(body)); err != nil {
		return nil, err
	}
	return context, nil
}

func (context *dynamicTypeImportContext) decode(body string) error {
	if len(body) > 32<<20 {
		return fmt.Errorf("dynamic type import graph exceeds the supported snapshot size")
	}
	lines := strings.Split(body, "\n")
	if lines[0] != dynamicTypeImportsHeader {
		return fmt.Errorf("invalid dynamic type import snapshot")
	}
	for _, line := range lines[1:] {
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) != 5 || parts[0] != "A" && parts[0] != "B" {
			return fmt.Errorf("invalid dynamic type import record")
		}
		for i := 1; i < len(parts); i++ {
			value, err := base64.RawStdEncoding.DecodeString(parts[i])
			if err != nil {
				return fmt.Errorf("invalid dynamic type import encoding: %w", err)
			}
			parts[i] = string(value)
		}
		record := dynamicTypeImport{parts[2], parts[3], parts[4]}
		target := context.retained
		if parts[0] == "A" {
			target = context.available
		}
		if prior, found := target[parts[1]]; found && prior != record {
			return fmt.Errorf("conflicting dynamic type import snapshot")
		}
		target[parts[1]] = record
	}
	return nil
}

func dynamicTypeBindingKey(file string, node ast.Node) string {
	origin := dynamicNominalOrigin(file, node)
	if origin == "" {
		origin = file
	}
	return origin + "\x00" + dynamicDeclarationKey(node)
}

func dynamicTypeImportRecord(file string, imp *ast.DynImportStatement) (dynamicTypeImport, bool, error) {
	context := incomingDynamicTypeImports
	pkg := joinPath(imp.PackagePath)
	record, found := context.retained[dynamicTypeBindingKey(file, imp)]
	if !found {
		record, found = context.available[pkg]
	}
	if !found {
		return record, false, nil // Callable imports remain late bound.
	}
	if record.pkg != pkg {
		return record, false, fmt.Errorf("dynamic type import package changed")
	}
	state, err := decodeDynamicDeclarations([]byte(record.declarations))
	if err != nil {
		return record, false, err
	}
	types := map[string]bool{}
	for _, declaration := range state.declarations {
		if strings.HasPrefix(declaration.key, "type:") {
			types[strings.TrimPrefix(declaration.key, "type:")] = true
		}
	}
	needed := len(imp.Selectors) == 0 && len(types) != 0
	for _, selector := range imp.Selectors {
		if selector != nil && selector.Name != nil && types[selector.Name.Name] {
			needed = true
		}
	}
	return record, needed, nil
}

func compileDynamicImportedSource(file string, module *ast.Module, dynamicSource ...bool) ([]byte, bool, error) {
	if incomingDynamicTypeImports == nil || !runtimeSourceFlag(dynamicSource) {
		return nil, false, nil
	}
	for _, node := range module.Body {
		imp, imported := node.(*ast.DynImportStatement)
		if !imported {
			continue
		}
		_, needed, err := dynamicTypeImportRecord(file, imp)
		if err != nil {
			return nil, false, err
		}
		if !needed {
			continue
		}
		home, err := compilePackage(file, module, "", nil, true)
		if err != nil {
			return nil, true, err
		}
		home.dynamicSource = true
		var order []*structLayout
		seen := map[string]bool{}
		for _, layout := range home.structs {
			if !seen[layout.className] {
				seen[layout.className] = true
				order = append(order, layout)
			}
		}
		sort.Slice(order, func(i, j int) bool { return order[i].className < order[j].className })
		body, err := finishProgram(file, home.fns, home.generics, home.structs, order, home.ifaces)
		return body, true, err
	}
	return nil, false, nil
}

func linkDynamicDeclarationTypes(scope *pkgScope, units map[string]*pkgScope) error {
	context := incomingDynamicTypeImports
	if context == nil || !dynamicGlobalModule(scope.full, scope.ast) {
		return nil
	}
	statements := append([]ast.Statement(nil), scope.ast.Body...)
	if globals := scope.types.globals; globals != nil && globals.init != nil {
		statements = append(statements, globals.init.Body.Body...)
	}
	for _, node := range statements {
		imp, ok := node.(*ast.DynImportStatement)
		if !ok {
			continue
		}
		key := dynamicTypeBindingKey(scope.full, imp)
		record, needed, err := dynamicTypeImportRecord(scope.full, imp)
		if err != nil {
			return err
		}
		if !needed {
			continue
		}
		target, err := context.restore(record, units)
		if err != nil {
			return err
		}
		importType := func(name, local string) error {
			if target.structs[name] == nil && target.ifaces[name] == nil && target.types.structTemplates[name] == nil &&
				target.types.unions[name] == nil && target.types.unionTemplates[name] == nil && target.types.aliases[name] == nil && target.types.aliasTemplates[name] == nil {
				return nil
			}
			return exportOne(scope, target, name, local)
		}
		if len(imp.Selectors) == 0 && !imp.IsWildcard {
			alias := imp.PackagePath[len(imp.PackagePath)-1].Name
			if imp.Alias != nil {
				alias = imp.Alias.Name
			}
			if err := exportPackage(scope, target, alias); err != nil {
				return err
			}
		} else {
			for _, selector := range imp.Selectors {
				if selector == nil || selector.Name == nil {
					continue
				}
				local := selector.Name.Name
				if selector.Alias != nil {
					local = selector.Alias.Name
				}
				if err := importType(selector.Name.Name, local); err != nil {
					return err
				}
			}
		}
		context.used[key] = record
	}
	return nil
}

func (context *dynamicTypeImportContext) restore(record dynamicTypeImport, units map[string]*pkgScope) (*pkgScope, error) {
	id := fmt.Sprintf("%x", sha256.Sum256([]byte(record.declarations+"\x00"+record.imports)))
	if scope := context.scopes[id]; scope != nil {
		return scope, nil
	}
	if context.loading[id] || len(context.loading) >= 16 {
		return nil, fmt.Errorf("dynamic imported declaration graph requires recursive owner restoration")
	}
	context.loading[id] = true
	defer delete(context.loading, id)
	state, err := decodeDynamicDeclarations([]byte(record.declarations))
	if err != nil {
		return nil, err
	}
	var source strings.Builder
	origins := map[string]string{}
	for _, declaration := range state.declarations {
		if strings.HasPrefix(declaration.key, "type:") || strings.HasPrefix(declaration.key, string(ast.NodeDynImportStatement)+":") {
			source.WriteString(declaration.source + "\n")
			origins[declaration.key] = declaration.origin
		}
	}
	p, err := parser.NewModuleParser()
	if err != nil {
		return nil, err
	}
	defer p.Close()
	module, err := p.ParseModule([]byte(source.String()))
	if err != nil {
		return nil, err
	}
	unavailable, err := unavailableProducerNames(state, p)
	if err != nil {
		return nil, err
	}
	functions, err := restoreProducerFunctions(state, p, module, id)
	if err != nil {
		return nil, err
	}
	file := "dynamic-import:" + id
	previousGlobals, previousDeclarations := compilingDynamicGlobals, dynamicDeclarationContext
	previousImports := incomingDynamicTypeImports
	child := &dynamicTypeImportContext{available: context.available, retained: map[string]dynamicTypeImport{},
		used: map[string]dynamicTypeImport{}, scopes: context.scopes, loading: context.loading}
	if record.imports != "" {
		if err := child.decode(record.imports); err != nil {
			return nil, err
		}
	}
	incomingDynamicTypeImports = child
	compilingDynamicGlobals = newDynamicGlobalContext([]string{file}, module, producerPrimitiveGlobals(state.globals, unavailable), file, nil)
	compilingDynamicGlobals.prefixes = state.prefixes
	compilingDynamicGlobals.unavailable = unavailable
	compilingDynamicGlobals.producerFunctions = functions
	dynamicDeclarationContext = &struct {
		file    string
		origins map[string]string
	}{file, origins}
	defer func() {
		compilingDynamicGlobals, dynamicDeclarationContext = previousGlobals, previousDeclarations
		incomingDynamicTypeImports = previousImports
	}()
	scope, err := compilePackage(file, module, "import_"+id, units, false)
	if err != nil {
		return nil, fmt.Errorf("imported declarations from %s: %w", record.pkg, err)
	}
	scope.unavailableProducer, scope.producer, scope.producerDeclarations = unavailable, record.pkg, state.declarations
	context.scopes[id] = scope
	return scope, nil
}

// A partial declaration environment must retain lexical shadows even before
// its executable dependencies can be restored. Locals may still shadow these
// names through the ordinary resolver; a missing producer value is never a
// license to select a consumer binding or builtin instead.
func unavailableProducerNames(state dynamicDeclarationState, p *parser.ModuleParser) (map[string]bool, error) {
	names := map[string]bool{}
	for name := range state.globals {
		names[name] = true
	}
	for _, record := range append(append([]dynamicDeclaration(nil), state.declarations...), state.templates...) {
		if strings.HasPrefix(record.key, "function:") {
			names[strings.TrimPrefix(record.key, "function:")] = true
		}
		if !strings.HasPrefix(record.key, string(ast.NodeImportStatement)+":") {
			continue
		}
		imports, err := p.ParseModule([]byte(record.source))
		if err != nil {
			return nil, err
		}
		for _, imp := range imports.Imports {
			if imp.IsWildcard {
				names[unavailableProducerWildcard] = true
			}
			if len(imp.Selectors) == 0 && len(imp.PackagePath) != 0 {
				name := imp.PackagePath[len(imp.PackagePath)-1].Name
				if imp.Alias != nil {
					name = imp.Alias.Name
				}
				names[name] = true
			}
			for _, selector := range imp.Selectors {
				name := selector.Name.Name
				if selector.Alias != nil {
					name = selector.Alias.Name
				}
				names[name] = true
			}
		}
	}
	return names, nil
}

func validateImportedProducerBody(scope *pkgScope, body ast.Node) error {
	if scope == nil || scope.unavailableProducer == nil {
		return nil
	}
	if scope.unavailableProducer[unavailableProducerWildcard] {
		return fmt.Errorf("imported defaults require their original wildcard import scope")
	}
	var failure error
	checkBinding := func(name string) error {
		if strings.HasPrefix(name, producerFunctionPrefix) {
			original := strings.TrimPrefix(name, producerFunctionPrefix)
			if scope.unavailableProducer[original] {
				name = unavailableProducerPrefix + original
			}
		}
		return unavailableProducerBinding(name)
	}
	ast.Walk(body, func(node ast.Node) bool {
		if failure != nil {
			return false
		}
		if id, ok := node.(*ast.Identifier); ok {
			failure = checkBinding(id.Name)
		}
		if _, ok := node.(*ast.MemberAccessExpression); ok {
			name := lexicalUFCSName([]ast.Node{node})
			failure = checkBinding(name)
		}
		return failure == nil
	})
	return failure
}

func dynamicTypeImportsMetadata() []byte {
	context := incomingDynamicTypeImports
	if context == nil || len(context.used) == 0 {
		return nil
	}
	keys := make([]string, 0, len(context.used))
	for key := range context.used {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var body strings.Builder
	body.WriteString(dynamicTypeImportsHeader + "\n")
	for _, key := range keys {
		record := context.used[key]
		body.WriteString("B")
		for _, field := range []string{key, record.pkg, record.declarations, record.imports} {
			body.WriteString("\t" + base64.RawStdEncoding.EncodeToString([]byte(field)))
		}
		body.WriteString("\n")
	}
	return []byte(body.String())
}
