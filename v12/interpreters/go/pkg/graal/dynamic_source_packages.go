package graal

import (
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"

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
	if programEntry != nil {
		profile = "package " + programEntry.full + "\n"
	} else if name, err := driver.FilePackage(carried.stored(abs)); err == nil && name != "" {
		profile = "package " + name + "\n"
	}
	if compilerIncludeTests {
		profile += "with-tests\n"
	}
	return withJarMetadata(body, sourceContextPath, []byte("ABLE-JVM-SOURCE-CONTEXT-1\n"+abs+"\n"+profile))
}

func compileSourcePackage(name, contextEntry string) ([]byte, error) {
	return withDeadCodeFallback(func() ([]byte, error) { return compileSourcePackageBody(name, contextEntry) })
}

// The wrapper is a loader entry only. Its package and initializer never enter
// the generated program; the requested package becomes the compilation entry.
func compileSourcePackageBody(name, contextEntry string) ([]byte, error) {
	resetCompileState()
	mp, err := parser.NewModuleParser()
	if err != nil {
		return nil, err
	}
	defer mp.Close()
	// The program's own package may have a name that no import can spell: a
	// folder named `06_demo`. The loader takes that name from the options.
	options := compilerLoadOptions()
	source := []byte("import " + name + "\nfn main() {}\n")
	own, err := programPackage(mp, contextEntry)
	if err != nil {
		return nil, err
	}
	if own == name {
		source = []byte("fn main() {}\n")
		options.IncludePackages = append(options.IncludePackages, name)
	}
	wrapper, err := mp.ParseModule(source)
	if err != nil || own != name && (len(wrapper.Imports) != 1 || joinPath(wrapper.Imports[0].PackagePath) != name ||
		strings.ContainsAny(name, "\r\n\t ")) {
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
	paths, err := runtimeSearchPaths(contextEntry)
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
	program, err := loadProgram(loader, path, options)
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
	entrySource, err := readSource(entry.Files[0])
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
	if source := dynamicVariableReaders(entry.AST, nil); source != "" {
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
	compilingDynamicGlobals.program = own
	if own != name {
		noteNominalPrefixes(entry, packageNominalPrefix(name))
	}
	body, err := compileLoadedProgram(path, program, true)
	if err != nil {
		return nil, err
	}
	body, err = withDynamicImports(body, entry.AST)
	if err != nil {
		return nil, err
	}
	state.name = name
	state.globals = saveDynamicGlobals()
	state.nominals = saveDynamicNominals(state.globals)
	state.prefixes = saveDynamicPrefixes(state)
	state.keepFunctionsBesideUnsharedVariables(entry.AST)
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

// programPackage names the package of the program started from contextEntry.
func programPackage(mp *parser.ModuleParser, contextEntry string) (string, error) {
	source, err := readSource(contextEntry)
	if err != nil {
		return "", err
	}
	module, err := mp.ParseModule(source)
	if err != nil {
		return "", err
	}
	var declared []string
	if module.Package != nil {
		for _, part := range module.Package.NamePath {
			declared = append(declared, part.Name)
		}
	}
	return driver.FilePackage(carried.stored(contextEntry), declared...)
}

func packageNominalPrefix(name string) string { return "p" + hex.EncodeToString([]byte(name)) }

// noteNominalPrefixes gives the classes of an imported package the names they
// have in the program: a package loaded from source shares the program's
// values. The program's entry package has no prefix.
func noteNominalPrefixes(module *driver.Module, prefix string) {
	if compilingDynamicGlobals.prefixes == nil {
		compilingDynamicGlobals.prefixes = map[string]string{}
	}
	for _, node := range module.AST.Body {
		switch node.(type) {
		case *ast.StructDefinition, *ast.UnionDefinition:
			key := declarationPath(module.NodeOrigins[node]) + "\x00" + strings.TrimPrefix(dynamicDeclarationKey(node), "type:")
			compilingDynamicGlobals.prefixes[key] = prefix
		}
	}
}
