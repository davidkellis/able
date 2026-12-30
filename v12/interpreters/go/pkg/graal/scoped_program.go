package graal

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"os"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/parser"
)

const scopedProgramPath = "META-INF/able-jvm-scoped-program"

type scopedSourceFile struct {
	Path   string `json:"path"`
	Source string `json:"source"`
}

type scopedModuleSource struct {
	Name  string             `json:"name"`
	Files []scopedSourceFile `json:"files"`
}

type scopedProgramSource struct {
	packageName string // of a single source file, when it has one

	Context  *scopedCompilerContext        `json:"context,omitempty"`
	Version  int                           `json:"version"`
	Entry    string                        `json:"entry"`
	Dir      string                        `json:"dir,omitempty"`
	Prefixes map[string]string             `json:"prefixes,omitempty"` // of a package loaded from source
	Dynamic  bool                          `json:"dynamic,omitempty"`
	Single   bool                          `json:"single,omitempty"`
	Modules  []scopedModuleSource          `json:"modules"`
	Nominals map[string]scopedNominalImage `json:"nominals,omitempty"`
}

var scopedProgram *scopedProgramSource
var incomingScopedProgram []byte
var scopedCallsNeeded bool

func restoreScopedProgramMetadata() error {
	return json.Unmarshal(incomingScopedProgram, &scopedProgram)
}

func captureScopedProgram(program *driver.Program, dynamicSource ...bool) error {
	if len(incomingScopedProgram) != 0 {
		return restoreScopedProgramMetadata()
	}
	state := &scopedProgramSource{Version: 1, Entry: program.Entry.Package, Dir: currentSourceDirectory(), Dynamic: runtimeSourceFlag(dynamicSource)}
	for _, module := range program.Modules {
		if module == nil || module.AST == nil {
			continue
		}
		record := scopedModuleSource{Name: module.Package}
		for _, file := range module.SourceFiles {
			body, err := os.ReadFile(file.Path)
			if err != nil {
				return err
			}
			if sha256.Sum256(body) != file.SHA256 || int64(len(body)) != file.Bytes {
				return fmt.Errorf("scoped source changed after parsing: %s", file.Path)
			}
			record.Files = append(record.Files, scopedSourceFile{file.Path, string(body)})
		}
		state.Modules = append(state.Modules, record)
	}
	state.Context = captureScopedCompilerContext()
	if state.Context == nil && compilingDynamicGlobals != nil {
		state.Prefixes = maps.Clone(compilingDynamicGlobals.prefixes)
	}
	scopedProgram = state
	return nil
}

// Parse retained bytes, never files whose contents may have changed since the
// owner was compiled. Package and file order are the original loader's order.
func compileScopedProgram(body []byte) ([]byte, error) {
	var state scopedProgramSource
	if err := json.Unmarshal(body, &state); err != nil {
		return nil, err
	}
	if state.Version != 1 || len(state.Modules) == 0 || incomingDynamicGeneric == nil || incomingDynamicGeneric.Scope == "" && len(incomingDynamicGeneric.Late) == 0 && incomingDynamicGeneric.Captured == nil {
		return nil, fmt.Errorf("invalid scoped program request")
	}
	resetCompileState()
	if state.Dynamic {
		defer compilingDynamicCode()()
	}
	previousDirectory := sourceDirectory
	sourceDirectory = state.Dir
	defer func() { sourceDirectory = previousDirectory }()
	previousGlobals := compilingDynamicGlobals
	compilingDynamicGlobals = &dynamicGlobalContext{nominals: incomingDynamicGeneric.Nominals, prefixes: state.Prefixes}
	defer func() { compilingDynamicGlobals = previousGlobals }()
	leave, err := restoreScopedCompilerContext(state.Context)
	if err != nil {
		return nil, err
	}
	defer leave()
	if state.Single {
		if len(state.Modules) != 1 || len(state.Modules[0].Files) != 1 {
			return nil, fmt.Errorf("invalid scoped single source")
		}
		file := state.Modules[0].Files[0]
		return compileSource(file.Path, []byte(file.Source), state.Dynamic)
	}
	p, err := parser.NewModuleParser()
	if err != nil {
		return nil, err
	}
	defer p.Close()
	program := &driver.Program{}
	for _, module := range state.Modules {
		mod := &driver.Module{Package: module.Name, NodeOrigins: map[ast.Node]string{}}
		var statements []ast.Statement
		var imports []*ast.ImportStatement
		var exports []*ast.ExportStatement
		var packageStatement *ast.PackageStatement
		seen := map[string]bool{}
		for _, file := range module.Files {
			parsed, err := p.ParseModule([]byte(file.Source))
			if err != nil {
				return nil, fmt.Errorf("%s: %w", file.Path, err)
			}
			ast.AnnotateOrigins(parsed, file.Path, mod.NodeOrigins)
			if packageStatement == nil {
				packageStatement = parsed.Package
			}
			for _, declaration := range parsed.Imports {
				encoded, _ := json.Marshal(declaration)
				if !seen[string(encoded)] {
					seen[string(encoded)] = true
					imports = append(imports, declaration)
				}
			}
			exports = append(exports, parsed.Exports...)
			statements = append(statements, parsed.Body...)
			mod.Files = append(mod.Files, file.Path)
			mod.SourceFiles = append(mod.SourceFiles, driver.SourceFileSnapshot{Path: file.Path,
				SHA256: sha256.Sum256([]byte(file.Source)), Bytes: int64(len(file.Source))})
		}
		mod.AST = ast.NewModuleWithExports(statements, imports, exports, packageStatement)
		program.Modules = append(program.Modules, mod)
		if module.Name == state.Entry {
			program.Entry = mod
		}
	}
	if program.Entry == nil {
		return nil, fmt.Errorf("scoped program has no entry")
	}
	// Source packages have an empty loader entry that is not part of any file.
	// Recreate it without executing the original module initializers.
	if state.Dynamic {
		hasMain := false
		for _, node := range program.Entry.AST.Body {
			if fn, ok := node.(*ast.FunctionDefinition); ok && fn.ID != nil && fn.ID.Name == "main" {
				hasMain = true
			}
		}
		if !hasMain {
			program.Entry.AST.Body = append(program.Entry.AST.Body, ast.NewFunctionDefinition(ast.ID("main"), nil, ast.NewBlockExpression(nil), nil, nil, nil, false, false))
		}
	}
	return compileLoadedProgram(state.Entry, program, state.Dynamic)
}

func scopedProgramMetadata() ([]byte, error) {
	if !scopedCallsNeeded && len(incomingScopedProgram) == 0 {
		return nil, nil
	}
	if len(incomingScopedProgram) != 0 {
		return incomingScopedProgram, nil
	}
	if scopedProgram == nil {
		return nil, fmt.Errorf("scoped source snapshot is unavailable")
	}
	return json.Marshal(scopedProgram)
}
