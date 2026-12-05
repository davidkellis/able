package semanticabi

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

func TestPatternTablesRoundTripDeterministically(t *testing.T) {
	patterns := []PatternRecord{
		{
			Kind: PatternArray, Type: 0, Constant: NoIndex,
			Binding: NoIndex, Child: NoIndex, EdgeCount: 1,
			RestBinding: 1, Flags: PatternFlagHasRest,
		},
		{
			Kind: PatternBinding, Type: NoIndex, Constant: NoIndex,
			Binding: 0, Child: NoIndex, RestBinding: NoIndex,
		},
	}
	edges := []PatternEdge{{
		Kind: PatternSelectorArrayElement, Pattern: 1,
		Binding: NoIndex, Type: NoIndex,
	}}
	bindings := []PatternBindingRecord{{Name: 1}, {Name: 2}}
	clauses := []MatchClauseRecord{{
		Pattern: 0, BindingCount: 2, GuardBlock: NoIndex,
		BodyBlock: 1, NextBlock: 2,
	}}
	sites := []MatchSiteRecord{{
		ClauseCount: 1, AssignmentTargetCount: 2,
		Flags: MatchSiteFlagAssignment,
	}}
	targets := []PatternAssignmentTargetRecord{
		{
			Binding: 0, Register: 3, Type: 0, Capture: NoIndex,
			Flags: PatternAssignmentTargetNewBinding,
		},
		{
			Binding: 1, Register: 4, Type: 0, Capture: NoIndex,
			Flags: PatternAssignmentTargetNewBinding,
		},
	}
	first := encodePatterns(patterns, edges, bindings, clauses, sites, targets)
	second := encodePatterns(patterns, edges, bindings, clauses, sites, targets)
	if !bytes.Equal(first, second) {
		t.Fatal("repeated pattern encodes differ")
	}
	gotPatterns, gotEdges, gotBindings, gotClauses, gotSites, gotTargets, err :=
		decodePatterns(first)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(gotPatterns, patterns) ||
		!reflect.DeepEqual(gotEdges, edges) ||
		!reflect.DeepEqual(gotBindings, bindings) ||
		!reflect.DeepEqual(gotClauses, clauses) ||
		!reflect.DeepEqual(gotSites, sites) ||
		!reflect.DeepEqual(gotTargets, targets) {
		t.Fatal("pattern tables changed across binary round trip")
	}
}

func TestPatternValidatorRejectsCyclesBeforeWalkingClauses(t *testing.T) {
	image := testImage()
	image.Patterns = []PatternRecord{{
		Kind: PatternTyped, Type: 0, Constant: NoIndex,
		Binding: NoIndex, Child: 0, RestBinding: NoIndex,
	}}
	err := Validate(image)
	if err == nil || !strings.Contains(err.Error(), "participates in a cycle") {
		t.Fatalf("cycle validation error = %v", err)
	}
}
