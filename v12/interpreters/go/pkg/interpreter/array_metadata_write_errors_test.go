package interpreter

import (
	"testing"

	"able/interpreter-go/pkg/runtime"
)

func TestArrayMetadataWriteFailuresAreRaisedInBothModes(t *testing.T) {
	module := mustParseModuleSource(t, `a:=[7,11];checks:=0;
 do {a.length=-1} or {checks+=100} rescue {case e:Error=>{
  if e.message()=="array length must be a non-negative integer" {checks+=1}
 }};
 ((a.capacity=-1) ensure {checks+=10}) rescue {case e:Error=>{
  if e.message()=="array capacity must be a non-negative integer" {checks+=1}
 }};
 if a.length!=2 || a.capacity!=2 {checks+=1000};a[1] match {case 11=>void,case _=>checks+=1000};checks`)
	for _, mode := range []string{"treewalker", "bytecode"} {
		t.Run(mode, func(t *testing.T) {
			interp := New()
			if mode == "bytecode" {
				interp = NewBytecode()
			}
			got := mustEvalModule(t, interp, module)
			integer, ok := got.(runtime.IntegerValue)
			if !ok || integer.BigInt().Int64() != 12 {
				t.Fatalf("uncatchable failure, changed storage or wrong cleanup: %#v", got)
			}
		})
	}
}

func TestArrayMetadataMemberAssignRaisesError(t *testing.T) {
	for _, field := range []string{"length", "capacity"} {
		t.Run(field, func(t *testing.T) {
			interp := New()
			array := &runtime.ArrayValue{Elements: []runtime.Value{runtime.NewSmallInt(7, runtime.IntegerI32)}}
			_, err := interp.MemberAssign(array, runtime.StringValue{Val: field}, runtime.NewSmallInt(-1, runtime.IntegerI32), interp.GlobalEnvironment())
			raised, ok := err.(raiseSignal)
			if !ok {
				t.Fatalf("expected an Able raise, got %T: %v", err, err)
			}
			problem, ok := raised.value.(runtime.ErrorValue)
			if !ok || problem.Message != "array "+field+" must be a non-negative integer" {
				t.Fatalf("lost diagnostic: %#v", raised.value)
			}
			if len(array.Elements) != 1 {
				t.Fatal("rejected write changed length")
			}
		})
	}
}
