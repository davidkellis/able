package semanticruntime

import (
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

func TestLiveArrayPatternCommitsBindingsOnlyAfterFullMatch(t *testing.T) {
	executor := &Executor{instance: &Instance{heap: NewHeap()}}
	array, err := executor.newArrayFrom(
		[]executionValue{
			integerValue(3, 7),
			integerValue(3, 2),
			integerValue(3, 9),
		},
		3,
	)
	if err != nil {
		t.Fatal(err)
	}
	code := &executableCode{image: &semanticabi.Image{
		Strings: []string{"Array", "first", "tail"},
		Types:   []semanticabi.TypeRecord{{Name: 0}},
		Constants: []semanticabi.ConstantRecord{{
			Tag: semanticabi.TagKindInteger, Aux: 3,
			Data: []byte{0, 2},
		}},
		Patterns: []semanticabi.PatternRecord{
			{
				Kind:  semanticabi.PatternArray,
				Flags: semanticabi.PatternFlagHasRest,
				Type:  0, Constant: semanticabi.NoIndex,
				Binding: semanticabi.NoIndex, Child: semanticabi.NoIndex,
				EdgeCount: 2, RestBinding: 1,
			},
			{
				Kind: semanticabi.PatternBinding,
				Type: semanticabi.NoIndex, Constant: semanticabi.NoIndex,
				Binding: 0, Child: semanticabi.NoIndex,
				RestBinding: semanticabi.NoIndex,
			},
			{
				Kind: semanticabi.PatternLiteral,
				Type: semanticabi.NoIndex, Constant: 0,
				Binding: semanticabi.NoIndex, Child: semanticabi.NoIndex,
				RestBinding: semanticabi.NoIndex,
			},
		},
		PatternEdges: []semanticabi.PatternEdge{
			{
				Kind:    semanticabi.PatternSelectorArrayElement,
				Pattern: 1, Binding: semanticabi.NoIndex,
				Type: semanticabi.NoIndex,
			},
			{
				Kind:     semanticabi.PatternSelectorArrayElement,
				Selector: 1, Pattern: 2, Binding: semanticabi.NoIndex,
				Type: semanticabi.NoIndex,
			},
		},
		PatternBinds: []semanticabi.PatternBindingRecord{
			{Name: 1, Type: 0},
			{Name: 2, Type: 0},
		},
		MatchClauses: []semanticabi.MatchClauseRecord{{
			Pattern: 0, BindingCount: 2,
			GuardBlock: semanticabi.NoIndex,
		}},
		MatchSites: []semanticabi.MatchSiteRecord{{ClauseCount: 1}},
	}}
	values, matched, err := executor.matchClausePattern(code, 0, 0, array, nil)
	if err != nil || !matched {
		t.Fatalf("Array pattern match = %v, %v", matched, err)
	}
	if len(values) != 2 || values[0].payload() != 7 {
		t.Fatalf("Array pattern bindings = %#v", values)
	}
	rest, err := executor.arrayObject([]executionValue{values[1]}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if cells := rest.object.Fields[0].Cells; len(cells) != 1 ||
		cells[0].Payload != 9 {
		t.Fatalf("rest binding = %#v", cells)
	}
	code.image.Constants[0].Data = []byte{0, 3}
	values, matched, err = executor.matchClausePattern(code, 0, 0, array, values)
	if err != nil || matched || len(values) != 0 {
		t.Fatalf(
			"failed pattern leaked bindings: values=%#v matched=%v err=%v",
			values,
			matched,
			err,
		)
	}
}
