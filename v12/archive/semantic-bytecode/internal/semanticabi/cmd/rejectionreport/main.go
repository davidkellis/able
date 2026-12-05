package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticabi/programlower"
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
)

const expectedPreflightFunctions = 11

var candidateFixtures = []string{
	"06_08_array_ops_mutability",
	"11_00_errors_match_loop_combo",
	"06_07_iterator_pipeline",
	"10_04_interface_dispatch_defaults_generics",
	"13_04_import_alias_selective_dynimport",
	"12_02_future_fairness_cancellation",
}

var classificationFixtures = []string{
	"04_02_primitives_truthiness_numeric",
	"06_08_array_ops_mutability",
	"07_02_lambdas_closures_capture",
	"11_00_errors_match_loop_combo",
	"06_07_iterator_pipeline",
	"10_04_interface_dispatch_defaults_generics",
	"13_01_package_structure_modules",
	"13_04_import_alias_selective_dynimport",
	"12_02_future_fairness_cancellation",
	"12_05_concurrency_channel_ping_pong",
	"12_05_mutex_lock_unlock",
	"06_12_19_stdlib_concurrency_channel_mutex_queue",
}

type report struct {
	Kind            string                 `json:"kind"`
	SchemaVersion   int                    `json:"schema_version"`
	Decision        string                 `json:"decision"`
	Programs        []programReport        `json:"programs"`
	Rejections      []rejectionReport      `json:"function_rejections"`
	DynamicFeatures []dynamicFeatureReport `json:"unresolved_call_features"`
	OwnerRanking    []ownerReport          `json:"owner_ranking"`
	Candidate       *ownerReport           `json:"qualified_candidate,omitempty"`
	Gates           gates                  `json:"gates"`
	Exclusions      []string               `json:"exclusions"`
	NextLane        string                 `json:"required_next_lane"`
}

type programReport struct {
	Name               string `json:"name"`
	Modules            int    `json:"modules"`
	Functions          int    `json:"functions"`
	FlowFunctions      int    `json:"flow_functions"`
	PreflightFunctions int    `json:"preflight_functions"`
	RejectionReasons   int    `json:"rejection_reasons"`
	DynamicFeatures    int    `json:"unresolved_dynamic_features"`
	CandidateScope     bool   `json:"candidate_scope"`
}

type rejectionReport struct {
	Program    string `json:"program"`
	Package    string `json:"package"`
	Function   string `json:"function"`
	SourcePath string `json:"source_path"`
	Category   string `json:"category"`
	Detail     string `json:"detail"`
	Owner      string `json:"general_owner"`
	Eligible   bool   `json:"candidate_eligible"`
}

type dynamicFeatureReport struct {
	Program          string `json:"program"`
	Name             string `json:"name"`
	OwnerFunction    string `json:"owner_function,omitempty"`
	OwnerInitializer int64  `json:"owner_initializer,omitempty"`
	Required         bool   `json:"required"`
	Classification   string `json:"classification"`
	Owner            string `json:"general_owner"`
	Eligible         bool   `json:"candidate_eligible"`
}

type ownerReport struct {
	Owner     string   `json:"owner"`
	Programs  []string `json:"programs"`
	Functions int      `json:"functions"`
	Eligible  bool     `json:"candidate_eligible"`
}

type gates struct {
	SixProgramsFrozen            bool `json:"six_programs_frozen"`
	AllPreflightFunctionsClassed bool `json:"all_preflight_functions_classified"`
	OneReasonPerFunction         bool `json:"one_reason_per_preflight_function"`
	DynamicBoundarySeparated     bool `json:"dynamic_boundary_separated"`
	ThreeUnlikePrograms          bool `json:"three_unlike_programs_share_owner"`
	ExecutionCodeRetained        bool `json:"execution_code_retained"`
	ProductionSelectionChanged   bool `json:"production_selection_changed"`
}

