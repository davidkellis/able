package graal

import (
	"os"
	"strings"
	"testing"
)

func TestSpawnPreparationAndPartialSharedFixtures(t *testing.T) {
	for _, tc := range []struct{ name, want string }{
		{"12_25_spawn_partial_calls", "12\nkept\n12\n0\n19\n1\n1\n20\n2\n18\n"},
		{"12_26_spawn_call_preparation", "callee first second\n12\n12\n107\n77\n77\n0\n8\n1\n7\n7\n"},
	} {
		body, err := os.ReadFile("../../../../fixtures/exec/" + tc.name + "/main.able")
		if err != nil {
			t.Fatal(err)
		}
		// The dynamic package wrapper supplies the package declaration.
		_, source, _ := strings.Cut(string(body), "\n")
		runCallbackUsageCases(t, []callbackUsageCase{{tc.name, source, tc.want}})
	}
}

func TestGenericFutureArgumentsUseParameterContext(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{{"parameter_context", `
 fn identity<T>(n:T)->T{n}
 fn main(){
 source:Future i64:=spawn do {future_yield();7_i64}
 print(identity<i64>(source.value()!!))
 handle:Future i64:=identity<Future i64>(source);print(handle.value()!)
 }`, "7\n7\n"}})
	if _, err := compileSource("future_argument_contract.able", []byte(`
 fn identity<T>(n:T)->T{n}
 fn main(){source:Future String:=spawn do {"wrong"};identity<i64>(source)}
 `)); err == nil || strings.Contains(err.Error(), "parser:") {
		t.Fatalf("incompatible Future payload accepted: %v", err)
	}
}

func TestSpawnPartialLoopAndSkippedBody(t *testing.T) {
	body, err := os.ReadFile("../../../../graal/benchmarks/spawn_partial_callbacks/spawn_partial_callbacks.able")
	if err != nil {
		t.Fatal(err)
	}
	source := string(body) + "\nfn main(){print(step(0_i64));print(step(1_i64));print(step(3_i64))}"
	runCallbackUsageCases(t, []callbackUsageCase{{"loop_partial", source, "0\n312487507\n937537521\n"}})
}
