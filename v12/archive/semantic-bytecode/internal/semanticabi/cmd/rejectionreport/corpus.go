package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	goruntime "runtime"
	"sort"
	"strconv"
	"strings"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticabi/programlower"
)

const corpusBatchSize = 16

type corpusReport struct {
	Kind           string               `json:"kind"`
	SchemaVersion  int                  `json:"schema_version"`
	Decision       string               `json:"decision"`
	Corpus         corpusSummary        `json:"corpus"`
	Programs       []corpusProgram      `json:"programs"`
	Failures       []corpusFailure      `json:"failures,omitempty"`
	FailureRanking []corpusFailureOwner `json:"admission_failure_ranking,omitempty"`
	Rejections     []corpusRejection    `json:"function_rejections"`
	Features       []corpusFeature      `json:"unresolved_call_features"`
	OwnerRanking   []corpusOwner        `json:"reachable_owner_ranking"`
	Candidate      *corpusOwner         `json:"qualified_candidate,omitempty"`
	Gates          corpusGates          `json:"gates"`
	Exclusions     []string             `json:"exclusions"`
	NextLane       string               `json:"required_next_lane"`
}

type corpusSummary struct {
	InventoriedFixtures         int `json:"inventoried_fixtures"`
	TypecheckDiagnosticFixtures int `json:"typecheck_diagnostic_fixtures"`
	ExecutableFixtures          int `json:"source_backed_executable_fixtures"`
	AttemptedFixtures           int `json:"attempted_executable_fixtures"`
	LoadedFixtures              int `json:"loaded_fixtures"`
	TypecheckedFixtures         int `json:"typechecked_fixtures"`
	FrozenFixtures              int `json:"frozen_fixtures"`
	FlowFunctions               int `json:"flow_functions"`
	PreflightFunctions          int `json:"preflight_functions"`
	ReachableRejections         int `json:"reachable_rejections"`
	UnreachableRejections       int `json:"unreachable_rejections"`
	RequiredUnresolvedFeatures  int `json:"required_unresolved_call_features"`
	ExplicitDynamicFeatures     int `json:"explicit_dynamic_import_features"`
	UnresolvedDynamicCalls      int `json:"unresolved_dynamic_call_features"`
	EligibleUnresolvedFeatures  int `json:"eligible_unresolved_call_features"`
	BatchSize                   int `json:"batch_size"`
}

type corpusProgram struct {
	Name                  string `json:"name"`
	Family                string `json:"family"`
	Functions             int    `json:"functions"`
	FlowFunctions         int    `json:"flow_functions"`
	PreflightFunctions    int    `json:"preflight_functions"`
	ReachableRejections   int    `json:"reachable_rejections"`
	UnreachableRejections int    `json:"unreachable_rejections"`
	UnresolvedFeatures    int    `json:"required_unresolved_call_features"`
}

type corpusFailure struct {
	Program string `json:"program"`
	Family  string `json:"family"`
	Stage   string `json:"stage"`
	Owner   string `json:"general_owner"`
	Detail  string `json:"detail"`
}

type corpusFailureOwner struct {
	Owner    string   `json:"owner"`
	Programs []string `json:"programs"`
	Families []string `json:"families"`
}

type corpusRejection struct {
	Program    string `json:"program"`
	Family     string `json:"family"`
	Package    string `json:"package"`
	Function   string `json:"function"`
	SourcePath string `json:"source_path"`
	Category   string `json:"category"`
	Detail     string `json:"detail"`
	Owner      string `json:"general_owner"`
	Reachable  bool   `json:"reachable"`
	Eligible   bool   `json:"candidate_eligible"`
}

type corpusFeature struct {
	Program        string `json:"program"`
	Family         string `json:"family"`
	Name           string `json:"name"`
	Classification string `json:"classification"`
	Owner          string `json:"general_owner"`
	Eligible       bool   `json:"candidate_eligible"`
}