type fixtureManifest struct {
	Entry  string            `json:"entry"`
	Env    map[string]string `json:"env"`
	Expect struct {
		TypecheckDiagnostics []string `json:"typecheckDiagnostics"`
	} `json:"expect"`
}

func main() {
	projectRoot := flag.String("project-root", ".", "Able repository root")
	stdlibRoot := flag.String("stdlib-root", "", "canonical able-stdlib source root")
	outPath := flag.String("out", "", "report output path")
	scope := flag.String("scope", "representative", "report scope: representative or corpus")
	check := flag.Bool("check", false, "fail if the checked-in report is stale")
	flag.Parse()
	if *outPath == "" {
		fatalf("-out is required")
	}
	root, err := filepath.Abs(*projectRoot)
	if err != nil {
		fatalf("%v", err)
	}
	if *stdlibRoot == "" {
		*stdlibRoot = filepath.Join(root, "..", "able-stdlib", "src")
	}
	var generated []byte
	switch *scope {
	case "representative":
		generated, err = buildReport(root, *stdlibRoot)
	case "corpus":
		generated, err = buildCorpusReport(root, *stdlibRoot)
	default:
		fatalf("unsupported -scope %q", *scope)
	}
	if err != nil {
		fatalf("%v", err)
	}
	if *check {
		current, err := os.ReadFile(*outPath)
		if err != nil {
			fatalf("read %s: %v", *outPath, err)
		}
		if !bytes.Equal(current, generated) {
			fatalf("%s is stale; regenerate the %s rejection report", *outPath, *scope)
		}
		return
	}
	if err := os.WriteFile(*outPath, generated, 0o644); err != nil {
		fatalf("write %s: %v", *outPath, err)
	}
}

