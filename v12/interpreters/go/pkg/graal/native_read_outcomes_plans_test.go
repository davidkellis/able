package graal

import (
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestNativeReadOutcomeOrPlanRetriesAfterMissingContext(t *testing.T) {
	resetCompileState()
	definition := &ast.FunctionDefinition{ID: ast.ID("probe"), Body: ast.NewBlockExpression(nil)}
	sig := &fnSig{name: "probe", jvm: "probe", fn: definition, ret: longType()}
	g := &gen{bindings: map[string]binding{}, file: "or_retry.able", fn: sig, fns: map[string]*fnSig{"probe": sig}, structs: map[string]*structLayout{}, ifaces: map[string]*ifaceLayout{}, arrays: map[string]valType{}, specs: map[string]*fnSig{}, generics: map[string]*fnSig{}}
	if err := g.prescan(definition); err != nil {
		t.Fatal(err)
	}
	g.bindings["value"] = g.allocSlot(outcomeType(kindResult, longType()))
	expr := ast.NewOrElseExpression(ast.ID("value"), ast.NewBlockExpression([]ast.Statement{ast.ID("fallback")}), ast.ID("failure"))
	if _, err := g.orValueType(expr); err == nil {
		t.Fatal("missing fallback context unexpectedly inferred")
	}
	if g.orScanned[expr] {
		t.Fatal("failed speculation left an or plan marked complete")
	}
	bound, exists := g.orBound[expr]
	if !exists {
		t.Fatal("test did not reach handler binding allocation")
	}
	g.bindings["fallback"] = g.allocSlot(longType())
	typ, err := g.orValueType(expr)
	if err != nil || !typ.same(longType()) {
		t.Fatalf("retry result %v, error %v", typ, err)
	}
	if g.orBound[expr].slot != bound.slot {
		t.Fatal("retry replaced a handler binding that may already be captured")
	}
}

func TestNativeReadOutcomeOrReceiverFieldAssignment(t *testing.T) {
	source := `struct Item {value:i64}
fn read()->i64 {
 item:=Item {value:3_i64}
 values:=[item,Item {value:5_i64}]
 values[1]=(values[0] or {err=>raise err})
 (values[0] or {err=>raise err}).value=7_i64
 (values[1] or {err=>raise err}).value
}
fn main(){print(read())}`
	if got := runJar(t, graalJava(t), compileJar(t, "or_field_receiver.able", source)); got != "7\n" {
		t.Fatalf("handled indexed field receiver %q", got)
	}
}
