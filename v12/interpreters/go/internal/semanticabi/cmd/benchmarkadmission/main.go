package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticabi/programlower"
	"able/interpreter-go/internal/semanticruntime"
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
)

type scorecard struct {
	Rows []scorecardRow `json:"rows"`
}

type scorecardRow struct {
	Benchmark  string `json:"benchmark"`
	Mode       string `json:"mode"`
	AbleSource struct {
		Path string `json:"path"`
	} `json:"able_source"`
	BenchmarkContract struct {
		ProgramArgs []string `json:"program_args"`
	} `json:"benchmark_contract"`
}

type report struct {
	Kind               string            `json:"kind"`
	SchemaVersion      int               `json:"schema_version"`
	Decision           string            `json:"decision"`
	RequiredNextLane   string            `json:"required_next_lane"`
	Applications       []application     `json:"applications"`
	ArchitectureOwners []ownerProjection `json:"architecture_owners"`
	Summary            summary           `json:"summary"`
}

type application struct {
	Name                       string     `json:"name"`
	Source                     string     `json:"source"`
	ProgramArgs                []string   `json:"program_args,omitempty"`
	FlowFunctions              int        `json:"flow_functions"`
	PreflightFunctions         int        `json:"preflight_functions"`
	IteratorCallables          int        `json:"iterator_callables"`
	ReachableIteratorCallables int        `json:"reachable_iterator_callables"`
	SourceIteratorLiterals     int        `json:"source_iterator_literals"`
	ClosureIteratorLiterals    int        `json:"closure_iterator_literals"`
	BaselinePreflightAdmitted  bool       `json:"baseline_preflight_admitted"`
	BaselinePreflightError     string     `json:"baseline_preflight_error,omitempty"`
	PreflightAdmitted          bool       `json:"preflight_admitted"`
	PreflightError             string     `json:"preflight_error,omitempty"`
	BaselineExecutorAdmitted   bool       `json:"baseline_executor_admitted"`
	BaselineExecutorError      string     `json:"baseline_executor_error,omitempty"`
	ExecutorAdmitted           bool       `json:"executor_admitted"`
	ExecutorError              string     `json:"executor_error,omitempty"`
	BaselineSelectionAdmitted  bool       `json:"baseline_selection_admitted"`
	SelectionAdmitted          bool       `json:"selection_admitted"`
	Boundaries                 []boundary `json:"boundaries,omitempty"`
	AuditError                 string     `json:"audit_error,omitempty"`
}

type summary struct {
	CurrentExternalApplications               int `json:"current_external_applications"`
	ApplicationsWithSourceIteratorLiterals    int `json:"applications_with_source_iterator_literals"`
	SuccessfulImageAudits                     int `json:"successful_image_audits"`
	ApplicationsWithIteratorRecords           int `json:"applications_with_iterator_records"`
	AlreadyAdmittedWithOnlyUnreachableRecords int `json:"already_admitted_with_only_unreachable_records"`
	BlockedWithOnlyUnreachableRecords         int `json:"blocked_with_only_unreachable_records"`
	BlockedWithReachableRecords               int `json:"blocked_with_reachable_records"`
	IteratorNewlyAdmittedApplications         int `json:"iterator_newly_admitted_applications"`
	ApplicationsWithAuditErrors               int `json:"applications_with_audit_errors"`
	BaselinePreflightAdmittedApplications     int `json:"baseline_preflight_admitted_applications"`
	CurrentPreflightAdmittedApplications      int `json:"current_preflight_admitted_applications"`
	NewlyReconciledCurrentApplications        int `json:"newly_reconciled_current_applications"`
	CurrentPreflightBlockedApplications       int `json:"current_preflight_blocked_applications"`
	BaselineExecutorAdmittedApplications      int `json:"baseline_executor_admitted_applications"`
	CurrentExecutorAdmittedApplications       int `json:"current_executor_admitted_applications"`
	BaselineSelectionAdmittedApplications     int `json:"baseline_selection_admitted_applications"`
	CurrentSelectionAdmittedApplications      int `json:"current_selection_admitted_applications"`
	NewlyReconciledSelectionApplications      int `json:"newly_reconciled_selection_applications"`
	CurrentSelectionBlockedApplications       int `json:"current_selection_blocked_applications"`
}