type corpusOwner struct {
	Owner                string   `json:"owner"`
	Programs             []string `json:"programs"`
	Families             []string `json:"families"`
	ReachableOccurrences int      `json:"reachable_occurrences"`
	Qualified            bool     `json:"qualified"`
}

type corpusGates struct {
	CompleteInventory             bool `json:"complete_executable_inventory"`
	AllExecutableFixturesClassed  bool `json:"all_executable_fixtures_classified"`
	AllExecutableFixturesFrozen   bool `json:"all_executable_fixtures_frozen"`
	ExactReasonCoverage           bool `json:"exact_reason_coverage"`
	ReachabilitySeparated         bool `json:"reachability_separated"`
	DynamicBoundarySeparated      bool `json:"dynamic_boundary_separated"`
	ThreeUnlikeProgramsShareOwner bool `json:"three_unlike_programs_share_owner"`
	ExecutionCodeRetained         bool `json:"execution_code_retained"`
	ProductionSelectionChanged    bool `json:"production_selection_changed"`
}

type ownerAccumulator struct {
	programs    map[string]bool
	families    map[string]bool
	occurrences int
}

func buildCorpusReport(root, stdlibRoot string) ([]byte, error) {
	fixtures, diagnostics, err := discoverCorpusFixtures(root)
	if err != nil {
		return nil, err
	}
	result := corpusReport{
		Kind:          "able-semanticruntime-m5rc-corpus-rejection-census",
		SchemaVersion: 1,
		Corpus: corpusSummary{
			InventoriedFixtures:         len(fixtures) + diagnostics,
			TypecheckDiagnosticFixtures: diagnostics,
			ExecutableFixtures:          len(fixtures),
			BatchSize:                   corpusBatchSize,
		},
		Exclusions: []string{
			"typecheck-diagnostic fixtures as executable candidates",
			"unreachable dependency functions as program witnesses",
			"explicit dynamic imports as static lowering candidates",
			"fewer than three distinct fixture families",
			"named-container or non-primitive nominal special cases",
			"benchmark-specific execution rules",
			"runtime selection or default-engine changes",
			"compiler, stdlib, language, dependency, or WASM changes",
		},
	}
	owners := make(map[string]*ownerAccumulator)
	failureOwners := make(map[string]*ownerAccumulator)
	for index, name := range fixtures {
		if index != 0 && index%corpusBatchSize == 0 {
			goruntime.GC()
		}
		program, coverage, loaded, loadErr := loadAndLower(
			root,
			stdlibRoot,
			name,
			uint64(6_000+index),
		)
		result.Corpus.AttemptedFixtures++
		if loadErr != nil {
			failure := classifyCorpusFailure(name, loadErr)
			result.Failures = append(result.Failures, failure)
			addCorpusOwner(
				failureOwners,
				failure.Owner,
				name,
				failure.Family,
			)
			switch failure.Stage {
			case "lower":
				result.Corpus.LoadedFixtures++
				result.Corpus.TypecheckedFixtures++
			case "check":
				result.Corpus.LoadedFixtures++
			}
			continue
		}
		result.Corpus.LoadedFixtures++
		result.Corpus.TypecheckedFixtures++
		result.Corpus.FrozenFixtures++
		result.Corpus.FlowFunctions += coverage.FlowFunctions
		result.Corpus.PreflightFunctions += coverage.PreflightFunctions
		family := fixtureFamily(name)
		reachable := reachableFunctions(program)
		current := corpusProgram{
			Name: name, Family: family,
			Functions:          coverage.Functions,
			FlowFunctions:      coverage.FlowFunctions,
			PreflightFunctions: coverage.PreflightFunctions,
		}
		for _, reason := range coverage.FlowRejections {
			key := reason.Package + "\x00" + reason.Function
			isReachable := reachable[key]
			owner := corpusGeneralOwner(reason, program)
			eligible := reason.Category != programlower.FlowRejectionDynamicBoundary
			result.Rejections = append(result.Rejections, corpusRejection{
				Program: name, Family: family,
				Package: reason.Package, Function: reason.Function,
				SourcePath: normalizedSourcePath(root, reason.SourcePath),
				Category:   reason.Category, Detail: reason.Detail,
				Owner: owner, Reachable: isReachable, Eligible: eligible,
			})
			if isReachable {
				current.ReachableRejections++
				result.Corpus.ReachableRejections++
				if eligible {
					addCorpusOwner(owners, owner, name, family)
				}
			} else {
				current.UnreachableRejections++
				result.Corpus.UnreachableRejections++
			}
		}
		features := requiredUnresolvedFeatures(name, program, loaded)
		current.UnresolvedFeatures = len(features)
		result.Corpus.RequiredUnresolvedFeatures += len(features)
		for _, feature := range features {
			result.Features = append(result.Features, corpusFeature{
				Program: name, Family: family, Name: feature.Name,
				Classification: feature.Classification,
				Owner:          feature.Owner, Eligible: feature.Eligible,
			})
			if feature.Eligible {
				result.Corpus.EligibleUnresolvedFeatures++
				addCorpusOwner(owners, feature.Owner, name, family)
			} else if feature.Classification == "explicit-dynamic-import" {
				result.Corpus.ExplicitDynamicFeatures++
			} else {
				result.Corpus.UnresolvedDynamicCalls++
			}
		}
		result.Programs = append(result.Programs, current)
	}
	sortCorpusReport(&result)
	result.FailureRanking = rankCorpusFailures(failureOwners)
	result.OwnerRanking = rankCorpusOwners(owners)
	for index := range result.OwnerRanking {
		if result.OwnerRanking[index].Qualified {
			candidate := result.OwnerRanking[index]
			result.Candidate = &candidate
			break
		}
	}
	result.Gates = corpusGates{
		CompleteInventory: result.Corpus.InventoriedFixtures ==
			result.Corpus.ExecutableFixtures+
				result.Corpus.TypecheckDiagnosticFixtures,
		AllExecutableFixturesClassed: result.Corpus.FrozenFixtures+len(result.Failures) ==
			result.Corpus.ExecutableFixtures,
		AllExecutableFixturesFrozen: len(result.Failures) == 0 &&
			result.Corpus.FrozenFixtures == result.Corpus.ExecutableFixtures,
		ExactReasonCoverage: result.Corpus.PreflightFunctions ==
			result.Corpus.ReachableRejections+result.Corpus.UnreachableRejections,
		ReachabilitySeparated: result.Corpus.ReachableRejections > 0 &&
			result.Corpus.UnreachableRejections > 0,
		DynamicBoundarySeparated:      corpusDynamicBoundarySeparated(result.Features),
		ThreeUnlikeProgramsShareOwner: result.Candidate != nil,
		ExecutionCodeRetained:         false,
		ProductionSelectionChanged:    false,
	}
	if result.Candidate != nil &&
		result.Gates.CompleteInventory &&
		result.Gates.AllExecutableFixturesClassed &&
		result.Gates.ExactReasonCoverage &&
		result.Gates.DynamicBoundarySeparated {
		result.Decision = "authorize-general-owner-feasibility-no-execution-change"
		result.NextLane = corpusNextLane(result.Candidate.Owner)
	} else {
		result.Candidate = nil
		result.Gates.ThreeUnlikeProgramsShareOwner = false
		result.Decision = "retain-corpus-evidence-no-authorized-owner"
		result.NextLane = "bytecode-frontier-architecture-reconciliation"
	}
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

func corpusNextLane(owner string) string {
	if owner == "ast-node-indexexpression" {
		return "M5CF-general-index-expression-feasibility"
	}
	if owner == "match-pattern-lowering" {
		return "M5MF-general-match-pattern-lowering-feasibility"
	}
	if owner == "interface-existential-upcast" {
		return "M5UF-general-interface-existential-upcast-feasibility"
	}
	if owner == "ast-node-iteratorliteral" {
		return "M5IF-general-iterator-literal-feasibility"
	}
	if owner == "ast-node-placeholderexpression" {
		return "M5PF-general-placeholder-expression-feasibility"
	}
	return "M5CF-general-" + owner + "-feasibility"
}

func discoverCorpusFixtures(root string) ([]string, int, error) {
	fixtureRoot := filepath.Join(root, "v12", "fixtures", "exec")
	result := make([]string, 0)
	diagnostics := 0
	err := filepath.WalkDir(fixtureRoot, func(
		path string,
		entry os.DirEntry,
		walkErr error,
	) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || entry.Name() != "manifest.json" {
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
		if len(manifest.Expect.TypecheckDiagnostics) != 0 {
			diagnostics++
			return nil
		}
		name, err := filepath.Rel(fixtureRoot, filepath.Dir(path))
		if err != nil {
			return err
		}
		entryName := manifest.Entry
		if entryName == "" {
			entryName = "main.able"
		}
		if info, err := os.Stat(filepath.Join(filepath.Dir(path), entryName)); err != nil || info.IsDir() {
			return fmt.Errorf("%s: executable entry %s is not source-backed", name, entryName)
		}
		result = append(result, filepath.ToSlash(name))
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	sort.Strings(result)
	return result, diagnostics, nil
}

func reachableFunctions(program *semanticabi.ProgramImage) map[string]bool {
	result := make(map[string]bool)
	for _, function := range program.Functions {
		if function.Flags&semanticabi.ProgramFunctionReachable == 0 {
			continue
		}
		key := program.Strings[function.Package] + "\x00" +
			program.Strings[function.QualifiedName]
		result[key] = true
	}
	return result
}

func fixtureFamily(name string) string {
	parts := strings.Split(filepath.Base(name), "_")
	numeric := make([]string, 0, 2)
	for _, part := range parts {
		if _, err := strconv.Atoi(part); err != nil {
			break
		}
		numeric = append(numeric, part)
		if len(numeric) == 2 {
			break
		}
	}
	if len(numeric) == 0 {
		return filepath.Base(name)
	}
	return strings.Join(numeric, "_")
}

func addCorpusOwner(
	owners map[string]*ownerAccumulator,
	owner, program, family string,
) {
	current := owners[owner]
	if current == nil {
		current = &ownerAccumulator{
			programs: make(map[string]bool),
			families: make(map[string]bool),
		}
		owners[owner] = current
	}
	current.programs[program] = true
	current.families[family] = true
	current.occurrences++
}

func rankCorpusOwners(owners map[string]*ownerAccumulator) []corpusOwner {
	result := make([]corpusOwner, 0, len(owners))
	for name, current := range owners {
		programs := sortedSet(current.programs)
		families := sortedSet(current.families)
		result = append(result, corpusOwner{
			Owner: name, Programs: programs, Families: families,
			ReachableOccurrences: current.occurrences,
			Qualified:            len(programs) >= 3 && len(families) >= 3,
		})
	}
	sort.Slice(result, func(left, right int) bool {
		a, b := result[left], result[right]
		if len(a.Programs) != len(b.Programs) {
			return len(a.Programs) > len(b.Programs)
		}
		if len(a.Families) != len(b.Families) {
			return len(a.Families) > len(b.Families)
		}
		if a.ReachableOccurrences != b.ReachableOccurrences {
			return a.ReachableOccurrences > b.ReachableOccurrences
		}
		return a.Owner < b.Owner
	})
	return result
}

func rankCorpusFailures(
	owners map[string]*ownerAccumulator,
) []corpusFailureOwner {
	ranked := rankCorpusOwners(owners)
	result := make([]corpusFailureOwner, 0, len(ranked))
	for _, current := range ranked {
		result = append(result, corpusFailureOwner{
			Owner: current.Owner, Programs: current.Programs,
			Families: current.Families,
		})
	}
	return result
}

func corpusGeneralOwner(
	reason programlower.FlowRejection,
	program *semanticabi.ProgramImage,
) string {
	if reason.Category != programlower.FlowRejectionIncompatibleMove {
		return generalOwner(reason)
	}
	target, source, ok := incompatibleMoveTypes(reason.Detail)
	if !ok {
		return generalOwner(reason)
	}
	switch {
	case programDefinesKind(
		program,
		target,
		semanticabi.ProgramDefinitionInterface,
	):
		return "interface-existential-upcast"
	case programDefinesKind(
		program,
		target,
		semanticabi.ProgramDefinitionUnion,
	):
		return "union-injection-assignability"
	case genericBase(target) != "" && genericBase(target) == source:
		return "generic-type-argument-normalization"
	case primitiveType(target) && primitiveType(source):
		return "primitive-contextual-move-assignability"
	default:
		return "register-move-assignability-" + slug(target+"-"+source)
	}
}

func incompatibleMoveTypes(detail string) (string, string, bool) {
	const marker = "moves incompatible register types "
	index := strings.Index(detail, marker)
	if index < 0 {
		return "", "", false
	}
	parts := strings.SplitN(detail[index+len(marker):], " <- ", 2)
	if len(parts) != 2 {
		return "", "", false
	}
	return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]), true
}

func programDefinesKind(
	program *semanticabi.ProgramImage,
	typeName string,
	kind semanticabi.ProgramDefinitionKind,
) bool {
	base := genericBase(typeName)
	if base == "" {
		base = typeName
	}
	for _, definition := range program.Definitions {
		if definition.Kind == kind &&
			program.Strings[definition.Name] == base {
			return true
		}
	}
	return false
}

func genericBase(name string) string {
	if index := strings.IndexByte(name, '<'); index > 0 {
		return name[:index]
	}
	return ""
}

func primitiveType(name string) bool {
	switch name {
	case "i8", "i16", "i32", "i64", "i128",
		"u8", "u16", "u32", "u64", "u128",
		"f32", "f64", "bool", "char", "nil", "void":
		return true
	default:
		return false
	}
}

func sortedSet(values map[string]bool) []string {
	result := make([]string, 0, len(values))
	for value := range values {
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}

func sortCorpusReport(result *corpusReport) {
	sort.Slice(result.Programs, func(left, right int) bool {
		return result.Programs[left].Name < result.Programs[right].Name
	})
	sort.Slice(result.Failures, func(left, right int) bool {
		return result.Failures[left].Program < result.Failures[right].Program
	})
	sort.Slice(result.Rejections, func(left, right int) bool {
		a, b := result.Rejections[left], result.Rejections[right]
		if a.Program != b.Program {
			return a.Program < b.Program
		}
		if a.Package != b.Package {
			return a.Package < b.Package
		}
		return a.Function < b.Function
	})
	sort.Slice(result.Features, func(left, right int) bool {
		a, b := result.Features[left], result.Features[right]
		if a.Program != b.Program {
			return a.Program < b.Program
		}
		return a.Name < b.Name
	})
}

func corpusDynamicBoundarySeparated(features []corpusFeature) bool {
	explicit := false
	for _, feature := range features {
		if feature.Classification == "explicit-dynamic-import" {
			if feature.Eligible {
				return false
			}
			explicit = true
		}
	}
	return explicit
}

func classifyCorpusFailure(program string, err error) corpusFailure {
	detail := err.Error()
	stage := "lower"
	for _, candidate := range []string{
		"manifest", "loader", "load", "check", "lower",
	} {
		if strings.Contains(detail, program+" "+candidate+":") {
			stage = candidate
			break
		}
	}
	owner := stage + "-admission"
	const duplicateMarker = "duplicate function \""
	if start := strings.Index(detail, duplicateMarker); start >= 0 {
		start += len(duplicateMarker)
		if end := strings.IndexByte(detail[start:], '"'); end >= 0 {
			owner = "duplicate-function-catalogue-" +
				slug(detail[start:start+end])
		}
	} else if stage == "check" {
		owner = "typecheck-admission-diagnostics"
	}
	return corpusFailure{
		Program: program, Family: fixtureFamily(program),
		Stage: stage, Owner: owner, Detail: detail,
	}
}
