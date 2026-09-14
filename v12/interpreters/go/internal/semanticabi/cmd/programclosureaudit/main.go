package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticabi/programlower"
	"able/interpreter-go/pkg/driver"
)

type report struct {
	Kind          string        `json:"kind"`
	SchemaVersion int           `json:"schema_version"`
	Decision      string        `json:"decision"`
	Applications  []application `json:"applications"`
	Gates         gates         `json:"gates"`
	NextLane      string        `json:"next_lane"`
	Exclusions    []string      `json:"exclusions"`
}

type application struct {
	Name                           string         `json:"name"`
	LoadedModules                  int            `json:"loaded_modules"`
	LoadedPackages                 []string       `json:"loaded_packages"`
	LoadedSourceSHA256             string         `json:"loaded_source_sha256"`
	EntryImageSHA256               string         `json:"entry_image_sha256"`
	ExpectedFunctions              int            `json:"expected_functions"`
	CataloguedFunctions            int            `json:"catalogued_functions"`
	MissingFunctions               int            `json:"missing_functions"`
	MissingFunctionExamples        []string       `json:"missing_function_examples"`
	ExpectedDefinitions            int            `json:"expected_definitions"`
	CataloguedDefinitions          int            `json:"catalogued_definitions"`
	MissingDefinitions             int            `json:"missing_definitions"`
	MissingDefinitionExamples      []string       `json:"missing_definition_examples"`
	UnfrozenInitializers           int            `json:"unfrozen_initializers"`
	UnresolvedOrdinaryCalls        int            `json:"unresolved_ordinary_calls"`
	ClosureComplete                bool           `json:"closure_complete"`
	ReachableFunctions             int            `json:"reachable_functions"`
	FlowReachableFunctions         int            `json:"flow_reachable_functions"`
	StructuralReachable            int            `json:"structural_reachable_functions"`
	StructuralExamples             []string       `json:"structural_reachable_examples"`
	ReachableUnresolvedCalls       int            `json:"reachable_unresolved_calls"`
	ReachableUnresolved            []string       `json:"reachable_unresolved_examples"`
	ReachableFlowErrors            map[string]int `json:"reachable_flow_errors"`
	ExecutionClosureAdmitted       bool           `json:"execution_closure_admitted"`
	WholeProgramFunctions          int            `json:"whole_program_functions"`
	WholeProgramFlowFunctions      int            `json:"whole_program_flow_functions"`
	WholeProgramPreflightFunctions int            `json:"whole_program_preflight_functions"`
	WholeProgramDefinitions        int            `json:"whole_program_definitions"`
	WholeProgramDefinitionMembers  int            `json:"whole_program_definition_members"`
	WholeProgramGlobals            int            `json:"whole_program_globals"`
	WholeProgramInitializers       int            `json:"whole_program_initializers"`
	WholeProgramCalls              int            `json:"whole_program_calls"`
	WholeProgramResolvedCalls      int            `json:"whole_program_resolved_calls"`
	WholeProgramDynamicCalls       int            `json:"whole_program_dynamic_calls"`
	WholeProgramDynamicExamples    []string       `json:"whole_program_dynamic_examples"`
	WholeProgramReachableFunctions int            `json:"whole_program_reachable_functions"`
	WholeProgramRequiredFeatures   int            `json:"whole_program_required_features"`
	WholeProgramImageBytes         int            `json:"whole_program_image_bytes"`
	WholeProgramImageSHA256        string         `json:"whole_program_image_sha256"`
	WholeProgramDeterministic      bool           `json:"whole_program_deterministic"`
	WholeProgramRoundTrip          bool           `json:"whole_program_round_trip"`
	WholeProgramClosureComplete    bool           `json:"whole_program_closure_complete"`
	WholeProgramPreflightAdmitted  bool           `json:"whole_program_preflight_admitted"`
	WholeProgramPreflightError     string         `json:"whole_program_preflight_error,omitempty"`
}

type gates struct {
	CompleteDependencyClosure bool `json:"complete_dependency_closure"`
	EveryFunctionFrozen       bool `json:"every_function_frozen"`
	EveryDefinitionFrozen     bool `json:"every_definition_frozen"`
	EveryInitializerFrozen    bool `json:"every_initializer_frozen"`
	OrdinaryCallsResolved     bool `json:"ordinary_calls_resolved"`
	DeterministicRoundTrip    bool `json:"deterministic_round_trip"`
	PreflightAdmitted         bool `json:"preflight_admitted"`
	LiveSemanticInstance      bool `json:"live_semantic_instance"`
	ProductionExecutionChange bool `json:"production_execution_change"`
}

