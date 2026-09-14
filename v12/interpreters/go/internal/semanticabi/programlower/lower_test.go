package programlower

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	goruntime "runtime"
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/parser"
)

func TestGoverningModulesLowerEveryFunctionDeterministically(t *testing.T) {
	tests := []struct {
		application string
		programID   uint64
		functions   int
		preflight   int
	}{
		{application: "fixed_width_128", programID: 301, functions: 5},
		{application: "distance_field", programID: 302, functions: 1},
		{application: "array_slice_window", programID: 303, functions: 4},
		{application: "future_await_race", programID: 304, functions: 2},
	}
	for _, test := range tests {
		t.Run(test.application, func(t *testing.T) {
			path := benchmarkPath(t, test.application)
			module := parseModule(t, path)
			program, coverage, err := LowerModule(module, filepath.ToSlash(path), test.programID, Options{
				HostFunctions: map[string]string{"able.math.hypot": "f64"},
			})
			if err != nil {
				t.Fatalf("LowerModule: %v; coverage=%#v", err, coverage)
			}
			if !coverage.Complete() || coverage.Functions != test.functions ||
				coverage.PreflightFunctions != test.preflight ||
				coverage.FlowFunctions != test.functions-test.preflight {
				t.Fatalf("coverage = %#v", coverage)
			}
			if len(program.Functions) != test.functions {
				t.Fatalf("program functions = %d, want %d", len(program.Functions), test.functions)
			}
			for index, function := range program.Functions {
				if len(function.Code) == 0 || function.CodeIdentity == ([32]byte{}) {
					t.Fatalf("function %d has no frozen code", index)
				}
			}
			assertLocalCallsResolved(t, program)
			assertProgramRoundTrip(t, program)

			supported := []semanticabi.ProgramFeatureSupport{
				{Kind: semanticabi.ProgramFeatureHostEffect, Name: "able.host.print"},
				{Kind: semanticabi.ProgramFeatureHostEffect, Name: "able.math.hypot"},
			}
			for _, name := range []string{
				"able.host.channel.new", "able.host.channel.send", "able.host.channel.receive",
				"able.host.future.spawn", "able.host.future.await", "able.host.future.yield",
				"able.host.future.cancelled", "able.host.future.flush",
				"able.host.future.cancel", "able.host.future.value", "able.host.future.status",
			} {
				supported = append(supported, semanticabi.ProgramFeatureSupport{
					Kind: semanticabi.ProgramFeatureConcurrency, Name: name,
				})
			}
			err = semanticabi.PreflightProgram(program, supported)
			if test.preflight == 0 && err != nil {
				t.Fatalf("supported preflight: %v", err)
			}
			if test.preflight != 0 && (err == nil || !strings.Contains(err.Error(), "unsupported program features")) {
				t.Fatalf("future preflight error = %v", err)
			}
		})
	}
}

