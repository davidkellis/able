package programlower

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
)

type loopExitInventoryRow struct {
	Program  string `json:"program"`
	Family   string `json:"family"`
	Package  string `json:"package"`
	Function string `json:"function"`
	Detail   string `json:"detail"`
}

func TestUnboundedLoopExitLiveLoweringClearsAllFourteenReachableSites(t *testing.T) {
	root := overloadIdentityProjectRoot(t)
	want := map[string][]string{
		"14_03_regex_option_rejection":    {"parse_regex_class", "parse_regex_named_capture"},
		"14_08_regex_dot_matches_newline": {"parse_regex_class", "parse_regex_named_capture"},
		"14_09_regex_anchored_option":     {"parse_regex_class", "parse_regex_named_capture"},
		"14_10_regex_multiline_option":    {"parse_regex_class", "parse_regex_named_capture"},
		"14_11_regex_case_insensitive":    {"parse_regex_class", "parse_regex_named_capture"},
		"14_14_regex_literal_replace":     {"parse_regex_replacement_name"},
		"14_15_regex_function_replace":    {"parse_regex_replacement_name"},
		"14_21_regex_scanner_multiline":   {"parse_regex_class", "parse_regex_named_capture"},
	}
	programs := make([]string, 0, len(want))
	for program := range want {
		programs = append(programs, program)
	}
	sort.Strings(programs)
	rows := make([]loopExitInventoryRow, 0, 14)
	validatedFunctions := make(map[string]bool)
	for index, programName := range programs {
		loaded := loadOverloadIdentitySource(
			t,
			root,
			filepath.Join(root, "v12", "fixtures", "exec", programName, "main.able"),
		)
		checked, err := CheckProgram(loaded)
		if err != nil {
			t.Fatal(err)
		}
		if diagnostics := checked.Result().Diagnostics; len(diagnostics) != 0 {
			t.Fatalf("%s typecheck diagnostics = %+v", programName, diagnostics)
		}
		image, coverage, err := checked.Lower(
			root,
			uint64(9_700+index),
			Options{HostFunctions: map[string]string{"able.math.hypot": "f64"}},
		)
		if err != nil {
			t.Fatalf("%s lower: %v; coverage=%+v", programName, err, coverage)
		}
		got := make([]string, 0, len(want[programName]))
		for _, rejection := range coverage.FlowRejections {
			if rejection.Category == FlowRejectionFlowLowering &&
				rejection.Detail == "semanticabi: flow function 0 block 8 is unreachable" {
				t.Fatalf("%s retained unreachable-loop rejection for %s.%s",
					programName, rejection.Package, rejection.Function)
			}
		}
		for _, function := range image.Functions {
			name := image.Strings[function.QualifiedName]
			if !containsLoopExitFunction(want[programName], name) ||
				function.Flags&semanticabi.ProgramFunctionReachable == 0 ||
				len(function.Code) == 0 {
				continue
			}
			flowImage, err := semanticabi.Decode(function.Code)
			if err != nil || len(flowImage.Functions) != 1 ||
				flowImage.Functions[0].Flags&semanticabi.FunctionFlagFlowValidated == 0 {
				t.Fatalf("%s function %s flow image: %v", programName, name, err)
			}
			packageName := image.Strings[function.Package]
			got = append(got, name)
			rows = append(rows, loopExitInventoryRow{
				Program: programName, Family: loopExitFamily(programName),
				Package: packageName, Function: name,
				Detail: "flow-validated-without-impossible-loop-continuation",
			})
			if !validatedFunctions[name] {
				sourceFunction := loopExitLoadedFunction(loaded, packageName, name)
				loop, trailing := inventoryLoopCandidate(sourceFunction)
				if loop == nil || !trailing || inventoryLoopScopedBreaks(loop.Body) != 0 {
					t.Fatalf("%s.%s loop=%p trailing=%t breaks=%d",
						packageName, name, loop, trailing,
						inventoryLoopScopedBreaks(loop.Body))
				}
				validatedFunctions[name] = true
			}
		}
		sort.Strings(got)
		expected := append([]string(nil), want[programName]...)
		sort.Strings(expected)
		if strings.Join(got, "\n") != strings.Join(expected, "\n") {
			t.Fatalf("%s reachable loop-exit functions = %v, want %v", programName, got, expected)
		}
	}
	if len(rows) != 14 || len(validatedFunctions) != 3 || len(programs) != 8 {
		t.Fatalf("inventory rows=%d functions=%d programs=%d", len(rows), len(validatedFunctions), len(programs))
	}
	encoded, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	for run := 0; run < 3; run++ {
		again, err := json.Marshal(rows)
		if err != nil || !bytes.Equal(encoded, again) {
			t.Fatalf("inventory run %d encoding: %v", run+1, err)
		}
	}
	t.Logf("programs=%d families=%d functions=%d cleared_sites=%d encoded_bytes=%d",
		len(programs), len(programs), len(validatedFunctions), len(rows), len(encoded))
}

func containsLoopExitFunction(functions []string, name string) bool {
	for _, function := range functions {
		if function == name {
			return true
		}
	}
	return false
}

func loopExitLoadedFunction(
	loaded *driver.Program,
	packageName, functionName string,
) *ast.FunctionDefinition {
	if loaded == nil {
		return nil
	}
	for _, module := range loaded.Modules {
		if module == nil || module.AST == nil || module.Package != packageName {
			continue
		}
		for _, statement := range module.AST.Body {
			function, ok := statement.(*ast.FunctionDefinition)
			if ok && function.ID != nil && function.ID.Name == functionName {
				return function
			}
		}
	}
	return nil
}

func inventoryLoopCandidate(
	function *ast.FunctionDefinition,
) (*ast.LoopExpression, bool) {
	if function == nil || function.Body == nil {
		return nil, false
	}
	for index, statement := range function.Body.Body {
		if loop, ok := statement.(*ast.LoopExpression); ok {
			return loop, index+1 < len(function.Body.Body)
		}
	}
	return nil, false
}

func inventoryLoopScopedBreaks(body *ast.BlockExpression) int {
	count := 0
	ast.Walk(body, func(node ast.Node) bool {
		switch node.(type) {
		case *ast.BreakStatement:
			count++
		case *ast.LoopExpression, *ast.WhileLoop, *ast.ForLoop,
			*ast.LambdaExpression, *ast.IteratorLiteral:
			return false
		}
		return true
	})
	return count
}

func loopExitFamily(name string) string {
	parts := strings.Split(name, "_")
	if len(parts) < 2 {
		return name
	}
	return parts[0] + "_" + parts[1]
}
