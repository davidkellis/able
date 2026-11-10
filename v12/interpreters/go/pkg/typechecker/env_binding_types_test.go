package typechecker

import "testing"

func TestDeclaredBindingTypeSurvivesFlowFactsAndClone(t *testing.T) {
	outer := NewEnvironment(nil)
	declared := UnionLiteralType{Members: []Type{IntegerType{Suffix: "i64"}, PrimitiveType{Kind: PrimitiveString}}}
	outer.Define("value", declared)
	outer.declareBindingType("value", declared)
	inner := outer.Extend()
	inner.Assign("value", IntegerType{Suffix: "i64"})
	for _, env := range []*Environment{outer, inner, inner.Clone()} {
		got, ok := env.declaredBindingType("value")
		if !ok || !exactTypeEquivalent(got, declared) {
			t.Fatalf("lost assignment contract: %v %v", got, ok)
		}
	}
	inner.Define("value", PrimitiveType{Kind: PrimitiveBool})
	for _, env := range []*Environment{inner, inner.Clone()} {
		if _, ok := env.declaredBindingType("value"); ok {
			t.Fatal("unannotated shadow inherited its parent's annotation")
		}
	}
	inner.declareBindingType("value", PrimitiveType{Kind: PrimitiveBool})
	inner.declareBindingType("value", PrimitiveType{Kind: PrimitiveString})
	got, ok := inner.Clone().declaredBindingType("value")
	if !ok || !exactTypeEquivalent(got, PrimitiveType{Kind: PrimitiveBool}) {
		t.Fatal("later annotation replaced the original contract")
	}
}