func buildReport(root, stdlibRoot string) ([]byte, error) {
	result := report{
		Kind:          "able-semanticruntime-m5rr-exact-rejection-census",
		SchemaVersion: 1,
		Exclusions: []string{
			"explicit dynamic imports as static lowering candidates",
			"named-container or non-primitive nominal special cases",
			"benchmark-specific execution rules",
			"runtime selection or default-engine changes",
			"compiler, stdlib, language, dependency, or WASM changes",
		},
	}
	ownerPrograms := make(map[string]map[string]bool)
	ownerFunctions := make(map[string]int)
	totalPreflight := 0
	for index, name := range classificationFixtures {
		program, coverage, loaded, err := loadAndLower(
			root,
			stdlibRoot,
			name,
			uint64(5_500+index),
		)
		if err != nil {
			return nil, err
		}
		dynamic := requiredUnresolvedFeatures(name, program, loaded)
		candidateScope := contains(candidateFixtures, name)
		result.Programs = append(result.Programs, programReport{
			Name:               name,
			Modules:            coverage.Modules,
			Functions:          coverage.Functions,
			FlowFunctions:      coverage.FlowFunctions,
			PreflightFunctions: coverage.PreflightFunctions,
			RejectionReasons:   len(coverage.FlowRejections),
			DynamicFeatures:    len(dynamic),
			CandidateScope:     candidateScope,
		})
		totalPreflight += coverage.PreflightFunctions
		for _, reason := range coverage.FlowRejections {
			owner := generalOwner(reason)
			eligible := reason.Category != programlower.FlowRejectionDynamicBoundary
			result.Rejections = append(result.Rejections, rejectionReport{
				Program: name, Package: reason.Package,
				Function:   reason.Function,
				SourcePath: normalizedSourcePath(root, reason.SourcePath),
				Category:   reason.Category, Detail: reason.Detail,
				Owner: owner, Eligible: eligible,
			})
			if eligible && candidateScope {
				if ownerPrograms[owner] == nil {
					ownerPrograms[owner] = make(map[string]bool)
				}
				ownerPrograms[owner][name] = true
				ownerFunctions[owner]++
			}
		}
		result.DynamicFeatures = append(result.DynamicFeatures, dynamic...)
		for _, feature := range dynamic {
			if !feature.Eligible || !candidateScope {
				continue
			}
			if ownerPrograms[feature.Owner] == nil {
				ownerPrograms[feature.Owner] = make(map[string]bool)
			}
			ownerPrograms[feature.Owner][name] = true
			ownerFunctions[feature.Owner]++
		}
	}
	sortRejections(result.Rejections)
	sortDynamicFeatures(result.DynamicFeatures)
	result.OwnerRanking = rankOwners(ownerPrograms, ownerFunctions)
	for index := range result.OwnerRanking {
		if len(result.OwnerRanking[index].Programs) >= 3 &&
			result.OwnerRanking[index].Eligible {
			candidate := result.OwnerRanking[index]
			result.Candidate = &candidate
			break
		}
	}
	result.Gates = gates{
		SixProgramsFrozen:            candidateProgramsFrozen(result.Programs),
		AllPreflightFunctionsClassed: totalPreflight == expectedPreflightFunctions,
		OneReasonPerFunction:         len(result.Rejections) == totalPreflight,
		DynamicBoundarySeparated:     dynamicBoundarySeparated(result),
		ThreeUnlikePrograms:          result.Candidate != nil,
		ExecutionCodeRetained:        false,
		ProductionSelectionChanged:   false,
	}
	if result.Candidate != nil {
		result.Decision = "advance-shared-general-owner-without-execution-change"
		result.NextLane = "M5MR-general-" + result.Candidate.Owner
	} else {
		result.Decision = "retain-rejection-evidence-no-shared-owner"
		result.NextLane = "M5R-review-separate-program-image-gaps"
	}
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

func loadAndLower(
	root, stdlibRoot, name string,
	programID uint64,
) (*semanticabi.ProgramImage, programlower.ProgramCoverage, *driver.Program, error) {
	fixtureRoot := filepath.Join(root, "v12", "fixtures", "exec")
	fixtureDir := filepath.Join(fixtureRoot, name)
	content, err := os.ReadFile(filepath.Join(fixtureDir, "manifest.json"))
	if err != nil {
		return nil, programlower.ProgramCoverage{}, nil, fmt.Errorf("%s manifest: %w", name, err)
	}
	var manifest fixtureManifest
	if err := json.Unmarshal(content, &manifest); err != nil {
		return nil, programlower.ProgramCoverage{}, nil, fmt.Errorf("%s manifest: %w", name, err)
	}
	entry := manifest.Entry
	if entry == "" {
		entry = "main.able"
	}
	searchPaths := []driver.SearchPath{
		{
			Path: fixtureRoot, Kind: driver.RootUser,
			StdlibSource: driver.StdlibSourceWorkspace,
		},
		{
			Path: filepath.Join(root, "v12", "kernel", "src"),
			Kind: driver.RootStdlib, StdlibSource: driver.StdlibSourceWorkspace,
		},
		{
			Path: stdlibRoot, Kind: driver.RootStdlib,
			StdlibSource: driver.StdlibSourceWorkspace,
		},
	}
	envValues := make([]string, 0, len(manifest.Env))
	for _, value := range manifest.Env {
		envValues = append(envValues, value)
	}
	sort.Strings(envValues)
	for _, value := range envValues {
		for _, candidate := range filepath.SplitList(value) {
			if !filepath.IsAbs(candidate) {
				candidate = filepath.Join(fixtureDir, candidate)
			}
			searchPaths = append(searchPaths, driver.SearchPath{
				Path: candidate, Kind: driver.RootUser,
				StdlibSource: driver.StdlibSourceWorkspace,
			})
		}
	}
	loader, err := driver.NewLoader(searchPaths)
	if err != nil {
		return nil, programlower.ProgramCoverage{}, nil, fmt.Errorf("%s loader: %w", name, err)
	}
	loaded, err := loader.Load(filepath.Join(fixtureDir, entry))
	loader.Close()
	if err != nil {
		return nil, programlower.ProgramCoverage{}, nil, fmt.Errorf("%s load: %w", name, err)
	}
	checked, err := programlower.CheckProgram(loaded)
	if err != nil {
		return nil, programlower.ProgramCoverage{}, nil, fmt.Errorf("%s check: %w", name, err)
	}
	if diagnostics := checked.Result().Diagnostics; len(diagnostics) != 0 {
		messages := make([]string, 0, len(diagnostics))
		for _, diagnostic := range diagnostics {
			messages = append(
				messages,
				diagnostic.Package+": "+diagnostic.Diagnostic.Message,
			)
		}
		sort.Strings(messages)
		return nil, programlower.ProgramCoverage{}, nil, fmt.Errorf(
			"%s check: %d diagnostic(s): %s",
			name,
			len(diagnostics),
			strings.Join(messages, " | "),
		)
	}
	program, coverage, err := checked.Lower(root, programID, programlower.Options{
		HostFunctions: map[string]string{"able.math.hypot": "f64"},
	})
	if err != nil {
		return nil, coverage, nil, fmt.Errorf("%s lower: %w", name, err)
	}
	return program, coverage, loaded, nil
}

func requiredUnresolvedFeatures(
	programName string,
	program *semanticabi.ProgramImage,
	loaded *driver.Program,
) []dynamicFeatureReport {
	static, dynamic := importBindingClasses(loaded)
	result := make([]dynamicFeatureReport, 0)
	for _, feature := range program.Features {
		if feature.Kind != semanticabi.ProgramFeatureDynamic ||
			feature.Flags&semanticabi.ProgramFeatureRequired == 0 {
			continue
		}
		current := dynamicFeatureReport{
			Program:          programName,
			Name:             program.Strings[feature.Name],
			Required:         true,
			OwnerInitializer: -1,
			Classification:   "unresolved-dynamic-call",
			Owner:            "explicit-dynamic-boundary",
			Eligible:         false,
		}
		ownerPackage := ""
		if feature.OwnerFunction != semanticabi.NoIndex {
			function := program.Functions[feature.OwnerFunction]
			ownerPackage = program.Strings[function.Package]
			current.OwnerFunction = program.Strings[function.Package] +
				"." + program.Strings[function.QualifiedName]
		}
		if feature.OwnerInitializer != semanticabi.NoIndex {
			current.OwnerInitializer = int64(feature.OwnerInitializer)
		}
		switch {
		case static[ownerPackage][current.Name]:
			current.Classification = "unresolved-static-import-call"
			current.Owner = "static-import-call-resolution"
			current.Eligible = true
		case dynamic[ownerPackage][current.Name]:
			current.Classification = "explicit-dynamic-import"
		}
		result = append(result, current)
	}
	return result
}

func importBindingClasses(
	loaded *driver.Program,
) (map[string]map[string]bool, map[string]map[string]bool) {
	static := make(map[string]map[string]bool)
	dynamic := make(map[string]map[string]bool)
	for _, module := range loaded.Modules {
		static[module.Package] = make(map[string]bool)
		dynamic[module.Package] = make(map[string]bool)
		for _, statement := range module.AST.Imports {
			addImportBindings(
				static[module.Package],
				statement.PackagePath,
				statement.Selectors,
				statement.Alias,
			)
		}
		for _, statement := range module.AST.Body {
			value, ok := statement.(*ast.DynImportStatement)
			if !ok {
				continue
			}
			addImportBindings(
				dynamic[module.Package],
				value.PackagePath,
				value.Selectors,
				value.Alias,
			)
		}
	}
	return static, dynamic
}

func addImportBindings(
	result map[string]bool,
	path []*ast.Identifier,
	selectors []*ast.ImportSelector,
	alias *ast.Identifier,
) {
	if len(selectors) == 0 {
		name := ""
		if alias != nil {
			name = alias.Name
		} else if len(path) != 0 && path[len(path)-1] != nil {
			name = path[len(path)-1].Name
		}
		if name != "" {
			result[name] = true
		}
		return
	}
	for _, selector := range selectors {
		if selector == nil || selector.Name == nil {
			continue
		}
		name := selector.Name.Name
		if selector.Alias != nil {
			name = selector.Alias.Name
		}
		result[name] = true
	}
}

func generalOwner(reason programlower.FlowRejection) string {
	switch reason.Category {
	case programlower.FlowRejectionUnsupportedMatchPattern:
		return "match-pattern-lowering"
	case programlower.FlowRejectionDynamicBoundary:
		return "explicit-dynamic-boundary"
	case programlower.FlowRejectionUnsupportedAST:
		detail := strings.TrimPrefix(reason.Detail, "unsupported AST node ")
		return "ast-node-" + slug(detail)
	case programlower.FlowRejectionIncompatibleMove:
		return "register-move-assignability"
	default:
		return slug(reason.Category + "-" + reason.Detail)
	}
}

func slug(value string) string {
	var result strings.Builder
	dash := false
	for _, current := range strings.ToLower(value) {
		if current >= 'a' && current <= 'z' ||
			current >= '0' && current <= '9' {
			result.WriteRune(current)
			dash = false
		} else if result.Len() != 0 && !dash {
			result.WriteByte('-')
			dash = true
		}
	}
	return strings.Trim(result.String(), "-")
}

func rankOwners(
	programs map[string]map[string]bool,
	functions map[string]int,
) []ownerReport {
	result := make([]ownerReport, 0, len(programs))
	for owner, set := range programs {
		names := make([]string, 0, len(set))
		for name := range set {
			names = append(names, name)
		}
		sort.Strings(names)
		result = append(result, ownerReport{
			Owner: owner, Programs: names, Functions: functions[owner],
			Eligible: true,
		})
	}
	sort.Slice(result, func(left, right int) bool {
		if len(result[left].Programs) != len(result[right].Programs) {
			return len(result[left].Programs) > len(result[right].Programs)
		}
		if result[left].Functions != result[right].Functions {
			return result[left].Functions > result[right].Functions
		}
		return result[left].Owner < result[right].Owner
	})
	return result
}

func dynamicBoundarySeparated(value report) bool {
	if len(value.DynamicFeatures) == 0 {
		return false
	}
	for _, reason := range value.Rejections {
		if reason.Category == programlower.FlowRejectionDynamicBoundary &&
			reason.Eligible {
			return false
		}
	}
	explicit, unresolvedStatic := false, false
	for _, feature := range value.DynamicFeatures {
		if feature.Classification == "explicit-dynamic-import" &&
			!feature.Eligible {
			explicit = true
		}
		if feature.Classification == "unresolved-static-import-call" &&
			feature.Eligible {
			unresolvedStatic = true
		}
	}
	return explicit && unresolvedStatic
}

func candidateProgramsFrozen(programs []programReport) bool {
	count := 0
	for _, current := range programs {
		if current.CandidateScope {
			count++
		}
	}
	return count == len(candidateFixtures)
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func sortRejections(values []rejectionReport) {
	sort.Slice(values, func(left, right int) bool {
		a, b := values[left], values[right]
		if a.Program != b.Program {
			return a.Program < b.Program
		}
		if a.Package != b.Package {
			return a.Package < b.Package
		}
		return a.Function < b.Function
	})
}

func sortDynamicFeatures(values []dynamicFeatureReport) {
	sort.Slice(values, func(left, right int) bool {
		a, b := values[left], values[right]
		if a.Program != b.Program {
			return a.Program < b.Program
		}
		if a.OwnerFunction != b.OwnerFunction {
			return a.OwnerFunction < b.OwnerFunction
		}
		if a.OwnerInitializer != b.OwnerInitializer {
			return a.OwnerInitializer < b.OwnerInitializer
		}
		return a.Name < b.Name
	})
}

func normalizedSourcePath(root, source string) string {
	if relative, err := filepath.Rel(root, source); err == nil &&
		relative != "." && !strings.HasPrefix(relative, "..") {
		return filepath.ToSlash(relative)
	}
	return filepath.ToSlash(source)
}

func fatalf(format string, arguments ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", arguments...)
	os.Exit(1)
}