type boundary struct {
	Kind           string `json:"kind"`
	Name           string `json:"name"`
	Owner          string `json:"owner"`
	Occurrences    int    `json:"occurrences"`
	BlocksBaseline bool   `json:"blocks_baseline"`
	BlocksCurrent  bool   `json:"blocks_current"`
}

type ownerProjection struct {
	Owner                string   `json:"owner"`
	Retained             bool     `json:"retained"`
	GeneralRuleCandidate bool     `json:"general_rule_candidate"`
	BlockingApplications []string `json:"blocking_applications,omitempty"`
	ProjectedAdmissions  []string `json:"projected_admissions,omitempty"`
	QualifiesBroadGate   bool     `json:"qualifies_broad_gate"`
}

func main() {
	projectRoot := flag.String("project-root", ".", "Able repository root")
	stdlibRoot := flag.String("stdlib-root", "", "canonical able-stdlib source root")
	scorecardPath := flag.String("scorecard", "", "current external scorecard")
	outPath := flag.String("out", "", "report output path")
	check := flag.Bool("check", false, "fail if the report is stale")
	flag.Parse()
	if *outPath == "" {
		fatalf("-out is required")
	}
	root, err := filepath.Abs(*projectRoot)
	if err != nil {
		fatalf("resolve project root: %v", err)
	}
	if *stdlibRoot == "" {
		*stdlibRoot = filepath.Join(root, "..", "able-stdlib", "src")
	}
	if *scorecardPath == "" {
		*scorecardPath = filepath.Join(root, "v12", "docs", "perf-baselines", "external-scoreboard-current.json")
	}
	generated, err := buildReport(root, *stdlibRoot, *scorecardPath)
	if err != nil {
		fatalf("%v", err)
	}
	if *check {
		current, err := os.ReadFile(*outPath)
		if err != nil {
			fatalf("read %s: %v", *outPath, err)
		}
		if !bytes.Equal(current, generated) {
			fatalf("%s is stale", *outPath)
		}
		return
	}
	if err := os.WriteFile(*outPath, generated, 0o644); err != nil {
		fatalf("write %s: %v", *outPath, err)
	}
}