func TestDefinitionsAndNestedFunctionsReceiveStableIDs(t *testing.T) {
	size := ast.Fn(
		"size",
		nil,
		[]ast.Statement{ast.Int(2)},
		ast.Ty("i32"),
		nil,
		nil,
		false,
		false,
	)
	otherSize := ast.Fn(
		"size",
		nil,
		[]ast.Statement{ast.Int(3)},
		ast.Ty("i32"),
		nil,
		nil,
		false,
		false,
	)
	module := ast.NewModule(
		[]ast.Statement{
			ast.StructDef("Pair", []*ast.StructFieldDefinition{
				ast.FieldDef(ast.Ty("i32"), "left"),
				ast.FieldDef(ast.Ty("i32"), "right"),
			}, ast.StructKindNamed, nil, nil, false),
			ast.UnionDef("Outcome", []ast.TypeExpression{ast.Ty("Pair"), ast.Ty("i32")}, nil, nil, false),
			ast.NewTypeAliasDefinition(ast.ID("Count"), ast.Ty("i32"), nil, nil, false),
			ast.Iface("Sized", []*ast.FunctionSignature{
				ast.FnSig("size", nil, ast.Ty("i32"), nil, nil, nil),
			}, nil, ast.Ty("Self"), nil, nil, false),
			ast.Impl("Sized", ast.Ty("Pair"), []*ast.FunctionDefinition{size}, "pair_sized", nil, nil, nil, false),
			ast.Methods(ast.Ty("Other"), []*ast.FunctionDefinition{otherSize}, nil, nil),
			ast.Fn("main", nil, []ast.Statement{ast.Int(1)}, ast.Ty("i32"), nil, nil, false, false),
		},
		nil,
		ast.Pkg([]interface{}{"definition_census"}, false),
	)
	program, coverage, err := LowerModule(module, "definition_census.able", 305, Options{})
	if err != nil {
		t.Fatalf("LowerModule: %v; coverage=%#v", err, coverage)
	}
	if coverage.Functions != 3 || coverage.FlowFunctions != 3 || coverage.Definitions != 7 {
		t.Fatalf("coverage = %#v", coverage)
	}
	qualified := make([]string, len(program.Functions))
	for index, function := range program.Functions {
		qualified[index] = program.Strings[function.QualifiedName]
	}
	if strings.Join(qualified, ",") != "impl:Sized:Pair.size,Other.size,main" {
		t.Fatalf("qualified functions = %v", qualified)
	}
	if program.Functions[0].CodeIdentity == program.Functions[1].CodeIdentity {
		t.Fatal("same-named methods for different owners froze the same body")
	}
	memberKinds := make(map[semanticabi.ProgramDefinitionMemberKind]int)
	linkedFunctions := make(map[uint32]bool)
	linkedDefinitions := make(map[uint32]bool)
	for _, member := range program.DefinitionMembers {
		memberKinds[member.Kind]++
		if member.Function != semanticabi.NoIndex {
			linkedFunctions[member.Function] = true
		}
		if member.Definition != semanticabi.NoIndex {
			linkedDefinitions[member.Definition] = true
		}
	}
	if memberKinds[semanticabi.ProgramDefinitionMemberField] != 2 ||
		memberKinds[semanticabi.ProgramDefinitionMemberUnionVariant] != 2 ||
		memberKinds[semanticabi.ProgramDefinitionMemberInterfaceSignature] != 1 ||
		memberKinds[semanticabi.ProgramDefinitionMemberMethod] != 2 {
		t.Fatalf("definition member kinds = %#v", memberKinds)
	}
	if !linkedFunctions[0] || !linkedFunctions[1] || len(linkedFunctions) != 2 {
		t.Fatalf("method function links = %#v", linkedFunctions)
	}
	if len(linkedDefinitions) != 1 {
		t.Fatalf("interface signature definition links = %#v", linkedDefinitions)
	}
	assertProgramRoundTrip(t, program)
}

func TestGenericInterfaceArgumentsDistinguishImplementationFunctions(t *testing.T) {
	formatString := ast.Fn(
		"format", nil, []ast.Statement{ast.Str("string")}, ast.Ty("String"),
		nil, nil, false, false,
	)
	formatInt := ast.Fn(
		"format", nil, []ast.Statement{ast.Str("int")}, ast.Ty("String"),
		nil, nil, false, false,
	)
	module := ast.NewModule(
		[]ast.Statement{
			ast.Impl(
				"Formatter", ast.Ty("Printer"),
				[]*ast.FunctionDefinition{formatString}, nil, nil,
				[]ast.TypeExpression{ast.Ty("String")}, nil, false,
			),
			ast.Impl(
				"Formatter", ast.Ty("Printer"),
				[]*ast.FunctionDefinition{formatInt}, nil, nil,
				[]ast.TypeExpression{ast.Ty("i32")}, nil, false,
			),
		},
		nil,
		ast.Pkg([]interface{}{"generic_interface_impls"}, false),
	)
	program, coverage, err := LowerModule(
		module, "generic_interface_impls.able", 311, Options{},
	)
	if err != nil {
		t.Fatalf("LowerModule: %v; coverage=%#v", err, coverage)
	}
	qualified := make([]string, len(program.Functions))
	for index, function := range program.Functions {
		qualified[index] = program.Strings[function.QualifiedName]
	}
	if got, want := strings.Join(qualified, ","),
		"impl:Formatter<String>:Printer.format,impl:Formatter<i32>:Printer.format"; got != want {
		t.Fatalf("qualified functions = %q, want %q", got, want)
	}
	if err := ValidateProgramClosure(
		&driver.Program{Entry: &driver.Module{
			Package: "generic_interface_impls", AST: module,
		}, Modules: []*driver.Module{{
			Package: "generic_interface_impls", AST: module,
		}}},
		program,
	); err != nil {
		t.Fatalf("ValidateProgramClosure: %v", err)
	}
	assertProgramRoundTrip(t, program)
}

