package graal

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// keptState has the variables that keep a value from one compilation to the
// next in the same process although code assigns them, and why they may.
var keptState = map[string]string{
	"graal.codeCompilerOnce": "identifies this binary", "graal.codeCompilerHash": "identifies this binary", "graal.codeCompilerError": "identifies this binary",
	"graal.compilerState": "set by init", "graal.toolchainState": "set by init", "graal.startValues": "set by init",
	"graal.toolchainEnvironment": "says for which environment toolchainState holds",
	"graal.classLimitMu":         "a lock",
	"graal.runningTools":         "processes that run now",
	"parser.nodeFieldIDsOnce":    "constant of the grammar", "parser.nodeFieldIDs": "constant of the grammar",
	"parser.nodeKindNamesOnce": "constant of the grammar", "parser.nodeKindNames": "constant of the grammar",
	"parser.restoreTreeSitterDefaultAllocatorOnce": "process setting",
	"graal.provenDerives":                          "keyed by the source hash of the library packages",
	"graal.keepsLibraries":                         "process setting",
	"graal.keptLibraries":                          "keyed by the sources, the process state and all other variables; restored from an image",
	"graal.keptChecks":                             "keyed by the sources and the process state; restored from an image",
	"driver.stampedFiles":                          "keyed by file, size and time of change",
	"graal.readLibraries":                          "keyed by file, size and time of change",
	"graal.keptLibraryFacts":                       "keyed by the source hash of the library packages",
	"parser.modules":                               "keyed by source hash; hands out copies",
	"parser.moduleStore":                           "process setting; keyed by source hash",
	"ast.walkPlans":                                "derived from Go types",
	"ast.nodeSlots":                                "empty between uses",
	"moduleenv.releaseStdlibFallbackOnce":          "reset by RepeatNotes",
	"releaseassets.bundle":                         "content of this binary",
	"releaseassets.digest":                         "content of this binary",
	"graal.implementationMemo":                     "reset by forgetCompilation",
	"graal.receiverReuse":                          "reset by forgetCompilation",
	"graal.declaredNominals":                       "reset by forgetCompilation",
	"graal.typeQualifiedCalls":                     "reset by forgetCompilation",
	"moduleenv.stdlibDeclined":                     "answer of the person at the terminal",
	"moduleenv.stdlibTerminal":                     "changed by tests alone",
}

// Every package-level variable of the packages that compile is reset for each
// compilation, is kept for a reason given above, or is never assigned. When
// this test names a new variable, add it to compilerState (compiler_state.go).
func TestCompilerStateIsListed(t *testing.T) {
	listed := map[string]bool{}
	for _, variable := range parsePackage(t, ".")["compiler_state.go"].Decls {
		ast.Inspect(variable, func(node ast.Node) bool {
			if address, ok := node.(*ast.UnaryExpr); ok && address.Op == token.AND {
				if name, ok := address.X.(*ast.Ident); ok {
					listed["graal."+name.Name] = true
				}
			}
			return true
		})
	}
	if len(listed) != len(compilerState)+len(toolchainState) || len(startValues) != len(listed) {
		t.Fatalf("%d variables are listed, %d different ones found", len(compilerState)+len(toolchainState), len(listed))
	}
	count := 0
	for _, directory := range []string{".", "../typechecker", "../driver", "../parser", "../parser/language", "../ast", "../derive", "../stdlibpath",
		"../../internal/moduleenv", "../../internal/dynpackage", "../../internal/releaseassets"} {
		files := parsePackage(t, directory)
		variables := map[string]*ast.ValueSpec{}
		for _, file := range files {
			for _, declaration := range file.Decls {
				group, ok := declaration.(*ast.GenDecl)
				if !ok || group.Tok != token.VAR {
					continue
				}
				for _, spec := range group.Specs {
					for _, name := range spec.(*ast.ValueSpec).Names {
						variables[name.Name] = spec.(*ast.ValueSpec)
						count++
					}
				}
			}
		}
		for path, file := range files {
			for name, reason := range changedVariables(file, variables) {
				full := file.Name.Name + "." + name
				if !listed[full] && keptState[full] == "" {
					t.Errorf("%s: %s %s, but forgetCompilation does not reset it", path, full, reason)
				}
			}
		}
	}
	if count < 150 {
		t.Fatalf("only %d variables found", count)
	}
}