func buildReport(root, stdlibRoot, scorecardPath string) ([]byte, error) {
	cases, err := loadCases(scorecardPath)
	if err != nil {
		return nil, err
	}
	result := report{
		Kind:          "able-semanticruntime-current-benchmark-admission",
		SchemaVersion: 2,
		Applications:  make([]application, 0, len(cases)),
	}
	for index, current := range cases {
		entry := auditApplication(root, stdlibRoot, current, uint64(8_000+index))
		result.Applications = append(result.Applications, entry)
		runtime.GC()
	}
	result.Summary.CurrentExternalApplications = len(result.Applications)
	for _, entry := range result.Applications {
		if entry.SourceIteratorLiterals > 0 {
			result.Summary.ApplicationsWithSourceIteratorLiterals++
		}
		if entry.AuditError != "" {
			result.Summary.ApplicationsWithAuditErrors++
		} else {
			result.Summary.SuccessfulImageAudits++
		}
		if entry.BaselinePreflightAdmitted {
			result.Summary.BaselinePreflightAdmittedApplications++
		}
		if entry.PreflightAdmitted {
			result.Summary.CurrentPreflightAdmittedApplications++
			if !entry.BaselinePreflightAdmitted {
				result.Summary.NewlyReconciledCurrentApplications++
			}
		} else if entry.AuditError == "" {
			result.Summary.CurrentPreflightBlockedApplications++
		}
		if entry.BaselineExecutorAdmitted {
			result.Summary.BaselineExecutorAdmittedApplications++
		}
		if entry.ExecutorAdmitted {
			result.Summary.CurrentExecutorAdmittedApplications++
		}
		if entry.BaselineSelectionAdmitted {
			result.Summary.BaselineSelectionAdmittedApplications++
		}
		if entry.SelectionAdmitted {
			result.Summary.CurrentSelectionAdmittedApplications++
			if !entry.BaselineSelectionAdmitted {
				result.Summary.NewlyReconciledSelectionApplications++
			}
		} else if entry.AuditError == "" {
			result.Summary.CurrentSelectionBlockedApplications++
		}
		if entry.IteratorCallables == 0 {
			continue
		}
		result.Summary.ApplicationsWithIteratorRecords++
		switch {
		case entry.ReachableIteratorCallables == 0 && entry.PreflightAdmitted:
			result.Summary.AlreadyAdmittedWithOnlyUnreachableRecords++
		case entry.ReachableIteratorCallables > 0 && entry.PreflightAdmitted:
			result.Summary.IteratorNewlyAdmittedApplications++
		case entry.ReachableIteratorCallables == 0:
			result.Summary.BlockedWithOnlyUnreachableRecords++
		default:
			result.Summary.BlockedWithReachableRecords++
		}
	}
	result.ArchitectureOwners = architectureOwners(result.Applications)
	if result.Summary.NewlyReconciledSelectionApplications > 0 {
		result.Decision = "retained-capability-accounting-correction-requires-performance-refresh"
		result.RequiredNextLane = "semantic-bytecode-reconciled-admission-performance-refresh"
	} else if hasQualifiedCandidate(result.ArchitectureOwners) {
		result.Decision = "general-architecture-owner-qualifies-for-feasibility"
		result.RequiredNextLane = "semantic-bytecode-general-architecture-owner-feasibility"
	} else {
		result.Decision = "no-general-architecture-owner-qualifies"
		result.RequiredNextLane = "bytecode-frontier-reconciliation"
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		return nil, err
	}
	return append(encoded, '\n'), nil
}

func loadCases(path string) ([]scorecardRow, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read scorecard: %w", err)
	}
	var current scorecard
	if err := json.Unmarshal(content, &current); err != nil {
		return nil, fmt.Errorf("decode scorecard: %w", err)
	}
	bySource := make(map[string]scorecardRow)
	for _, row := range current.Rows {
		if row.Mode != "bytecode" || row.AbleSource.Path == "" {
			continue
		}
		bySource[row.AbleSource.Path] = row
	}
	result := make([]scorecardRow, 0, len(bySource))
	for _, row := range bySource {
		result = append(result, row)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Benchmark < result[j].Benchmark })
	return result, nil
}

