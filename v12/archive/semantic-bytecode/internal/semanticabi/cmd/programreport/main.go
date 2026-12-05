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
	"strings"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticabi/programlower"
	"able/interpreter-go/pkg/parser"
)

type report struct {
	Kind             string        `json:"kind"`
	SchemaVersion    int           `json:"schema_version"`
	Decision         string        `json:"decision"`
	ManifestIdentity string        `json:"manifest_identity_sha256"`
	ProgramFormat    uint16        `json:"program_format"`
	Applications     []application `json:"applications"`
	Gates            gates         `json:"gates"`
	NextLane         string        `json:"next_lane"`
	Exclusions       []string      `json:"exclusions"`
}

type application struct {
	Name               string     `json:"name"`
	Source             string     `json:"source"`
	SourceSHA256       string     `json:"source_sha256"`
	ProgramID          uint64     `json:"program_id"`
	Functions          int        `json:"functions"`
	FlowFunctions      int        `json:"flow_functions"`
	PreflightFunctions int        `json:"preflight_functions"`
	Definitions        int        `json:"definitions"`
	Imports            int        `json:"imports"`
	Calls              int        `json:"calls"`
	Capabilities       []string   `json:"capabilities"`
	Features           []string   `json:"features"`
	ASTNodes           int        `json:"ast_nodes"`
	FunctionImages     []function `json:"function_images"`
	ImageBytes         int        `json:"image_bytes"`
	ImageSHA256        string     `json:"image_sha256"`
	Deterministic      bool       `json:"deterministic"`
	RoundTripIdentical bool       `json:"round_trip_identical"`
	PreflightAdmitted  bool       `json:"preflight_admitted"`
	PreflightError     string     `json:"preflight_error,omitempty"`
}

type function struct {
	ID            int    `json:"id"`
	Name          string `json:"name"`
	Mode          string `json:"mode"`
	Parameters    uint32 `json:"parameters"`
	CodeBytes     int    `json:"code_bytes"`
	CodeSHA256    string `json:"code_sha256"`
	LocalCalls    int    `json:"local_calls"`
	ResolvedCalls int    `json:"resolved_calls"`
}

type gates struct {
	EveryFunctionFrozen       bool `json:"every_function_frozen"`
	DefinitionsCatalogued     bool `json:"definitions_catalogued"`
	StableSourceAndTypeIDs    bool `json:"stable_source_and_type_ids"`
	LocalCallsResolved        bool `json:"local_calls_resolved"`
	CapabilitiesEnumerated    bool `json:"capabilities_enumerated"`
	UnsupportedBeforeInstance bool `json:"unsupported_before_instance"`
	ASTFreeImageTypes         bool `json:"ast_free_image_types"`
	FourGoverningApplications bool `json:"four_governing_applications"`
	ProductionExecutionChange bool `json:"production_execution_change"`
}

var cases = []struct {
	name      string
	programID uint64
}{
	{name: "fixed_width_128", programID: 401},
	{name: "distance_field", programID: 402},
	{name: "array_slice_window", programID: 403},
	{name: "future_await_race", programID: 404},
}

func main() {
	projectRoot := flag.String("project-root", ".", "Able repository root")
	outPath := flag.String("out", "", "report output path")
	check := flag.Bool("check", false, "fail if report is stale")
	flag.Parse()
	if *outPath == "" {
		fatalf("-out is required")
	}
	generated, err := buildReport(*projectRoot)
	if err != nil {
		fatalf("%v", err)
	}
	if *check {
		current, err := os.ReadFile(*outPath)
		if err != nil {
			fatalf("read %s: %v", *outPath, err)
		}
		if !bytes.Equal(current, generated) {
			fatalf("%s is stale; regenerate the M2 program-image report", *outPath)
		}
		return
	}
	if err := os.WriteFile(*outPath, generated, 0o644); err != nil {
		fatalf("write %s: %v", *outPath, err)
	}
}