func TestDefinitionOnlyModuleFreezesWithoutSyntheticFunction(t *testing.T) {
	module := ast.NewModule(
		[]ast.Statement{
			ast.Iface("Named", []*ast.FunctionSignature{
				ast.FnSig("name", nil, ast.Ty("String"), nil, nil, nil),
			}, nil, ast.Ty("Self"), nil, nil, false),
			ast.StructDef("Record", []*ast.StructFieldDefinition{
				ast.FieldDef(ast.Ty("String"), "name"),
			}, ast.StructKindNamed, nil, nil, false),
		},
		nil,
		ast.Pkg([]interface{}{"definition_only"}, false),
	)
	program, coverage, err := LowerModule(
		module, "definition_only.able", 310, Options{},
	)
	if err != nil {
		t.Fatalf("LowerModule: %v; coverage=%#v", err, coverage)
	}
	if !coverage.Complete() || coverage.Functions != 0 ||
		coverage.Definitions != 3 || len(program.Functions) != 0 {
		t.Fatalf("coverage=%#v functions=%d", coverage, len(program.Functions))
	}
	if err := semanticabi.PreflightProgram(program, nil); err != nil {
		t.Fatalf("definition-only preflight: %v", err)
	}
	assertProgramRoundTrip(t, program)
}

func TestValidateProgramClosureRejectsPackageLocalImage(t *testing.T) {
	entryModule := ast.NewModule(
		[]ast.Statement{
			ast.Fn("main", nil, []ast.Statement{ast.Int(1)}, ast.Ty("i32"), nil, nil, false, false),
		},
		nil,
		ast.Pkg([]interface{}{"entry"}, false),
	)
	dependencyModule := ast.NewModule(
		[]ast.Statement{
			ast.Fn("helper", nil, []ast.Statement{ast.Int(2)}, ast.Ty("i32"), nil, nil, false, false),
		},
		nil,
		ast.Pkg([]interface{}{"dependency"}, false),
	)
	image, _, err := LowerModule(entryModule, "entry.able", 306, Options{})
	if err != nil {
		t.Fatalf("LowerModule: %v", err)
	}
	entry := &driver.Module{Package: "entry", AST: entryModule}
	loaded := &driver.Program{
		Entry: entry,
		Modules: []*driver.Module{
			{Package: "dependency", AST: dependencyModule},
			entry,
		},
	}
	coverage, err := AuditProgramClosure(loaded, image)
	if err != nil {
		t.Fatalf("AuditProgramClosure: %v", err)
	}
	if coverage.Complete() || coverage.ExpectedFunctions != 2 ||
		coverage.CataloguedFunctions != 1 ||
		len(coverage.MissingFunctions) != 1 {
		t.Fatalf("coverage = %#v", coverage)
	}
	if err := ValidateProgramClosure(loaded, image); err == nil ||
		!strings.Contains(err.Error(), "dependency:helper") {
		t.Fatalf("ValidateProgramClosure error = %v", err)
	}
}

func TestValidateProgramClosureAcceptsCompleteSingleModuleImage(t *testing.T) {
	module := ast.NewModule(
		[]ast.Statement{
			ast.Fn("main", nil, []ast.Statement{ast.Int(1)}, ast.Ty("i32"), nil, nil, false, false),
		},
		nil,
		ast.Pkg([]interface{}{"complete"}, false),
	)
	image, _, err := LowerModule(module, "complete.able", 307, Options{})
	if err != nil {
		t.Fatalf("LowerModule: %v", err)
	}
	loadedModule := &driver.Module{Package: "complete", AST: module}
	loaded := &driver.Program{Entry: loadedModule, Modules: []*driver.Module{loadedModule}}
	if err := ValidateProgramClosure(loaded, image); err != nil {
		t.Fatalf("ValidateProgramClosure: %v", err)
	}
}

func TestCheckedProgramBindsTypecheckToItsLoaderResult(t *testing.T) {
	module := ast.NewModule(
		[]ast.Statement{
			ast.Fn("main", nil, []ast.Statement{ast.Int(1)}, ast.Ty("i32"), nil, nil, false, false),
		},
		nil,
		ast.Pkg([]interface{}{"checked"}, false),
	)
	loadedModule := &driver.Module{
		Package: "checked", AST: module, Files: []string{"checked.able"},
	}
	loaded := &driver.Program{Entry: loadedModule, Modules: []*driver.Module{loadedModule}}
	checked, err := CheckProgram(loaded)
	if err != nil {
		t.Fatal(err)
	}
	program, coverage, err := checked.Lower("", 309, Options{})
	if err != nil {
		t.Fatalf("checked Lower: %v; coverage=%#v", err, coverage)
	}
	combined, combinedCoverage, combinedCheck, err := LowerProgramWithCheck(
		loaded, "", 309, Options{},
	)
	if err != nil {
		t.Fatalf("LowerProgramWithCheck: %v", err)
	}
	first, err := semanticabi.EncodeProgram(program)
	if err != nil {
		t.Fatal(err)
	}
	second, err := semanticabi.EncodeProgram(combined)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) || !reflect.DeepEqual(coverage, combinedCoverage) {
		t.Fatalf("split lowering differs: coverage=%#v combined=%#v", coverage, combinedCoverage)
	}
	if len(checked.Result().Diagnostics) != len(combinedCheck.Diagnostics) {
		t.Fatalf(
			"split diagnostics=%d combined=%d",
			len(checked.Result().Diagnostics), len(combinedCheck.Diagnostics),
		)
	}
	if _, _, err := (*CheckedProgram)(nil).Lower("", 309, Options{}); err == nil {
		t.Fatal("nil checked program was accepted")
	}
}