func auditApplication(root, stdlibRoot string, current scorecardRow, programID uint64) application {
	entry := application{
		Name: current.Benchmark, Source: current.AbleSource.Path,
		ProgramArgs: append([]string(nil), current.BenchmarkContract.ProgramArgs...),
	}
	loader, err := driver.NewLoader([]driver.SearchPath{
		{Path: filepath.Join(root, "v12", "kernel", "src"), Kind: driver.RootStdlib, StdlibSource: driver.StdlibSourceWorkspace},
		{Path: stdlibRoot, Kind: driver.RootStdlib, StdlibSource: driver.StdlibSourceWorkspace},
	})
	if err != nil {
		entry.AuditError = err.Error()
		return entry
	}
	loaded, loadErr := loader.Load(filepath.Join(root, filepath.FromSlash(current.AbleSource.Path)))
	loader.Close()
	if loadErr != nil {
		entry.AuditError = fmt.Sprintf("load: %v", loadErr)
		return entry
	}
	entry.SourceIteratorLiterals = countIteratorLiterals(loaded.Entry)
	for _, module := range loaded.Modules {
		entry.ClosureIteratorLiterals += countIteratorLiterals(module)
	}
	checked, err := programlower.CheckProgram(loaded)
	if err != nil {
		entry.AuditError = fmt.Sprintf("check: %v", err)
		return entry
	}
	if diagnostics := checked.Result().Diagnostics; len(diagnostics) != 0 {
		messages := make([]string, 0, len(diagnostics))
		for _, diagnostic := range diagnostics {
			messages = append(messages, diagnostic.Diagnostic.Message)
		}
		sort.Strings(messages)
		entry.AuditError = "check: " + strings.Join(messages, " | ")
		return entry
	}
	program, coverage, err := checked.Lower(root, programID, programlower.Options{
		HostFunctions: map[string]string{"able.math.hypot": "f64"},
	})
	if err != nil {
		entry.AuditError = fmt.Sprintf("lower: %v", err)
		return entry
	}
	entry.FlowFunctions = coverage.FlowFunctions
	entry.PreflightFunctions = coverage.PreflightFunctions
	for index, function := range program.Functions {
		if len(function.Code) == 0 {
			continue
		}
		image, err := semanticabi.Decode(function.Code)
		if err != nil {
			entry.AuditError = fmt.Sprintf("decode function %d: %v", index, err)
			return entry
		}
		for _, callable := range image.Callables {
			if callable.Flags&semanticabi.CallableFlagGenerator == 0 {
				continue
			}
			entry.IteratorCallables++
			if function.Flags&semanticabi.ProgramFunctionReachable != 0 {
				entry.ReachableIteratorCallables++
			}
		}
	}
	baselineErr := semanticabi.PreflightProgram(program, baselineSemanticFeatureSupport())
	entry.BaselinePreflightAdmitted = baselineErr == nil
	if baselineErr != nil {
		entry.BaselinePreflightError = baselineErr.Error()
	} else if executorErr := executorAdmission(program, baselineSemanticFeatureSupport()); executorErr != nil {
		entry.BaselineExecutorError = executorErr.Error()
	} else {
		entry.BaselineExecutorAdmitted = true
	}
	preflightErr := semanticabi.PreflightProgram(program, currentSemanticFeatureSupport())
	entry.PreflightAdmitted = preflightErr == nil
	if preflightErr != nil {
		entry.PreflightError = preflightErr.Error()
	} else if executorErr := executorAdmission(program, currentSemanticFeatureSupport()); executorErr != nil {
		entry.ExecutorError = executorErr.Error()
	} else {
		entry.ExecutorAdmitted = true
	}
	entry.BaselineSelectionAdmitted = entry.BaselineExecutorAdmitted && len(entry.ProgramArgs) == 0
	entry.SelectionAdmitted = entry.ExecutorAdmitted
	entry.Boundaries = collectBoundaries(
		program, entry.ProgramArgs, entry.BaselineExecutorError, entry.ExecutorError,
		baselineSemanticFeatureSupport(), currentSemanticFeatureSupport(),
	)
	return entry
}

func executorAdmission(
	program *semanticabi.ProgramImage,
	supported []semanticabi.ProgramFeatureSupport,
) error {
	instance, err := semanticruntime.NewInstanceForProgram(program, supported)
	if err != nil {
		return err
	}
	executor, err := semanticruntime.NewExecutor(instance, semanticruntime.HostServices{})
	if err != nil {
		return err
	}
	return executor.Close()
}

func currentSemanticFeatureSupport() []semanticabi.ProgramFeatureSupport {
	return semanticruntime.FeatureSupport()
}

func baselineSemanticFeatureSupport() []semanticabi.ProgramFeatureSupport {
	return []semanticabi.ProgramFeatureSupport{
		{Kind: semanticabi.ProgramFeatureHostEffect, Name: "able.host.print"},
		{Kind: semanticabi.ProgramFeatureHostEffect, Name: "able.math.hypot"},
	}
}

func countIteratorLiterals(module *driver.Module) int {
	if module == nil || module.AST == nil {
		return 0
	}
	count := 0
	ast.Walk(module.AST, func(node ast.Node) bool {
		if _, ok := node.(*ast.IteratorLiteral); ok {
			count++
		}
		return true
	})
	return count
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