var cases = []struct {
	name      string
	programID uint64
}{
	{name: "fixed_width_128", programID: 501},
	{name: "distance_field", programID: 502},
	{name: "array_slice_window", programID: 503},
}

func main() {
	projectRoot := flag.String("project-root", ".", "Able repository root")
	stdlibRoot := flag.String("stdlib-root", "", "canonical able-stdlib source root")
	outPath := flag.String("out", "", "report output path")
	check := flag.Bool("check", false, "fail if report is stale")
	flag.Parse()
	if *outPath == "" {
		fatalf("-out is required")
	}
	if *stdlibRoot == "" {
		*stdlibRoot = filepath.Join(*projectRoot, "..", "able-stdlib", "src")
	}
	generated, err := buildReport(*projectRoot, *stdlibRoot)
	if err != nil {
		fatalf("%v", err)
	}
	if *check {
		current, err := os.ReadFile(*outPath)
		if err != nil {
			fatalf("read %s: %v", *outPath, err)
		}
		if !bytes.Equal(current, generated) {
			fatalf("%s is stale; regenerate the M2R closure report", *outPath)
		}
		return
	}
	if err := os.WriteFile(*outPath, generated, 0o644); err != nil {
		fatalf("write %s: %v", *outPath, err)
	}
}

func buildReport(projectRoot, stdlibRoot string) ([]byte, error) {
	projectRoot, err := filepath.Abs(projectRoot)
	if err != nil {
		return nil, fmt.Errorf("resolve project root: %w", err)
	}
	stdlibRoot, err = filepath.Abs(stdlibRoot)
	if err != nil {
		return nil, fmt.Errorf("resolve stdlib root: %w", err)
	}
	result := report{
		Kind:          "able-semanticruntime-m2r-whole-program-closure",
		SchemaVersion: 1,
		Decision:      "retain-complete-whole-program-image-restore-m3-admission",
		Applications:  make([]application, 0, len(cases)),
		Gates: gates{
			ProductionExecutionChange: false,
		},
		NextLane: "M3-live-semantic-executor-opt-in",
		Exclusions: []string{
			"semantic executor", "production dispatch", "default-engine change",
			"live fallback", "runtime.Value conversion veneer",
			"named-container or non-primitive nominal rule", "benchmark branch",
			"compiler bridge", "WASM",
		},
	}
	for _, current := range cases {
		entry, err := auditApplication(projectRoot, stdlibRoot, current.name, current.programID)
		if err != nil {
			return nil, err
		}
		result.Applications = append(result.Applications, entry)
	}
	result.Gates.CompleteDependencyClosure = everyApplication(result.Applications, func(entry application) bool {
		return entry.WholeProgramClosureComplete
	})
	result.Gates.EveryFunctionFrozen = everyApplication(result.Applications, func(entry application) bool {
		return entry.WholeProgramFunctions == entry.ExpectedFunctions
	})
	result.Gates.EveryDefinitionFrozen = everyApplication(result.Applications, func(entry application) bool {
		return entry.WholeProgramDefinitions >= entry.ExpectedDefinitions
	})
	result.Gates.EveryInitializerFrozen = everyApplication(result.Applications, func(entry application) bool {
		return entry.WholeProgramClosureComplete && entry.WholeProgramInitializers > 0
	})
	result.Gates.OrdinaryCallsResolved = everyApplication(result.Applications, func(entry application) bool {
		return entry.WholeProgramCalls == entry.WholeProgramResolvedCalls &&
			entry.ReachableUnresolvedCalls == 0 &&
			entry.WholeProgramReachableFunctions == entry.ReachableFunctions
	})
	result.Gates.DeterministicRoundTrip = everyApplication(result.Applications, func(entry application) bool {
		return entry.WholeProgramDeterministic && entry.WholeProgramRoundTrip
	})
	result.Gates.PreflightAdmitted = everyApplication(result.Applications, func(entry application) bool {
		return entry.WholeProgramPreflightAdmitted
	})
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

func auditApplication(projectRoot, stdlibRoot, name string, programID uint64) (application, error) {
	entryPath := filepath.Join(projectRoot, "v12", "examples", "benchmarks", name, name+".able")
	loader, err := driver.NewLoader([]driver.SearchPath{
		{
			Path:         filepath.Join(projectRoot, "v12", "kernel", "src"),
			Kind:         driver.RootStdlib,
			StdlibSource: driver.StdlibSourceWorkspace,
		},
		{
			Path:         stdlibRoot,
			Kind:         driver.RootStdlib,
			StdlibSource: driver.StdlibSourceWorkspace,
		},
	})
	if err != nil {
		return application{}, err
	}
	defer loader.Close()
	loaded, err := loader.Load(entryPath)
	if err != nil {
		return application{}, fmt.Errorf("%s: load: %w", name, err)
	}
	image, _, err := programlower.LowerModule(
		loaded.Entry.AST,
		filepath.ToSlash(entryPath),
		programID,
		programlower.Options{HostFunctions: map[string]string{"able.math.hypot": "f64"}},
	)
	if err != nil {
		return application{}, fmt.Errorf("%s: lower entry module: %w", name, err)
	}
	coverage, err := programlower.AuditProgramClosure(loaded, image)
	if err != nil {
		return application{}, fmt.Errorf("%s: audit closure: %w", name, err)
	}
	execution, err := programlower.AnalyzeExecutionClosure(
		loaded,
		programlower.Options{HostFunctions: map[string]string{"able.math.hypot": "f64"}},
	)
	if err != nil {
		return application{}, fmt.Errorf("%s: analyze execution closure: %w", name, err)
	}
	whole, wholeCoverage, err := programlower.LowerProgram(
		loaded,
		projectRoot,
		programID,
		programlower.Options{HostFunctions: map[string]string{"able.math.hypot": "f64"}},
	)
	if err != nil {
		return application{}, fmt.Errorf("%s: lower whole program: %w", name, err)
	}
	wholeAgain, _, err := programlower.LowerProgram(
		loaded,
		projectRoot,
		programID,
		programlower.Options{HostFunctions: map[string]string{"able.math.hypot": "f64"}},
	)
	if err != nil {
		return application{}, fmt.Errorf("%s: repeat whole program: %w", name, err)
	}
	wholeEncoded, err := semanticabi.EncodeProgram(whole)
	if err != nil {
		return application{}, fmt.Errorf("%s: encode whole program: %w", name, err)
	}
	wholeAgainEncoded, err := semanticabi.EncodeProgram(wholeAgain)
	if err != nil {
		return application{}, fmt.Errorf("%s: encode repeated whole program: %w", name, err)
	}
	wholeDecoded, err := semanticabi.DecodeProgram(wholeEncoded)
	if err != nil {
		return application{}, fmt.Errorf("%s: decode whole program: %w", name, err)
	}
	wholeRoundTrip, err := semanticabi.EncodeProgram(wholeDecoded)
	if err != nil {
		return application{}, fmt.Errorf("%s: re-encode whole program: %w", name, err)
	}
	wholeClosure, err := programlower.AuditProgramClosure(loaded, whole)
	if err != nil {
		return application{}, fmt.Errorf("%s: audit whole program: %w", name, err)
	}
	wholeIdentity := sha256.Sum256(wholeEncoded)
	sourceIdentity, packages, err := loadedSourceIdentity(loaded)
	if err != nil {
		return application{}, fmt.Errorf("%s: identify loaded sources: %w", name, err)
	}
	encoded, err := semanticabi.EncodeProgram(image)
	if err != nil {
		return application{}, fmt.Errorf("%s: encode entry image: %w", name, err)
	}
	imageIdentity := sha256.Sum256(encoded)
	wholeDynamic := dynamicProgramCallNames(whole)
	supported := []semanticabi.ProgramFeatureSupport{
		{Kind: semanticabi.ProgramFeatureHostEffect, Name: "able.host.print"},
		{Kind: semanticabi.ProgramFeatureHostEffect, Name: "able.math.hypot"},
	}
	preflightErr := semanticabi.PreflightProgram(whole, supported)
	preflightMessage := ""
	if preflightErr != nil {
		preflightMessage = preflightErr.Error()
	}
	return application{
		Name:                           name,
		LoadedModules:                  coverage.Modules,
		LoadedPackages:                 packages,
		LoadedSourceSHA256:             hex.EncodeToString(sourceIdentity[:]),
		EntryImageSHA256:               hex.EncodeToString(imageIdentity[:]),
		ExpectedFunctions:              coverage.ExpectedFunctions,
		CataloguedFunctions:            coverage.CataloguedFunctions,
		MissingFunctions:               len(coverage.MissingFunctions),
		MissingFunctionExamples:        examples(coverage.MissingFunctions),
		ExpectedDefinitions:            coverage.ExpectedDefinitions,
		CataloguedDefinitions:          coverage.CataloguedDefinitions,
		MissingDefinitions:             len(coverage.MissingDefinitions),
		MissingDefinitionExamples:      examples(coverage.MissingDefinitions),
		UnfrozenInitializers:           coverage.UnfrozenInitializers,
		UnresolvedOrdinaryCalls:        unresolvedOrdinaryCalls(image),
		ClosureComplete:                coverage.Complete(),
		ReachableFunctions:             execution.ReachableFunctions,
		FlowReachableFunctions:         execution.FlowFunctions,
		StructuralReachable:            execution.StructuralFunctions,
		StructuralExamples:             examples(execution.Structural),
		ReachableUnresolvedCalls:       execution.UnresolvedCalls,
		ReachableUnresolved:            examples(execution.Unresolved),
		ReachableFlowErrors:            execution.FlowErrors,
		ExecutionClosureAdmitted:       execution.Admitted(),
		WholeProgramFunctions:          wholeCoverage.Functions,
		WholeProgramFlowFunctions:      wholeCoverage.FlowFunctions,
		WholeProgramPreflightFunctions: wholeCoverage.PreflightFunctions,
		WholeProgramDefinitions:        wholeCoverage.Definitions,
		WholeProgramDefinitionMembers:  len(whole.DefinitionMembers),
		WholeProgramGlobals:            wholeCoverage.Globals,
		WholeProgramInitializers:       wholeCoverage.Initializers,
		WholeProgramCalls:              wholeCoverage.Calls,
		WholeProgramResolvedCalls:      wholeCoverage.ResolvedCalls,
		WholeProgramDynamicCalls:       len(wholeDynamic),
		WholeProgramDynamicExamples:    examples(wholeDynamic),
		WholeProgramReachableFunctions: countReachableFunctions(whole),
		WholeProgramRequiredFeatures:   countRequiredFeatures(whole),
		WholeProgramImageBytes:         len(wholeEncoded),
		WholeProgramImageSHA256:        hex.EncodeToString(wholeIdentity[:]),
		WholeProgramDeterministic:      bytes.Equal(wholeEncoded, wholeAgainEncoded),
		WholeProgramRoundTrip:          bytes.Equal(wholeEncoded, wholeRoundTrip),
		WholeProgramClosureComplete:    wholeClosure.Complete(),
		WholeProgramPreflightAdmitted:  preflightErr == nil,
		WholeProgramPreflightError:     preflightMessage,
	}, nil
}

func dynamicProgramCallNames(program *semanticabi.ProgramImage) []string {
	result := make([]string, 0)
	for _, call := range program.Calls {
		if call.Flags&semanticabi.ProgramCallDynamic == 0 {
			continue
		}
		caller := "initializer"
		if call.Caller != semanticabi.NoIndex {
			caller = program.Strings[program.Functions[call.Caller].QualifiedName]
		}
		result = append(result, caller+" -> "+program.Strings[call.Name])
	}
	sort.Strings(result)
	return result
}

func everyApplication(applications []application, predicate func(application) bool) bool {
	if len(applications) == 0 {
		return false
	}
	for _, entry := range applications {
		if !predicate(entry) {
			return false
		}
	}
	return true
}

func countReachableFunctions(program *semanticabi.ProgramImage) int {
	count := 0
	for _, function := range program.Functions {
		if function.Flags&semanticabi.ProgramFunctionReachable != 0 {
			count++
		}
	}
	return count
}

func countRequiredFeatures(program *semanticabi.ProgramImage) int {
	count := 0
	for _, feature := range program.Features {
		if feature.Flags&semanticabi.ProgramFeatureRequired != 0 {
			count++
		}
	}
	return count
}

func loadedSourceIdentity(loaded *driver.Program) ([32]byte, []string, error) {
	type source struct {
		pkg  string
		name string
		path string
	}
	sources := make([]source, 0)
	packages := make([]string, 0, len(loaded.Modules))
	for _, module := range loaded.Modules {
		packages = append(packages, module.Package)
		for _, path := range module.Files {
			sources = append(sources, source{
				pkg: module.Package, name: filepath.Base(path), path: path,
			})
		}
	}
	sort.Strings(packages)
	sort.Slice(sources, func(left, right int) bool {
		if sources[left].pkg != sources[right].pkg {
			return sources[left].pkg < sources[right].pkg
		}
		return sources[left].name < sources[right].name
	})
	hash := sha256.New()
	for _, current := range sources {
		data, err := os.ReadFile(current.path)
		if err != nil {
			return [32]byte{}, nil, err
		}
		fmt.Fprintf(hash, "%s\x00%s\x00%d\x00", current.pkg, current.name, len(data))
		_, _ = hash.Write(data)
	}
	var identity [32]byte
	copy(identity[:], hash.Sum(nil))
	return identity, packages, nil
}

func unresolvedOrdinaryCalls(image *semanticabi.ProgramImage) int {
	count := 0
	for _, call := range image.Calls {
		if call.TargetFunction == semanticabi.NoIndex &&
			call.Capability == semanticabi.NoIndex &&
			(call.Kind == semanticabi.CallTargetImported || call.Kind == semanticabi.CallTargetMember) {
			count++
		}
	}
	return count
}

func examples(values []string) []string {
	const limit = 5
	if len(values) <= limit {
		return values
	}
	return values[:limit]
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