func parsePackage(t *testing.T, directory string) map[string]*ast.File {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(directory, "*.go"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no Go files in %s: %v", directory, err)
	}
	files := map[string]*ast.File{}
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		files[filepath.ToSlash(path)] = file
	}
	return files
}

// changedVariables finds the package's variables that file assigns, takes the
// address of, or declares with a type or value made for changing: no value, an
// empty map or a synchronizer.
func changedVariables(file *ast.File, variables map[string]*ast.ValueSpec) map[string]string {
	changed := map[string]string{}
	note := func(expression ast.Expr, reason string) {
		for {
			switch inner := expression.(type) {
			case *ast.SelectorExpr:
				expression = inner.X
				continue
			case *ast.IndexExpr:
				expression = inner.X
				continue
			case *ast.ParenExpr:
				expression = inner.X
				continue
			case *ast.StarExpr:
				expression = inner.X
				continue
			case *ast.Ident:
				spec := variables[inner.Name]
				if spec != nil && (inner.Obj == nil || inner.Obj.Decl == any(spec)) { // not a local of that name
					changed[inner.Name] = reason
				}
			}
			return
		}
	}
	ast.Inspect(file, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.AssignStmt:
			for _, target := range node.Lhs {
				note(target, "is assigned")
			}
		case *ast.IncDecStmt:
			note(node.X, "is assigned")
		case *ast.RangeStmt:
			if node.Tok == token.ASSIGN {
				note(node.Key, "is assigned")
			}
		case *ast.UnaryExpr:
			if node.Op == token.AND {
				note(node.X, "has its address taken")
			}
		case *ast.CallExpr:
			if name, ok := node.Fun.(*ast.Ident); ok && (name.Name == "delete" || name.Name == "clear") && len(node.Args) != 0 {
				note(node.Args[0], "is assigned")
			}
		case *ast.GenDecl:
			if node.Tok != token.VAR {
				return true
			}
			for _, spec := range node.Specs {
				spec := spec.(*ast.ValueSpec)
				for i, name := range spec.Names {
					if variables[name.Name] != spec || embedded(node.Doc) {
						continue
					}
					if i >= len(spec.Values) {
						if kind, ok := spec.Type.(*ast.SelectorExpr); !ok || kind.Sel.Name != "FS" {
							changed[name.Name] = "is declared without a value"
						}
						continue
					}
					if literal, ok := spec.Values[i].(*ast.CompositeLit); ok && len(literal.Elts) == 0 {
						if _, isMap := literal.Type.(*ast.MapType); isMap {
							changed[name.Name] = "starts as an empty map"
						}
					}
				}
			}
		}
		return true
	})
	return changed
}

func embedded(doc *ast.CommentGroup) bool {
	return doc != nil && slices.ContainsFunc(doc.List, func(line *ast.Comment) bool { return strings.HasPrefix(line.Text, "//go:embed ") })
}

func TestForgetCompilationRestoresStart(t *testing.T) {
	forgetCompilation()
	noteClassLimit("able/prog/Large", "test")
	lambdaSerial, implementationGeneration, storedJars = 7, 9, true
	allIfaces = map[string]*ifaceLayout{"x": nil}
	implementationGuards[implementationGuard{key: "x"}] = 1
	forgetCompilation()
	for _, variable := range compilerState {
		value := reflect.ValueOf(variable).Elem()
		if value.Kind() == reflect.Map && value.Len() != 0 || value.Kind() == reflect.Map && value.IsNil() != startValues[variable].IsNil() {
			t.Errorf("a %v is not as at the start", value.Type())
		}
	}
	if lambdaSerial != 0 || implementationGeneration != 0 || storedJars || startValues[any(&implementationGuards)].Len() != 0 {
		t.Error("a counter, a flag or a start value kept a change")
	}
}