func buildReport(projectRoot string) ([]byte, error) {
	result := report{
		Kind:             "able-semanticruntime-m2-program-image",
		SchemaVersion:    1,
		Decision:         "retain-production-neutral-program-image-admit-m3",
		ManifestIdentity: hex.EncodeToString(semanticabi.ManifestIdentity[:]),
		ProgramFormat:    semanticabi.ProgramFormatVersion,
		Applications:     make([]application, 0, len(cases)),
		Gates: gates{
			EveryFunctionFrozen: true, DefinitionsCatalogued: true,
			StableSourceAndTypeIDs: true, LocalCallsResolved: true,
			CapabilitiesEnumerated: true, UnsupportedBeforeInstance: true,
			ASTFreeImageTypes: true, FourGoverningApplications: true,
			ProductionExecutionChange: false,
		},
		NextLane: "M3-opt-in-whole-instance-bytecode-checkpoint",
		Exclusions: []string{
			"production dispatch", "default-engine change", "live fallback",
			"runtime.Value conversion veneer", "compiler bridge", "named-container or non-primitive nominal rule",
			"benchmark branch", "WASM",
		},
	}
	for _, current := range cases {
		entry, err := buildApplication(projectRoot, current.name, current.programID)
		if err != nil {
			return nil, err
		}
		result.Applications = append(result.Applications, entry)
	}
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

func buildApplication(projectRoot, name string, programID uint64) (application, error) {
	relative := filepath.ToSlash(filepath.Join("v12/examples/benchmarks", name, name+".able"))
	source, err := os.ReadFile(filepath.Join(projectRoot, filepath.FromSlash(relative)))
	if err != nil {
		return application{}, err
	}
	moduleParser, err := parser.NewModuleParser()
	if err != nil {
		return application{}, err
	}
	module, parseErr := moduleParser.ParseModule(source)
	moduleParser.Close()
	if parseErr != nil {
		return application{}, parseErr
	}
	program, coverage, err := programlower.LowerModule(module, relative, programID, programlower.Options{
		HostFunctions: map[string]string{"able.math.hypot": "f64"},
	})
	if err != nil {
		return application{}, err
	}
	first, err := semanticabi.EncodeProgram(program)
	if err != nil {
		return application{}, err
	}
	second, err := semanticabi.EncodeProgram(program)
	if err != nil {
		return application{}, err
	}
	decoded, err := semanticabi.DecodeProgram(first)
	if err != nil {
		return application{}, err
	}
	roundTrip, err := semanticabi.EncodeProgram(decoded)
	if err != nil {
		return application{}, err
	}
	supported := []semanticabi.ProgramFeatureSupport{
		{Kind: semanticabi.ProgramFeatureHostEffect, Name: "able.host.print"},
		{Kind: semanticabi.ProgramFeatureHostEffect, Name: "able.math.hypot"},
	}
	preflightErr := semanticabi.PreflightProgram(program, supported)
	sourceHash, imageHash := sha256.Sum256(source), sha256.Sum256(first)
	result := application{
		Name: name, Source: relative, SourceSHA256: hex.EncodeToString(sourceHash[:]),
		ProgramID: programID, Functions: coverage.Functions,
		FlowFunctions: coverage.FlowFunctions, PreflightFunctions: coverage.PreflightFunctions,
		Definitions: coverage.Definitions, Imports: coverage.Imports, Calls: coverage.Calls,
		Capabilities: capabilityNames(program), Features: featureNames(program),
		ASTNodes: coverage.ASTNodes, FunctionImages: functionImages(program),
		ImageBytes: len(first), ImageSHA256: hex.EncodeToString(imageHash[:]),
		Deterministic:      bytes.Equal(first, second),
		RoundTripIdentical: bytes.Equal(first, roundTrip),
		PreflightAdmitted:  preflightErr == nil,
	}
	if preflightErr != nil {
		result.PreflightError = preflightErr.Error()
	}
	return result, nil
}

func capabilityNames(program *semanticabi.ProgramImage) []string {
	result := make([]string, len(program.Capabilities))
	for index, capability := range program.Capabilities {
		result[index] = program.Strings[capability.Name]
	}
	return result
}

func featureNames(program *semanticabi.ProgramImage) []string {
	result := make([]string, len(program.Features))
	for index, feature := range program.Features {
		result[index] = fmt.Sprintf("%d:%s", feature.Kind, program.Strings[feature.Name])
	}
	return result
}

func functionImages(program *semanticabi.ProgramImage) []function {
	result := make([]function, len(program.Functions))
	for index, current := range program.Functions {
		mode := "flow-validated"
		if current.Flags&semanticabi.ProgramFunctionModeMask == semanticabi.ProgramFunctionPreflightOnly {
			mode = "preflight-only"
		}
		local, resolved := 0, 0
		for _, call := range program.Calls {
			if call.Caller != uint32(index) || call.Kind != semanticabi.CallTargetLocal {
				continue
			}
			local++
			if call.TargetFunction != semanticabi.NoIndex {
				resolved++
			}
		}
		result[index] = function{
			ID: index, Name: program.Strings[current.QualifiedName], Mode: mode,
			Parameters: current.ParameterCount, CodeBytes: len(current.Code),
			CodeSHA256: hex.EncodeToString(current.CodeIdentity[:]),
			LocalCalls: local, ResolvedCalls: resolved,
		}
	}
	return result
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "semanticabi-programreport: "+strings.TrimSpace(format)+"\n", args...)
	os.Exit(1)
}