func TestWholeProgramInitializerCallsAreResolvedAndSeedReachability(t *testing.T) {
	module := ast.NewModule(
		[]ast.Statement{
			ast.Fn(
				"helper", nil, []ast.Statement{ast.Int(7)}, ast.Ty("i32"),
				nil, nil, false, false,
			),
			ast.Assign(ast.ID("seed"), ast.Call("helper")),
			ast.Fn(
				"main", nil, []ast.Statement{ast.Int(1)}, ast.Ty("i32"),
				nil, nil, false, false,
			),
		},
		nil,
		ast.Pkg([]interface{}{"initializer_graph"}, false),
	)
	loadedModule := &driver.Module{
		Package: "initializer_graph", AST: module,
		Files: []string{"initializer_graph.able"},
	}
	loaded := &driver.Program{
		Entry: loadedModule, Modules: []*driver.Module{loadedModule},
	}
	program, coverage, err := LowerProgram(loaded, "", 308, Options{})
	if err != nil {
		t.Fatalf("LowerProgram: %v; coverage=%#v", err, coverage)
	}
	if len(program.Initializers) != 1 || len(program.Calls) != 1 {
		t.Fatalf("initializers=%d calls=%d", len(program.Initializers), len(program.Calls))
	}
	call := program.Calls[0]
	if call.Caller != semanticabi.NoIndex || call.CallerInitializer != 0 ||
		call.TargetFunction == semanticabi.NoIndex {
		t.Fatalf("initializer call = %#v", call)
	}
	target := program.Functions[call.TargetFunction]
	if program.Strings[target.QualifiedName] != "helper" ||
		target.Flags&semanticabi.ProgramFunctionReachable == 0 {
		t.Fatalf("initializer target = %#v", target)
	}
	if err := semanticabi.PreflightProgram(program, nil); err != nil {
		t.Fatalf("initializer program preflight: %v", err)
	}
}

func assertLocalCallsResolved(t *testing.T, program *semanticabi.ProgramImage) {
	t.Helper()
	for index, call := range program.Calls {
		if call.Kind == semanticabi.CallTargetLocal && call.TargetFunction == semanticabi.NoIndex {
			t.Fatalf("local call %d is unresolved", index)
		}
	}
}

func assertProgramRoundTrip(t *testing.T, program *semanticabi.ProgramImage) {
	t.Helper()
	first, err := semanticabi.EncodeProgram(program)
	if err != nil {
		t.Fatal(err)
	}
	second, err := semanticabi.EncodeProgram(program)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := semanticabi.DecodeProgram(first)
	if err != nil {
		t.Fatal(err)
	}
	roundTrip, err := semanticabi.EncodeProgram(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) || !bytes.Equal(first, roundTrip) {
		t.Fatal("program image is not byte-identical")
	}
	firstIdentity, err := semanticabi.ProgramIdentity(program)
	if err != nil {
		t.Fatal(err)
	}
	secondIdentity, err := semanticabi.ProgramIdentity(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if firstIdentity != secondIdentity {
		t.Fatal("program identity changed across round trip")
	}
}

func parseModule(t *testing.T, path string) *ast.Module {
	t.Helper()
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	moduleParser, err := parser.NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer moduleParser.Close()
	module, err := moduleParser.ParseModule(source)
	if err != nil {
		t.Fatal(err)
	}
	return module
}

func benchmarkPath(t *testing.T, application string) string {
	t.Helper()
	_, filename, _, ok := goruntime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Clean(filepath.Join(
		filepath.Dir(filename),
		"../../../../../examples/benchmarks",
		application,
		application+".able",
	))
}
