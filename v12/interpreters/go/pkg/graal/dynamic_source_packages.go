package graal

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"able/interpreter-go/internal/moduleenv"
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/parser"
)

const sourceContextPath = "META-INF/able-jvm-source-context"

func withSourceContext(body []byte, entry string) ([]byte, error) {
	abs, err := filepath.Abs(entry)
	if err != nil {
		return nil, err
	}
	profile := ""
	if compilerIncludeTests {
		profile = "with-tests\n"
	}
	return withJarMetadata(body, sourceContextPath, []byte("ABLE-JVM-SOURCE-CONTEXT-1\n"+abs+"\n"+profile))
}

// The wrapper is a loader entry only. Its package and initializer never enter
// the generated program; the requested package becomes the compilation entry.
func compileSourcePackage(name, contextEntry string) ([]byte, error) {
	resetCompileState()
	mp, err := parser.NewModuleParser()
	if err != nil {
		return nil, err
	}
	defer mp.Close()
	source := []byte("import " + name + "\nfn main() {}\n")
	wrapper, err := mp.ParseModule(source)
	if err != nil || len(wrapper.Imports) != 1 || joinPath(wrapper.Imports[0].PackagePath) != name ||
		strings.ContainsAny(name, "\r\n\t ") {
		return nil, fmt.Errorf("invalid dynamic package name %q", name)
	}
	functions := 0
	for _, node := range wrapper.Body {
		switch n := node.(type) {
		case *ast.ImportStatement:
		case *ast.FunctionDefinition:
			if n.ID == nil || n.ID.Name != "main" {
				return nil, fmt.Errorf("invalid dynamic package name %q", name)
			}
			functions++
		default:
			return nil, fmt.Errorf("invalid dynamic package name %q", name)
		}
	}
	if functions != 1 {
		return nil, fmt.Errorf("invalid dynamic package name %q", name)
	}
	paths, err := moduleenv.EntrySearchPaths(contextEntry)
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "able-dynamic-package-entry-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "main.able")
	if err := os.WriteFile(path, source, 0600); err != nil {
		return nil, err
	}
	loader, err := driver.NewLoader(paths)
	if err != nil {
		return nil, err
	}
	defer loader.Close()
	program, err := loader.LoadWithOptions(path, compilerLoadOptions())
	if err != nil {
		return nil, err
	}
	var entry *driver.Module
	for _, module := range program.Modules {
		if module.Package == name {
			entry = module
		}
	}
	if entry == nil {
		return nil, &driver.PackageNotFoundError{Package: name}
	}
	modules := program.Modules[:0]
	for _, module := range program.Modules {
		if module != program.Entry {
			modules = append(modules, module)
		}
	}
	program.Modules, program.Entry = modules, entry
	if len(entry.Files) == 0 {
		return nil, fmt.Errorf("dynamic package has no source files")
	}
	entrySource, err := os.ReadFile(entry.Files[0])
	if err != nil {
		return nil, err
	}
	state, _, err := collectDynamicDeclarations(entry.Files[0], entrySource, entry.AST, entry.NodeOrigins)
	if err != nil {
		return nil, err
	}
	hasMain := false
	for _, node := range entry.AST.Body {
		if fn, ok := node.(*ast.FunctionDefinition); ok && fn.ID != nil && fn.ID.Name == "main" {
			hasMain = true
		}
	}
	if !hasMain {
		for _, node := range wrapper.Body {
			if fn, ok := node.(*ast.FunctionDefinition); ok {
				entry.AST.Body = append(entry.AST.Body, fn)
			}
		}
	}
	if source := dynamicVariableReaders(entry.AST); source != "" {
		readers, err := mp.ParseModule([]byte(source))
		if err != nil {
			return nil, err
		}
		entry.AST.Body = append(entry.AST.Body, readers.Body...)
	}
	if err := rejectDynamicPackageExterns(program, name); err != nil {
		return nil, err
	}
	previousGlobals := compilingDynamicGlobals
	compilingDynamicGlobals = newDynamicGlobalContext(entry.Files, entry.AST, nil, entry.Files[0], entry.NodeOrigins)
	defer func() { compilingDynamicGlobals = previousGlobals }()
	body, err := compileLoadedProgram(path, program, true)
	if err != nil {
		return nil, err
	}
	body, err = withDynamicImports(body, entry.AST)
	if err != nil {
		return nil, err
	}
	state.globals = saveDynamicGlobals()
	state.nominals = saveDynamicNominals(state.globals)
	state.prefixes = saveDynamicPrefixes(state)
	body, err = withDynamicCodeContext(body, state)
	if err != nil {
		return nil, err
	}
	body, err = withJarMetadata(body, dynamicDeclarationsPath, encodeDynamicDeclarations(state))
	if err != nil {
		return nil, err
	}
	return withSourceContext(body, contextEntry)
}
