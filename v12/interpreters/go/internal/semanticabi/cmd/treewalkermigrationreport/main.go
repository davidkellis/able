package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticabi/programlower"
	"able/interpreter-go/pkg/driver"
)

type report struct {
	Kind             string          `json:"kind"`
	SchemaVersion    int             `json:"schema_version"`
	Decision         string          `json:"decision"`
	Source           sourceCensus    `json:"treewalker_source_census"`
	Owners           []owner         `json:"legacy_owners"`
	Routes           []route         `json:"ownership_routes"`
	Fixtures         fixtureCensus   `json:"fixture_corpus"`
	Admission        admissionCensus `json:"representative_image_admission"`
	Gates            gates           `json:"gates"`
	RequiredNextLane string          `json:"required_next_lane"`
	Exclusions       []string        `json:"exclusions"`
}

type sourceCensus struct {
	Files                  int      `json:"production_files"`
	Lines                  int      `json:"source_lines"`
	SourceSHA256           string   `json:"source_sha256"`
	RuntimeValueFiles      int      `json:"runtime_value_files"`
	RuntimeValueReferences int      `json:"runtime_value_references"`
	EnvironmentFiles       int      `json:"environment_files"`
	EnvironmentReferences  int      `json:"environment_references"`
	ASTIdentityFiles       int      `json:"ast_identity_files"`
	ASTIdentityReferences  int      `json:"ast_identity_references"`
	SemanticRuntimeImports []string `json:"semanticruntime_imports"`
	GoBindingImports       []string `json:"gobinding_imports"`
	Definition             string   `json:"definition"`
}

type owner struct {
	Type   string   `json:"type"`
	Fields []string `json:"ownership_fields"`
}

type route struct {
	Domain         string   `json:"domain"`
	LegacyOwners   []string `json:"legacy_owners"`
	SemanticOwner  string   `json:"semantic_owner"`
	ImageIdentity  string   `json:"image_identity"`
	RootCategory   string   `json:"root_category"`
	AdapterAllowed bool     `json:"adapter_allowed"`
	ModelComplete  bool     `json:"model_complete"`
}

type fixtureCensus struct {
	Total               int    `json:"total"`
	SourceBacked        int    `json:"source_backed"`
	Executable          int    `json:"executable"`
	TypecheckDiagnostic int    `json:"typecheck_diagnostic"`
	Setup               int    `json:"setup"`
	EnvironmentOverride int    `json:"environment_override"`
	CorpusSHA256        string `json:"corpus_sha256"`
}

type admissionCensus struct {
	Names                    []string            `json:"names"`
	Attempted                int                 `json:"attempted"`
	Loaded                   int                 `json:"loaded"`
	TypecheckedWithoutErrors int                 `json:"typechecked_without_errors"`
	ImagesFrozen             int                 `json:"images_frozen"`
	AllFunctionsFlowLowered  int                 `json:"all_functions_flow_lowered"`
	PreflightAdmitted        int                 `json:"preflight_admitted"`
	Failures                 map[string][]string `json:"failures"`
	Functions                int                 `json:"functions"`
	FlowFunctions            int                 `json:"flow_functions"`
	PreflightFunctions       int                 `json:"preflight_functions"`
}

type gates struct {
	SevenDomainsMapped              bool `json:"seven_domains_mapped"`
	NoConversionAdapter             bool `json:"no_conversion_adapter"`
	NoProductionSemanticImport      bool `json:"no_production_semanticruntime_import"`
	NoProductionGoBindingImport     bool `json:"no_production_gobinding_import"`
	CompleteSourceFixtureInventory  bool `json:"complete_source_fixture_inventory"`
	RepresentativeImagesFrozen      bool `json:"representative_images_frozen"`
	RepresentativeImagesExecutable  bool `json:"representative_images_executable"`
	ProductionSelectionChange       bool `json:"production_selection_change"`
	MixedLegacySemanticRootsAllowed bool `json:"mixed_legacy_semantic_roots_allowed"`
}

type fixtureManifest struct {
	Entry  string            `json:"entry"`
	Setup  []string          `json:"setup"`
	Env    map[string]string `json:"env"`
	Expect struct {
		TypecheckDiagnostics []string `json:"typecheckDiagnostics"`
	} `json:"expect"`
}

