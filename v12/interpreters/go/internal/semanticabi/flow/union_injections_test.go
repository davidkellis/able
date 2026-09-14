package flow

import (
	"testing"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/parser"
)

func TestGeneralUnionInjectionsFreezeCanonicalNumericSelections(t *testing.T) {
	source := []byte(`package union_injections

struct Some T { value: T }
struct DivisionError {}
union Val = i32 | String
union Option T = nil | Some T
type Maybe T = Option T
union Result T = Error | T

fn main() -> void {
  text: Val = "hi"
  present: Maybe i32 = Some { value: 9 }
  failure: Result i32 = DivisionError {}
}
`)
	moduleParser, err := parser.NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer moduleParser.Close()
	module, err := moduleParser.ParseModule(source)
	if err != nil {
		t.Fatal(err)
	}
	image, coverage, err := LowerFunctionWithOptions(
		module,
		"main",
		"union_injections.able",
		2_302,
		Options{
			InterfaceTypes: map[string]bool{"Error": true},
			InterfaceConformances: map[string][]string{
				"Error": {"DivisionError"},
			},
		},
	)
	if err != nil {
		t.Fatalf("LowerFunction: %v; coverage=%+v", err, coverage)
	}
	if !coverage.Complete() || len(image.UnionTypes) != 3 ||
		len(image.UnionInjections) != 3 {
		t.Fatalf(
			"union injection coverage=%+v union_types=%d injections=%d",
			coverage,
			len(image.UnionTypes),
			len(image.UnionInjections),
		)
	}
	for index, record := range image.UnionInjections {
		if record.UnionType == record.SourceType {
			t.Fatalf("injection %d does not cross types: %+v", index, record)
		}
	}
	if _, err := semanticabi.Encode(image); err != nil {
		t.Fatal(err)
	}
}
