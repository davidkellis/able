package semanticruntime

import (
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

func TestLateMemberProgramIndexPreservesExecutableRelation(t *testing.T) {
	program := adversarialLateMemberProgram()
	scanning := &Executor{program: program}
	indexed := &Executor{program: program}
	indexed.indexLateMemberProgram()
	queries := []lateMemberFeasibilityQuery{
		{owner: "Base", name: "same"},
		{owner: "Base", name: "alias_only"},
		{owner: "Alias", name: "alias_only"},
		{owner: "Alias", name: "same"},
		{owner: "Base", name: "conflict"},
		{owner: "Base", name: "foo.bar"},
		{owner: "foo", name: "bar"},
		{owner: "Base", name: "missing"},
		{owner: "", name: "same"},
	}
	for _, query := range queries {
		wantFunction, wantStatus := scanning.scanLateMemberFeasibility(query.owner, query.name)
		gotFunction, gotOK, gotAmbiguous := indexed.lateMemberFunction(query.owner, query.name)
		gotStatus := lateMemberFeasibilityMissing
		if gotOK {
			gotStatus = lateMemberFeasibilityFound
		} else if gotAmbiguous {
			gotStatus = lateMemberFeasibilityAmbiguous
		}
		if gotFunction != wantFunction || gotStatus != wantStatus {
			t.Errorf("lookup(%q,%q)=(%d,%d), want (%d,%d)",
				query.owner, query.name, gotFunction, gotStatus, wantFunction, wantStatus)
		}
	}
	if function, ok, ambiguous := indexed.lateMemberFunction("Base", "alias_only"); function != 1 || !ok || ambiguous {
		t.Fatalf("direct alias target lookup=(%d,%t,%t), want (1,true,false)",
			function, ok, ambiguous)
	}
	if function, ok, ambiguous := indexed.lateMemberFunction("Base", "conflict"); function != 0 || ok || !ambiguous {
		t.Fatalf("ambiguous lookup=(%d,%t,%t), want (0,false,true)",
			function, ok, ambiguous)
	}
}

func TestLateMemberResolutionRejectsNonNominalReceivers(t *testing.T) {
	executor := &Executor{program: adversarialLateMemberProgram()}
	executor.indexLateMemberProgram()
	for _, tag := range []uint32{
		semanticabi.TagKindInterfaceValue,
		semanticabi.TagKindDynRef,
		semanticabi.TagKindBool,
	} {
		_, err := executor.resolveMember(executionValue{cell: semanticabi.Cell{Tag: tag}}, "same")
		if err == nil || !strings.Contains(err.Error(), "not a nominal receiver") {
			t.Errorf("tag=%d error=%v, want non-nominal receiver", tag, err)
		}
	}
}

func adversarialLateMemberProgram() *semanticabi.ProgramImage {
	strings := []string{
		"Alias", "Base", "pkg.Base.same", "pkg.Alias.alias_only",
		"other.Base.conflict", "third.Base.conflict", "pkg.Base.foo.bar",
	}
	return &semanticabi.ProgramImage{
		Strings: strings,
		Types:   []semanticabi.TypeRecord{{Name: 1}},
		Definitions: []semanticabi.ProgramDefinition{{
			Kind: semanticabi.ProgramDefinitionTypeAlias, Name: 0, TargetType: 0,
		}},
		Functions: []semanticabi.ProgramFunction{
			{QualifiedName: 2},
			{QualifiedName: 3},
			{QualifiedName: 4},
			{QualifiedName: 5},
			{QualifiedName: 6},
		},
	}
}
