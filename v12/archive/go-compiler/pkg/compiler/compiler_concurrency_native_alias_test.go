package compiler

import (
	"strings"
	"testing"
)

func TestCompilerSpawnedNominalChannelAliasKeepsNativeCarrierIdentity(t *testing.T) {
	result := compileExecFixtureResult(t, "12_10_shared_reference_happens_before")

	mainBody := mustCompiledFunctionBody(t, result, "__able_compiled_fn_main_ctx")
	for _, fragment := range []string{
		"var box *Box = &Box{Value: int32(1)}",
		"box.Value = __able_tmp_",
		"__able_compiled_method_Channel_send_spec_ctx(channel, box, __able_child_ctx)",
	} {
		if !strings.Contains(mainBody, fragment) {
			t.Fatalf("expected spawned nominal reference to stay on its native carrier at %q:\n%s", fragment, mainBody)
		}
	}
	for _, fragment := range []string{
		"__able_member_set(",
		"__able_struct_Box_from(",
		"runtime.StructInstanceValue",
	} {
		if strings.Contains(mainBody, fragment) {
			t.Fatalf("expected spawned nominal mutation to avoid %q:\n%s", fragment, mainBody)
		}
	}

	fromBody := mustCompiledFunctionBody(t, result, "__able_struct_Box_from")
	if !strings.Contains(fromBody, "native.NativeStructCarrier().(*Box)") {
		t.Fatalf("expected runtime-to-native conversion to recover the original Box carrier:\n%s", fromBody)
	}
	toBody := mustCompiledFunctionBody(t, result, "__able_struct_Box_to_seen")
	if !strings.Contains(toBody, "out.Native = value") {
		t.Fatalf("expected semantic Box view to retain its native carrier:\n%s", toBody)
	}
	for _, fragment := range []string{
		"func (value *Box) NativeStructCarrier() any { return value }",
		"func (value *Box) LoadNativeStructField(",
		"func (value *Box) StoreNativeStructField(",
	} {
		if !strings.Contains(string(result.Files["compiled.go"]), fragment) {
			t.Fatalf("expected allocation-free native Box bridge method %q", fragment)
		}
	}
}

func TestCompilerNativeBridgeExemptsOnlyKernelRuntimeServices(t *testing.T) {
	result := compileExecFixtureResult(t, "12_10_shared_reference_happens_before")
	compiled := string(result.Files["compiled.go"])

	for _, nominal := range []string{"Ratio", "Range"} {
		fragment := "func (value *" + nominal + ") NativeStructCarrier() any { return value }"
		if !strings.Contains(compiled, fragment) {
			t.Fatalf("expected ordinary kernel value %s to retain the general native bridge", nominal)
		}
	}
	for _, service := range []string{"HashMap", "Channel", "Mutex", "AwaitWaker", "AwaitRegistration"} {
		fragment := "func (value *" + service + ") NativeStructCarrier() any"
		if strings.Contains(compiled, fragment) {
			t.Fatalf("expected kernel runtime service %s to retain its specialized lifecycle", service)
		}
	}
}