var representativeFixtures = []string{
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

var ownerTypes = map[string]bool{
	"Interpreter": true, "evalState": true, "blockFrame": true,
	"placeholderFrame": true, "runtimeCallFrame": true,
	"asyncContextPayload": true, "awaitContinuation": true,
}

func main() {
	projectRoot := flag.String("project-root", ".", "Able repository root")
	stdlibRoot := flag.String("stdlib-root", "", "canonical able-stdlib source root")
	outPath := flag.String("out", "", "report output path")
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
	generated, err := buildReport(root, *stdlibRoot)
	if err != nil {
		fatalf("%v", err)
	}
	if *check {
		current, err := os.ReadFile(*outPath)
		if err != nil {
			fatalf("read %s: %v", *outPath, err)
		}
		if !bytes.Equal(current, generated) {
			fatalf("%s is stale; regenerate the M5P report", *outPath)
		}
		return
	}
	if err := os.WriteFile(*outPath, generated, 0o644); err != nil {
		fatalf("write %s: %v", *outPath, err)
	}
}

func buildReport(root, stdlibRoot string) ([]byte, error) {
	source, owners, err := censusSource(filepath.Join(root, "v12", "interpreters", "go", "pkg", "interpreter"))
	if err != nil {
		return nil, err
	}
	fixtures, manifests, err := censusFixtures(filepath.Join(root, "v12", "fixtures", "exec"))
	if err != nil {
		return nil, err
	}
	admission := censusAdmission(root, stdlibRoot, manifests)
	routes := ownershipRoutes()
	result := report{
		Kind:          "able-semanticruntime-m5p-treewalker-migration-feasibility",
		SchemaVersion: 1,
		Source:        source,
		Owners:        owners,
		Routes:        routes,
		Fixtures:      fixtures,
		Admission:     admission,
		Exclusions: []string{
			"production tree-walker import of semanticruntime",
			"runtime.Value or gobinding conversion veneer",
			"mixed legacy and semantic identity roots",
			"production engine-selection change",
			"named-container or non-primitive nominal rule",
			"compiler change", "stdlib change", "WASM",
		},
	}
	result.Gates = gates{
		SevenDomainsMapped:              len(routes) == 7 && everyRouteComplete(routes),
		NoConversionAdapter:             everyRouteAdapterFree(routes),
		NoProductionSemanticImport:      len(source.SemanticRuntimeImports) == 0,
		NoProductionGoBindingImport:     len(source.GoBindingImports) == 0,
		CompleteSourceFixtureInventory:  fixtures.Total > 0 && fixtures.Total == fixtures.SourceBacked,
		RepresentativeImagesFrozen:      admission.ImagesFrozen == admission.Attempted,
		RepresentativeImagesExecutable:  admission.PreflightAdmitted == admission.Attempted,
		ProductionSelectionChange:       false,
		MixedLegacySemanticRootsAllowed: false,
	}
	if result.Gates.SevenDomainsMapped &&
		result.Gates.NoConversionAdapter &&
		result.Gates.NoProductionSemanticImport &&
		result.Gates.NoProductionGoBindingImport &&
		result.Gates.CompleteSourceFixtureInventory &&
		result.Gates.RepresentativeImagesFrozen &&
		result.Gates.RepresentativeImagesExecutable {
		result.Decision = "authorize-live-m5-treewalker-single-owner-migration"
		result.RequiredNextLane = "M5R-live-treewalker-single-owner-migration"
	} else {
		result.Decision = "defer-live-m5-close-general-program-image-coverage-first"
		result.RequiredNextLane = "M5I-general-program-image-execution-coverage"
	}
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

func censusSource(root string) (sourceCensus, []owner, error) {
	result := sourceCensus{
		Definition: "non-test Go files in pkg/interpreter whose basename does not contain bytecode",
	}
	hash := sha256.New()
	owners := make(map[string][]string)
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") ||
			strings.HasSuffix(entry.Name(), "_test.go") ||
			strings.Contains(entry.Name(), "bytecode") {
			return nil
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		relative = filepath.ToSlash(relative)
		result.Files++
		result.Lines += bytes.Count(content, []byte{'\n'})
		fmt.Fprintf(hash, "%s\n%x\n", relative, sha256.Sum256(content))
		countReference(&result.RuntimeValueFiles, &result.RuntimeValueReferences, content, "runtime.Value")
		environmentRefs := bytes.Count(content, []byte("runtime.Environment"))
		if environmentRefs > 0 {
			result.EnvironmentFiles++
			result.EnvironmentReferences += environmentRefs
		}
		astRefs := bytes.Count(content, []byte("*ast."))
		if astRefs > 0 {
			result.ASTIdentityFiles++
			result.ASTIdentityReferences += astRefs
		}
		if bytes.Contains(content, []byte(`"able/interpreter-go/internal/semanticruntime"`)) {
			result.SemanticRuntimeImports = append(result.SemanticRuntimeImports, relative)
		}
		if bytes.Contains(content, []byte(`"able/interpreter-go/internal/semanticabi/gobinding"`)) {
			result.GoBindingImports = append(result.GoBindingImports, relative)
		}
		if err := collectOwnerFields(path, content, owners); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return sourceCensus{}, nil, err
	}
	result.SourceSHA256 = hex.EncodeToString(hash.Sum(nil))
	sort.Strings(result.SemanticRuntimeImports)
	sort.Strings(result.GoBindingImports)
	names := make([]string, 0, len(owners))
	for name := range owners {
		names = append(names, name)
	}
	sort.Strings(names)
	ordered := make([]owner, 0, len(names))
	for _, name := range names {
		sort.Strings(owners[name])
		ordered = append(ordered, owner{Type: name, Fields: owners[name]})
	}
	return result, ordered, nil
}

func countReference(files, references *int, content []byte, needle string) {
	count := bytes.Count(content, []byte(needle))
	if count > 0 {
		*files++
		*references += count
	}
}

func collectOwnerFields(path string, content []byte, owners map[string][]string) error {
	parsed, err := parser.ParseFile(token.NewFileSet(), path, content, 0)
	if err != nil {
		return err
	}
	for _, declaration := range parsed.Decls {
		general, ok := declaration.(*ast.GenDecl)
		if !ok || general.Tok != token.TYPE {
			continue
		}
		for _, item := range general.Specs {
			spec, ok := item.(*ast.TypeSpec)
			if !ok || !ownerTypes[spec.Name.Name] {
				continue
			}
			structure, ok := spec.Type.(*ast.StructType)
			if !ok {
				continue
			}
			for _, field := range structure.Fields.List {
				var rendered bytes.Buffer
				if err := format.Node(&rendered, token.NewFileSet(), field.Type); err != nil {
					return err
				}
				names := make([]string, 0, len(field.Names))
				for _, name := range field.Names {
					names = append(names, name.Name)
				}
				if len(names) == 0 {
					names = []string{"<embedded>"}
				}
				fieldType := rendered.String()
				if !ownershipBearing(fieldType) || allBytecodeNames(names) {
					continue
				}
				value := strings.Join(names, ",") + ": " + fieldType
				owners[spec.Name.Name] = appendUnique(owners[spec.Name.Name], value)
			}
		}
	}
	return nil
}

func ownershipBearing(fieldType string) bool {
	for _, marker := range []string{
		"runtime.Value", "runtime.Environment", "ast.", "evalState",
		"blockFrame", "runtimeCallFrame", "await", "Future", "generator",
		"Environment",
	} {
		if strings.Contains(fieldType, marker) {
			return true
		}
	}
	return false
}

func allBytecodeNames(names []string) bool {
	for _, name := range names {
		if !strings.Contains(strings.ToLower(name), "bytecode") {
			return false
		}
	}
	return len(names) > 0
}

func appendUnique(values []string, value string) []string {
	for _, current := range values {
		if current == value {
			return values
		}
	}
	return append(values, value)
}

func censusFixtures(root string) (fixtureCensus, map[string]fixtureManifest, error) {
	result := fixtureCensus{}
	manifests := make(map[string]fixtureManifest)
	var files []string
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		if entry.Name() == "manifest.json" || strings.HasSuffix(entry.Name(), ".able") {
			files = append(files, path)
		}
		if entry.Name() != "manifest.json" {
			return nil
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var manifest fixtureManifest
		if err := json.Unmarshal(content, &manifest); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		name, err := filepath.Rel(root, filepath.Dir(path))
		if err != nil {
			return err
		}
		name = filepath.ToSlash(name)
		manifests[name] = manifest
		result.Total++
		if len(manifest.Expect.TypecheckDiagnostics) > 0 {
			result.TypecheckDiagnostic++
		} else {
			result.Executable++
		}
		if len(manifest.Setup) > 0 {
			result.Setup++
		}
		if len(manifest.Env) > 0 {
			result.EnvironmentOverride++
		}
		entryName := manifest.Entry
		if entryName == "" {
			entryName = "main.able"
		}
		if info, err := os.Stat(filepath.Join(filepath.Dir(path), entryName)); err == nil && !info.IsDir() {
			result.SourceBacked++
		}
		return nil
	})
	if err != nil {
		return fixtureCensus{}, nil, err
	}
	sort.Strings(files)
	hash := sha256.New()
	for _, path := range files {
		content, err := os.ReadFile(path)
		if err != nil {
			return fixtureCensus{}, nil, err
		}
		relative, _ := filepath.Rel(root, path)
		fmt.Fprintf(hash, "%s\n%x\n", filepath.ToSlash(relative), sha256.Sum256(content))
	}
	result.CorpusSHA256 = hex.EncodeToString(hash.Sum(nil))
	return result, manifests, nil
}

func censusAdmission(root, stdlibRoot string, manifests map[string]fixtureManifest) admissionCensus {
	result := admissionCensus{
		Names:    append([]string(nil), representativeFixtures...),
		Failures: make(map[string][]string),
	}
	fixtureRoot := filepath.Join(root, "v12", "fixtures", "exec")
	for index, name := range representativeFixtures {
		result.Attempted++
		manifest, ok := manifests[name]
		if !ok {
			recordFailure(&result, "inventory", name, fmt.Errorf("fixture is absent"))
			continue
		}
		entry := manifest.Entry
		if entry == "" {
			entry = "main.able"
		}
		fixtureDir := filepath.Join(fixtureRoot, filepath.FromSlash(name))
		searchPaths := []driver.SearchPath{
			{Path: fixtureRoot, Kind: driver.RootUser, StdlibSource: driver.StdlibSourceWorkspace},
			{Path: filepath.Join(root, "v12", "kernel", "src"), Kind: driver.RootStdlib, StdlibSource: driver.StdlibSourceWorkspace},
			{Path: stdlibRoot, Kind: driver.RootStdlib, StdlibSource: driver.StdlibSourceWorkspace},
		}
		for _, value := range manifest.Env {
			for _, candidate := range filepath.SplitList(value) {
				if !filepath.IsAbs(candidate) {
					candidate = filepath.Join(fixtureDir, filepath.FromSlash(candidate))
				}
				searchPaths = append(searchPaths, driver.SearchPath{
					Path: candidate, Kind: driver.RootUser,
					StdlibSource: driver.StdlibSourceWorkspace,
				})
			}
		}
		loader, err := driver.NewLoader(searchPaths)
		if err != nil {
			recordFailure(&result, "loader", name, err)
			continue
		}
		loaded, err := loader.Load(filepath.Join(fixtureDir, entry))
		loader.Close()
		if err != nil {
			recordFailure(&result, "load", name, err)
			continue
		}
		result.Loaded++
		checked, err := programlower.CheckProgram(loaded)
		if err != nil {
			recordFailure(&result, "typecheck", name, err)
			continue
		}
		if len(checked.Result().Diagnostics) > 0 {
			recordFailure(
				&result, "diagnostics", name,
				fmt.Errorf("%d diagnostic(s)", len(checked.Result().Diagnostics)),
			)
			continue
		}
		result.TypecheckedWithoutErrors++
		image, coverage, err := checked.Lower(
			root, uint64(5_000+index),
			programlower.Options{HostFunctions: map[string]string{"able.math.hypot": "f64"}},
		)
		if err != nil {
			recordFailure(&result, "freeze", name, err)
			continue
		}
		result.ImagesFrozen++
		result.Functions += coverage.Functions
		result.FlowFunctions += coverage.FlowFunctions
		result.PreflightFunctions += coverage.PreflightFunctions
		if coverage.PreflightFunctions == 0 && coverage.PreflightInitializers == 0 {
			result.AllFunctionsFlowLowered++
		}
		supported := representativeFeatureSupport()
		if err := semanticabi.PreflightProgram(image, supported); err != nil {
			recordFailure(&result, "preflight", name, err)
			continue
		}
		result.PreflightAdmitted++
	}
	if len(result.Failures) == 0 {
		result.Failures = nil
	}
	return result
}

func representativeFeatureSupport() []semanticabi.ProgramFeatureSupport {
	result := []semanticabi.ProgramFeatureSupport{
		{Kind: semanticabi.ProgramFeatureHostEffect, Name: "able.host.print"},
		{Kind: semanticabi.ProgramFeatureHostEffect, Name: "able.math.hypot"},
	}
	for _, name := range []string{
		"able.host.future.spawn",
		"able.host.future.await",
		"able.host.future.yield",
		"able.host.future.cancelled",
		"able.host.future.flush",
		"able.host.future.pending_tasks",
		"able.host.future.cancel",
		"able.host.future.value",
		"able.host.future.status",
		"able.host.channel.new",
		"able.host.channel.send",
		"able.host.channel.try_send",
		"able.host.channel.receive",
		"able.host.channel.try_receive",
		"able.host.channel.close",
		"able.host.channel.is_closed",
		"able.host.mutex.new",
		"able.host.mutex.lock",
		"able.host.mutex.unlock",
	} {
		result = append(result, semanticabi.ProgramFeatureSupport{
			Kind: semanticabi.ProgramFeatureConcurrency,
			Name: name,
		})
	}
	return result
}

func recordFailure(result *admissionCensus, stage, name string, err error) {
	result.Failures[stage] = append(
		result.Failures[stage],
		fmt.Sprintf("%s: %v", name, err),
	)
}

func ownershipRoutes() []route {
	return []route{
		{Domain: "values_identity", LegacyOwners: []string{"runtime.Value", "runtime identity pointers"}, SemanticOwner: "Cell/ObjectID in Instance.Heap", ImageIdentity: "semantic kind tags and type IDs", RootCategory: "enumerated by containing owner", ModelComplete: true},
		{Domain: "collections", LegacyOwners: []string{"ArrayValue", "HashMapValue", "IteratorValue"}, SemanticOwner: "shared heap collection/storage layouts", ImageIdentity: "semantic layout and type IDs", RootCategory: "enumerated by containing owner", ModelComplete: true},
		{Domain: "environments_closures", LegacyOwners: []string{"runtime.Environment", "FunctionValue.Env"}, SemanticOwner: "Environment/BindingCell layouts and function IDs", ImageIdentity: "ProgramFunction ID", RootCategory: "globals, frames, continuations", ModelComplete: true},
		{Domain: "definitions_types", LegacyOwners: []string{"definition runtime values", "AST definition pointers"}, SemanticOwner: "frozen ProgramImage tables", ImageIdentity: "ProgramDefinition and type IDs", RootCategory: "none; immutable image", ModelComplete: true},
		{Domain: "frames_control", LegacyOwners: []string{"evalState", "blockFrame", "runtimeCallFrame", "signals"}, SemanticOwner: "Cell locals plus image-ID continuation records", ImageIdentity: "function/source/control IDs", RootCategory: "frames and continuations", ModelComplete: true},
		{Domain: "errors_cleanup", LegacyOwners: []string{"raise/return/break signals", "ensure/rescue state"}, SemanticOwner: "Error/ErrorContext layouts plus unwind continuation cells", ImageIdentity: "source and handler IDs", RootCategory: "continuations", ModelComplete: true},
		{Domain: "host_roots_effects", LegacyOwners: []string{"Future/Channel/Mutex handles", "extern callbacks"}, SemanticOwner: "capability IDs, generation-checked host IDs, structured effects", ImageIdentity: "ProgramCapability ID", RootCategory: "host-retained and continuations", ModelComplete: true},
	}
}

func everyRouteComplete(routes []route) bool {
	for _, current := range routes {
		if !current.ModelComplete || current.SemanticOwner == "" ||
			current.ImageIdentity == "" || current.RootCategory == "" {
			return false
		}
	}
	return true
}

func everyRouteAdapterFree(routes []route) bool {
	for _, current := range routes {
		if current.AdapterAllowed {
			return false
		}
	}
	return true
}

func fatalf(format string, arguments ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", arguments...)
	os.Exit(1)
}
