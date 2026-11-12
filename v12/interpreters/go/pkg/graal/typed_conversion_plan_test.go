package graal

import (
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestTypedAssertionConversionKeepsDestinationSeparateFromStaging(t *testing.T) {
	source := valType{kind: kindUnion, class: "test/Source"}
	declared := outcomeType(kindOption, longType())
	target := ast.ID("value")
	pattern := ast.TypedP(target, ast.Nullable(ast.Ty("i64")))
	assignment := ast.Assign(pattern, ast.ID("source"))
	g := &gen{
		bindings: map[string]binding{"source": {slot: 0, typ: source}}, nextSlot: 1,
		patBind: map[ast.Pattern]binding{}, typedConversions: map[*ast.TypedPattern]binding{},
		patternSubjects: map[*ast.AssignmentExpression]binding{}, undefinedSlots: map[int]string{},
	}
	if err := g.scanTypedAssertion(assignment, pattern, source, declared); err != nil {
		t.Fatal(err)
	}
	destination := g.bindings["value"]
	conversion := g.typedConversions[pattern]
	staged := g.patBind[target]
	if conversion.slot == destination.slot || staged.slot == destination.slot || conversion.slot == staged.slot {
		t.Fatalf("assertion can publish before commit: destination=%d conversion=%d staging=%d", destination.slot, conversion.slot, staged.slot)
	}
}
