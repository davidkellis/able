package main

import (
	"errors"
	"testing"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticabi/programlower"
)

func TestFixtureFamilyUsesAtMostTwoLeadingNumericSegments(t *testing.T) {
	tests := map[string]string{
		"06_12_19_stdlib_concurrency_channel_mutex_queue": "06_12",
		"02_lexical_comments_identifiers":                 "02",
		"plain_fixture":                                   "plain_fixture",
	}
	for name, want := range tests {
		if got := fixtureFamily(name); got != want {
			t.Fatalf("fixtureFamily(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestCorpusGeneralOwnerUsesSemanticDefinitionKinds(t *testing.T) {
	program := &semanticabi.ProgramImage{
		Strings: []string{"", "Display"},
		Definitions: []semanticabi.ProgramDefinition{{
			Kind: semanticabi.ProgramDefinitionInterface,
			Name: 1,
		}},
	}
	reason := programlower.FlowRejection{
		Category: programlower.FlowRejectionIncompatibleMove,
		Detail:   "moves incompatible register types Display <- Thing",
	}
	if got := corpusGeneralOwner(reason, program); got != "interface-existential-upcast" {
		t.Fatalf("interface owner = %q", got)
	}

	reason.Detail = "moves incompatible register types Box<i32> <- Box"
	if got := corpusGeneralOwner(reason, program); got != "generic-type-argument-normalization" {
		t.Fatalf("generic owner = %q", got)
	}
}

func TestClassifyCorpusFailurePreservesDuplicateFunctionOwner(t *testing.T) {
	failure := classifyCorpusFailure(
		"06_01_example",
		errors.New(`06_01_example lower: duplicate function "impl:Index:Array.index"`),
	)
	if failure.Stage != "lower" {
		t.Fatalf("stage = %q", failure.Stage)
	}
	if want := "duplicate-function-catalogue-impl-index-array-index"; failure.Owner != want {
		t.Fatalf("owner = %q, want %q", failure.Owner, want)
	}
}

func TestRankCorpusOwnersRequiresThreeProgramsAndFamilies(t *testing.T) {
	owners := make(map[string]*ownerAccumulator)
	addCorpusOwner(owners, "broad", "02_one", "02")
	addCorpusOwner(owners, "broad", "04_01_two", "04_01")
	addCorpusOwner(owners, "broad", "06_01_three", "06_01")
	addCorpusOwner(owners, "one-family", "06_01_one", "06_01")
	addCorpusOwner(owners, "one-family", "06_01_two", "06_01")
	addCorpusOwner(owners, "one-family", "06_01_three", "06_01")

	ranked := rankCorpusOwners(owners)
	if len(ranked) != 2 {
		t.Fatalf("ranked owners = %d", len(ranked))
	}
	if ranked[0].Owner != "broad" || !ranked[0].Qualified {
		t.Fatalf("broad owner = %+v", ranked[0])
	}
	if ranked[1].Owner != "one-family" || ranked[1].Qualified {
		t.Fatalf("one-family owner = %+v", ranked[1])
	}
}

func TestCorpusNextLaneNamesIndexExpressionFeasibility(t *testing.T) {
	if got := corpusNextLane("ast-node-indexexpression"); got !=
		"M5CF-general-index-expression-feasibility" {
		t.Fatalf("next lane = %q", got)
	}
}

func TestCorpusNextLaneAdvancesPastRetainedIndexTranche(t *testing.T) {
	if got := corpusNextLane("match-pattern-lowering"); got !=
		"M5MF-general-match-pattern-lowering-feasibility" {
		t.Fatalf("next lane = %q", got)
	}
}

func TestCorpusNextLaneNamesInterfaceUpcastFeasibility(t *testing.T) {
	if got := corpusNextLane("interface-existential-upcast"); got !=
		"M5UF-general-interface-existential-upcast-feasibility" {
		t.Fatalf("next lane = %q", got)
	}
}

func TestCorpusNextLaneAdvancesToIteratorLiteralFeasibility(t *testing.T) {
	if got := corpusNextLane("ast-node-iteratorliteral"); got !=
		"M5IF-general-iterator-literal-feasibility" {
		t.Fatalf("next lane = %q", got)
	}
}

func TestCorpusNextLaneAdvancesToPlaceholderExpressionFeasibility(t *testing.T) {
	if got := corpusNextLane("ast-node-placeholderexpression"); got !=
		"M5PF-general-placeholder-expression-feasibility" {
		t.Fatalf("next lane = %q", got)
	}
}
