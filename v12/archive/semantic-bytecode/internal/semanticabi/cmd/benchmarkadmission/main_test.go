package main

import (
	"reflect"
	"testing"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticruntime"
)

func TestCurrentSemanticFeatureSupportMatchesLiveSelector(t *testing.T) {
	want := semanticruntime.FeatureSupport()
	got := currentSemanticFeatureSupport()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("support = %+v, want live selector %+v", got, want)
	}
	seen := make(map[semanticabi.ProgramFeatureSupport]bool)
	for _, support := range got {
		if support.Name == "" || seen[support] {
			t.Fatalf("invalid or duplicate support: %+v", support)
		}
		seen[support] = true
	}
	if len(got) != 21 {
		t.Fatalf("support count=%d, want 21", len(got))
	}
}

func TestCollectBoundariesSeparatesRetainedAndGenuineBoundaries(t *testing.T) {
	program := &semanticabi.ProgramImage{
		Strings: []string{
			"main", "able.host.future.await", "fs_read_bytes_fast", "<dynamic-call>",
		},
		Functions: []semanticabi.ProgramFunction{{
			QualifiedName: 0,
			Flags: semanticabi.ProgramFunctionPreflightOnly |
				semanticabi.ProgramFunctionReachable,
		}},
		Features: []semanticabi.ProgramFeature{
			{Kind: semanticabi.ProgramFeatureConcurrency, Name: 1, Flags: semanticabi.ProgramFeatureRequired},
			{Kind: semanticabi.ProgramFeatureDynamic, Name: 2, Flags: semanticabi.ProgramFeatureRequired},
			{Kind: semanticabi.ProgramFeatureDynamic, Name: 3, Flags: semanticabi.ProgramFeatureRequired},
		},
	}
	got := collectBoundaries(
		program, []string{"--short"}, "", "semanticruntime: unresolved call target __able_os_args/0",
		baselineSemanticFeatureSupport(), currentSemanticFeatureSupport(),
	)
	byName := make(map[string]boundary, len(got))
	for _, current := range got {
		byName[current.Name] = current
	}
	checks := []struct {
		name           string
		owner          string
		blocksBaseline bool
		blocksCurrent  bool
	}{
		{"able.host.future.await", "retained-structured-concurrency", true, false},
		{"fs_read_bytes_fast", "structured-filesystem-effects", true, true},
		{"<dynamic-call>", "dynamic-call-dispatch", true, true},
		{"main", "residual-flow-lowering", true, true},
		{"program-arguments", "program-argument-services", true, false},
		{"semanticruntime: unresolved call target __able_os_args/0", "program-argument-services", false, true},
	}
	for _, check := range checks {
		current, ok := byName[check.name]
		if !ok {
			t.Fatalf("missing boundary %q in %+v", check.name, got)
		}
		if current.Owner != check.owner ||
			current.BlocksBaseline != check.blocksBaseline ||
			current.BlocksCurrent != check.blocksCurrent {
			t.Fatalf("boundary %q = %+v, want owner=%q baseline=%t current=%t",
				check.name, current, check.owner, check.blocksBaseline, check.blocksCurrent)
		}
	}
}

func TestArchitectureOwnersRequireOneGeneralOwner(t *testing.T) {
	filesystem := boundary{
		Kind: "dynamic-call", Name: "fs_read_bytes_fast",
		Owner: "structured-filesystem-effects", BlocksBaseline: true, BlocksCurrent: true,
	}
	dynamic := boundary{
		Kind: "dynamic-call", Name: "<dynamic-call>",
		Owner: "dynamic-call-dispatch", BlocksBaseline: true, BlocksCurrent: true,
	}
	arguments := boundary{
		Kind: "selection-boundary", Name: "program-arguments",
		Owner: "program-argument-services", BlocksBaseline: true, BlocksCurrent: true,
	}
	applications := []application{
		{Name: "retained-a", PreflightAdmitted: true, SelectionAdmitted: true},
		{Name: "retained-b", PreflightAdmitted: true, SelectionAdmitted: true},
		{Name: "retained-c", PreflightAdmitted: true, SelectionAdmitted: true},
		{Name: "fs-a", Boundaries: []boundary{filesystem}},
		{Name: "fs-b", Boundaries: []boundary{filesystem}},
		{Name: "fs-c", Boundaries: []boundary{filesystem}},
		{Name: "mixed", Boundaries: []boundary{filesystem, dynamic}},
		{Name: "args-a", Boundaries: []boundary{arguments}},
		{Name: "args-b", Boundaries: []boundary{arguments}},
		{Name: "args-c", Boundaries: []boundary{arguments}},
	}
	owners := architectureOwners(applications)
	byOwner := make(map[string]ownerProjection, len(owners))
	for _, current := range owners {
		byOwner[current.Owner] = current
	}
	retained := byOwner["retained-structured-concurrency"]
	if !retained.Retained || len(retained.ProjectedAdmissions) != 3 || !retained.QualifiesBroadGate {
		t.Fatalf("retained owner = %+v", retained)
	}
	filesystemOwner := byOwner["structured-filesystem-effects"]
	if !filesystemOwner.GeneralRuleCandidate || len(filesystemOwner.BlockingApplications) != 4 ||
		len(filesystemOwner.ProjectedAdmissions) != 3 || !filesystemOwner.QualifiesBroadGate {
		t.Fatalf("filesystem owner = %+v", filesystemOwner)
	}
	dynamicOwner := byOwner["dynamic-call-dispatch"]
	if dynamicOwner.GeneralRuleCandidate || len(dynamicOwner.ProjectedAdmissions) != 0 ||
		dynamicOwner.QualifiesBroadGate {
		t.Fatalf("dynamic owner = %+v", dynamicOwner)
	}
	argumentOwner := byOwner["program-argument-services"]
	if !argumentOwner.GeneralRuleCandidate || len(argumentOwner.ProjectedAdmissions) != 3 ||
		!argumentOwner.QualifiesBroadGate {
		t.Fatalf("program argument owner = %+v", argumentOwner)
	}
	if !hasQualifiedCandidate(owners) {
		t.Fatal("qualified filesystem owner was not selected")
	}
}

func TestExecutorBoundaryOwnersDoNotMergeUnrelatedCalls(t *testing.T) {
	cases := map[string]string{
		"semanticruntime: executor preflight: function args: unresolved call target __able_os_args/0":             "program-argument-services",
		"semanticruntime: executor preflight: function sqrt: unresolved call target __able_f64_sqrt/1":            "semantic-primitive-native-calls",
		"semanticruntime: executor preflight: function HashMap.set: unresolved call target __able_hash_map_set/3": "named-container-native-call",
		"semanticruntime: executor preflight: function decode: unresolved call target decode_bytes/1":             "semantic-static-call-resolution:decode_bytes/1",
	}
	for message, want := range cases {
		if got := executorBoundaryOwner(message); got != want {
			t.Errorf("owner(%q)=%q, want %q", message, got, want)
		}
	}
	if generalRuleCandidate("named-container-native-call") {
		t.Fatal("named-container native call must not qualify as a general candidate")
	}
}
