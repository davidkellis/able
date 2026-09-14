package compiler

import (
	"strings"
	"testing"
)

func TestCompilerGoExternCallStaysNative(t *testing.T) {
	result := compileNoFallbackSource(t, strings.Join([]string{
		"package demo",
		"",
		"prelude go {",
		`import "os"`,
		"}",
		"",
		"extern go fn temp_dir() -> String {",
		"  return os.TempDir()",
		"}",
		"",
		"fn main() -> String {",
		"  temp_dir()",
		"}",
		"",
	}, "\n"))

	mainBody, ok := findCompiledFunction(result, "__able_compiled_fn_main")
	if !ok {
		t.Fatalf("main body not found")
	}
	for _, fragment := range []string{"__able_call_named(", "__able_call_value(", "__able_method_call_node(", "__able_member_get_method("} {
		if strings.Contains(mainBody, fragment) {
			t.Fatalf("expected ordinary go extern static call to avoid %q:\n%s", fragment, mainBody)
		}
	}
	if !strings.Contains(mainBody, "__able_compiled_fn_temp_dir(") {
		t.Fatalf("expected main to call compiled extern wrapper directly:\n%s", mainBody)
	}
	if !strings.Contains(string(result.Files["compiled.go"]), "func __able_host_fn_temp_dir()") {
		t.Fatalf("expected compiled host extern function to be rendered")
	}
}

func TestCompilerGoExternStructBoundaryExecutes(t *testing.T) {
	stdout := compileAndRunExecSourceWithOptions(t, "ablec-go-extern-struct-boundary-", strings.Join([]string{
		"package demo",
		"",
		"struct Box {",
		"  value: i32",
		"}",
		"",
		"extern go fn increment(box: Box) -> Box {",
		"  raw, ok := box.(map[string]any)",
		"  if !ok {",
		`    return map[string]any{"value": int32(-1)}`,
		"  }",
		"  current, _ := raw[\"value\"].(int32)",
		`  return map[string]any{"value": current + 1}`,
		"}",
		"",
		"fn main() -> void {",
		"  box := increment(Box { value: 41 })",
		"  print(box.value)",
		"}",
		"",
	}, "\n"), Options{
		PackageName: "main",
		EmitMain:    true,
	})
	if strings.TrimSpace(stdout) != "42" {
		t.Fatalf("expected extern struct boundary output 42, got %q", stdout)
	}
}

func TestCompilerGoExternMonoArrayReturnUsesNativeHostSlice(t *testing.T) {
	result := compileNoFallbackExecSourceWithOptions(t, "ablec-go-extern-array-return-", strings.Join([]string{
		"package demo",
		"",
		"extern go fn read_bytes() -> Array u8 {",
		"  return []uint8{65, 66}",
		"}",
		"",
		"fn main() -> void {",
		"  bytes := read_bytes()",
		"  print(bytes.length())",
		"  print(bytes.read_slot(0))",
		"}",
		"",
	}, "\n"), Options{
		PackageName:              "main",
		ExperimentalMonoArrays:   true,
		RequireStaticNoFallbacks: true,
	})

	body, ok := findCompiledFunction(result, "__able_compiled_fn_read_bytes")
	if !ok {
		t.Fatalf("compiled extern body not found")
	}
	if !strings.Contains(body, "return &__able_array_u8{Elements: __able_host_result}, nil") {
		t.Fatalf("expected mono-array extern return to transfer owned host []uint8 directly:\n%s", body)
	}
	if strings.Contains(body, "bridge.HostValueToRuntime") {
		t.Fatalf("expected mono-array extern return to avoid generic host return bridge:\n%s", body)
	}
}

func TestCompilerGoExternPrimitiveArgsAndReturnStayNative(t *testing.T) {
	result := compileNoFallbackExecSourceWithOptions(t, "ablec-go-extern-primitive-native-", strings.Join([]string{
		"package demo",
		"",
		"prelude go {",
		`import "strings"`,
		"}",
		"",
		"extern go fn has(value: String, needle: String) -> bool {",
		"  return strings.Contains(value, needle)",
		"}",
		"",
		"extern go fn first_at(value: String, needle: String) -> i32 {",
		"  return int32(strings.Index(value, needle))",
		"}",
		"",
		"fn main() -> void {",
		"  print(has(\"ceiling\", \"ei\"))",
		"  print(first_at(\"ceiling\", \"ei\"))",
		"}",
		"",
	}, "\n"), Options{
		PackageName:              "main",
		RequireStaticNoFallbacks: true,
	})

	body, ok := findCompiledFunction(result, "__able_compiled_fn_has")
	if !ok {
		t.Fatalf("compiled extern body not found")
	}
	for _, fragment := range []string{"bridge.RuntimeValueToHost", "bridge.HostValueToRuntime", "bridge.ToString(value)", "bridge.AsBool"} {
		if strings.Contains(body, fragment) {
			t.Fatalf("expected primitive extern body to avoid %q:\n%s", fragment, body)
		}
	}
	if !strings.Contains(body, "__able_host_arg_0 := value") || !strings.Contains(body, "__able_host_arg_1 := needle") {
		t.Fatalf("expected primitive extern args to pass native carriers directly:\n%s", body)
	}
	if !strings.Contains(body, "return __able_host_result, nil") {
		t.Fatalf("expected primitive extern return to stay native:\n%s", body)
	}

	body, ok = findCompiledFunction(result, "__able_compiled_fn_first_at")
	if !ok {
		t.Fatalf("compiled i32 extern body not found")
	}
	for _, fragment := range []string{"bridge.RuntimeValueToHost", "bridge.HostValueToRuntime", "bridge.AsInt32"} {
		if strings.Contains(body, fragment) {
			t.Fatalf("expected i32 extern body to avoid %q:\n%s", fragment, body)
		}
	}
	if !strings.Contains(body, "__able_host_arg_0 := value") || !strings.Contains(body, "__able_host_arg_1 := needle") {
		t.Fatalf("expected i32 extern args to pass native carriers directly:\n%s", body)
	}
	if !strings.Contains(body, "return __able_host_result, nil") {
		t.Fatalf("expected i32 extern return to stay native:\n%s", body)
	}
}

func TestCompilerGoExternBorrowedMonoArrayU8ArgUsesNativeCarrier(t *testing.T) {
	result := compileNoFallbackExecSourceWithOptions(t, "ablec-go-extern-borrowed-u8-arg-", strings.Join([]string{
		"package demo",
		"",
		"extern go fn borrowed_len(value: Array u8) -> i32 {",
		"  value = able_borrowed_bytes(value)",
		"  return int32(len(value))",
		"}",
		"",
		"fn main() -> void {",
		"  bytes: Array u8 := [65_u8, 66_u8]",
		"  print(borrowed_len(bytes))",
		"}",
		"",
	}, "\n"), Options{
		PackageName:              "main",
		ExperimentalMonoArrays:   true,
		RequireStaticNoFallbacks: true,
	})

	compiled := string(result.Files["compiled.go"])
	if !strings.Contains(compiled, "func able_borrowed_bytes(data []byte) []byte { return data }") {
		t.Fatalf("expected compiled host support to emit able_borrowed_bytes helper:\n%s", compiled)
	}
	body, ok := findCompiledFunction(result, "__able_compiled_fn_borrowed_len")
	if !ok {
		t.Fatalf("compiled extern body not found")
	}
	if !strings.Contains(body, "return able_borrowed_bytes(value.Elements)") {
		t.Fatalf("expected borrowed Array u8 arg to reuse mono-array carrier directly:\n%s", body)
	}
	if strings.Contains(body, "bridge.RuntimeValueToHost[[]uint8]") {
		t.Fatalf("expected borrowed Array u8 arg to avoid generic host bridge:\n%s", body)
	}
}

func TestCompilerGoExternArrayU8ArgCopyVsBorrowedSemantics(t *testing.T) {
	stdout := compileAndRunExecSourceWithOptions(t, "ablec-go-extern-array-u8-copy-vs-borrowed-", strings.Join([]string{
		"package demo",
		"",
		"extern go fn mutate_copied(value: Array u8) -> String {",
		"  value[0] = uint8('z')",
		"  return string(value)",
		"}",
		"",
		"extern go fn mutate_borrowed(value: Array u8) -> String {",
		"  value = able_borrowed_bytes(value)",
		"  value[0] = uint8('z')",
		"  return string(value)",
		"}",
		"",
		"fn main() -> void {",
		"  copied: Array u8 := [97_u8, 98_u8, 99_u8]",
		"  print(mutate_copied(copied))",
		"  print(copied[0]! as i32)",
		"  borrowed: Array u8 := [97_u8, 98_u8, 99_u8]",
		"  print(mutate_borrowed(borrowed))",
		"  print(borrowed[0]! as i32)",
		"}",
		"",
	}, "\n"), Options{
		PackageName:              "main",
		EmitMain:                 true,
		ExperimentalMonoArrays:   true,
		RequireStaticNoFallbacks: true,
	})

	lines := strings.Fields(strings.TrimSpace(stdout))
	expected := []string{"zbc", "97", "zbc", "122"}
	if len(lines) != len(expected) {
		t.Fatalf("expected %v output lines, got %q", expected, stdout)
	}
	for idx, want := range expected {
		if lines[idx] != want {
			t.Fatalf("stdout line %d: expected %q got %q (full stdout %q)", idx, want, lines[idx], stdout)
		}
	}
}

func TestCompilerGoExternUnionMonoArrayToRuntimeHelperUsesSpecializedArrayBridge(t *testing.T) {
	result := compileNoFallbackExecSourceWithOptions(t, "ablec-go-extern-array-union-", strings.Join([]string{
		"package demo",
		"",
		"struct BlobError {",
		"  message: String,",
		"}",
		"",
		"extern go fn read_bytes() -> BlobError | ?Array u8 {",
		"  return []uint8{65, 66}",
		"}",
		"",
		"fn main() -> void {",
		"  read_bytes() match {",
		"    case bytes: Array u8 => print(bytes.length()),",
		"    case _ => print(-1)",
		"  }",
		"}",
		"",
	}, "\n"), Options{
		PackageName:              "main",
		ExperimentalMonoArrays:   true,
		RequireStaticNoFallbacks: true,
	})

	compiled := string(result.Files["compiled.go"])
	if !strings.Contains(compiled, "return __able_array_u8_to(rt, raw.Value)") {
		t.Fatalf("expected mono-array union runtime bridge to use __able_array_u8_to:\n%s", compiled)
	}
	if strings.Contains(compiled, "unsupported union member type *__able_array_u8") {
		t.Fatalf("expected mono-array union runtime bridge to avoid unsupported member fallback")
	}
	body, ok := findCompiledFunction(result, "__able_compiled_fn_read_bytes")
	if !ok {
		t.Fatalf("compiled extern body not found")
	}
	if !strings.Contains(body, "if __able_host_slice, ok := __able_host_result.([]uint8); ok") {
		t.Fatalf("expected union extern return to detect host []uint8 directly:\n%s", body)
	}
	if !strings.Contains(body, "&__able_array_u8{Elements: __able_host_slice}") {
		t.Fatalf("expected union extern return to transfer native array member directly:\n%s", body)
	}
}

func TestCompilerGoExternMonoArrayU8ReturnTransfersOwnedHostSlice(t *testing.T) {
	stdout := compileAndRunExecSourceWithOptions(t, "ablec-go-extern-array-u8-owned-return-", strings.Join([]string{
		"package demo",
		"",
		"prelude go {",
		"var shared = []byte{'a', 'b', 'c'}",
		"}",
		"",
		"extern go fn read_shared() -> Array u8 {",
		"  return shared",
		"}",
		"",
		"extern go fn peek_shared() -> i32 {",
		"  return int32(shared[0])",
		"}",
		"",
		"fn main() -> void {",
		"  bytes := read_shared()",
		"  bytes[0] = 122_u8",
		"  print(peek_shared())",
		"}",
		"",
	}, "\n"), Options{
		PackageName:              "main",
		EmitMain:                 true,
		ExperimentalMonoArrays:   true,
		RequireStaticNoFallbacks: true,
	})
	if strings.TrimSpace(stdout) != "122" {
		t.Fatalf("expected owned host []uint8 transfer to reuse slice backing, got %q", stdout)
	}
}

func TestCompilerGoExternStructBoundaryWithNamedUnionFieldExecutes(t *testing.T) {
	stdout := compileAndRunExecSourceWithOptions(t, "ablec-go-extern-union-field-boundary-", strings.Join([]string{
		"package demo",
		"",
		"struct NotFound {}",
		"struct Other {}",
		"",
		"union IOErrorKind = NotFound | Other",
		"",
		"struct IOError {",
		"  kind: IOErrorKind,",
		"  message: String,",
		"  path: ?String,",
		"}",
		"",
		"extern go fn fail() -> IOError | void {",
		`  return map[string]any{"kind": "NotFound", "message": "missing", "path": nil}`,
		"}",
		"",
		"fn main() -> void {",
		"  fail() match {",
		"    case err: IOError => print(err.message),",
		"    case _ => print(\"ok\")",
		"  }",
		"}",
		"",
	}, "\n"), Options{
		PackageName: "main",
		EmitMain:    true,
	})
	if strings.TrimSpace(stdout) != "missing" {
		t.Fatalf("expected extern named-union field output missing, got %q", stdout)
	}
}

func TestCompilerGoExternVoidUnionImplicitReturnPreservesFailure(t *testing.T) {
	source := strings.Join([]string{
		"package demo",
		"",
		"struct NotFound {}",
		"struct Other {}",
		"",
		"union IOErrorKind = NotFound | Other",
		"",
		"struct IOError {",
		"  kind: IOErrorKind,",
		"  message: String,",
		"  path: ?String,",
		"}",
		"",
		"extern go fn fail() -> IOError | void {",
		`  return map[string]any{"kind": "NotFound", "message": "missing", "path": nil}`,
		"}",
		"",
		"fn forward() -> IOError | void { fail() }",
		"",
		"fn main() -> void {",
		"  forward() match {",
		"    case err: IOError => print(err.message),",
		"    case _ => print(\"ok\")",
		"  }",
		"}",
		"",
	}, "\n")

	for _, tc := range []struct {
		name string
		opts Options
	}{
		{name: "default", opts: Options{PackageName: "main", EmitMain: true}},
		{name: "execution_context", opts: Options{PackageName: "main", EmitMain: true, ExperimentalExecutionContext: true}},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			stdout := compileAndRunExecSourceWithOptions(t, "ablec-go-extern-void-union-implicit-return-"+tc.name+"-", source, tc.opts)
			if strings.TrimSpace(stdout) != "missing" {
				t.Fatalf("expected forwarded extern failure, got %q", stdout)
			}
		})
	}
}

func TestCompilerGoExternResultVoidBuildsAndPropagatesHostFailure(t *testing.T) {
	source := strings.Join([]string{
		"package demo",
		"",
		"prelude go {",
		`import "fmt"`,
		"}",
		"",
		"extern go fn mark(ok: bool) -> !void {",
		"  if !ok {",
		`    return nil, fmt.Errorf("host failure")`,
		"  }",
		"  return nil, nil",
		"}",
		"",
		"extern go fn notify() -> void {}",
		"",
		"fn capture(ok: bool) -> String {",
		"  do {",
		"    mark(ok)",
		`    "ok"`,
		"  } rescue {",
		"    case err: Error => err.message()",
		"  }",
		"}",
		"",
		"fn main() -> void {",
		"  notify()",
		"  print(capture(true))",
		"  print(capture(false))",
		"}",
		"",
	}, "\n")

	result := compileNoFallbackExecSourceWithOptions(t, "ablec-go-extern-result-void-", source, Options{
		PackageName:              "main",
		RequireStaticNoFallbacks: true,
	})
	body, ok := findCompiledFunction(result, "__able_compiled_fn_mark")
	if !ok {
		t.Fatalf("compiled result-void extern body not found")
	}
	if !strings.Contains(body, "if __able_host_err != nil {") || !strings.Contains(body, "__able_raise_control(nil, __able_runtime_result)") {
		t.Fatalf("expected result extern to translate bridge Error values into Able control flow:\n%s", body)
	}
	voidBody, ok := findCompiledFunction(result, "__able_compiled_fn_notify")
	if !ok {
		t.Fatalf("compiled plain-void extern body not found")
	}
	if strings.Contains(voidBody, "bridge.HostValueToRuntime") || strings.Contains(voidBody, "__able_runtime_result") {
		t.Fatalf("expected ordinary void extern to discard its host return without a runtime bridge:\n%s", voidBody)
	}

	stdout := compileAndRunExecSourceWithOptions(t, "ablec-go-extern-result-void-run-", source, Options{
		PackageName:              "main",
		EmitMain:                 true,
		RequireStaticNoFallbacks: true,
	})
	if strings.TrimSpace(stdout) != "ok\nhost failure" {
		t.Fatalf("expected host result-void extern to preserve success and catchable failure, got %q", stdout)
	}
}

func TestCompilerGoExternGenericUnwrapExecutesForNativeSuccessMembers(t *testing.T) {
	stdout := compileAndRunExecSourceWithOptions(t, "ablec-go-extern-generic-unwrap-", strings.Join([]string{
		"package demo",
		"",
		"prelude go {",
		`import "errors"`,
		"}",
		"",
		"struct IOError {",
		"  message: String,",
		"}",
		"",
		"impl Error for IOError {",
		"  fn message(self: Self) -> String { self.message }",
		"  fn cause(self: Self) -> ?Error { nil }",
		"}",
		"",
		"extern go fn write_count() -> IOError | i32 {",
		"  return int32(5)",
		"}",
		"",
		"extern go fn read_none() -> IOError | ?Array u8 {",
		"  _ = errors.New(\"unused\")",
		"  return nil",
		"}",
		"",
		"fn unwrap<T>(value: IOError | T) -> T {",
		"  value match {",
		"    case err: IOError => { raise err },",
		"    case ok: T => ok",
		"  }",
		"}",
		"",
		"fn main() -> void {",
		"  count := unwrap(write_count())",
		"  maybe := unwrap(read_none())",
		"  print(count)",
		"  print(maybe == nil)",
		"}",
		"",
	}, "\n"), Options{
		PackageName: "main",
		EmitMain:    true,
	})
	if strings.TrimSpace(stdout) != "5\ntrue" {
		t.Fatalf("expected extern generic unwrap output 5/true, got %q", stdout)
	}
}

func TestCompilerGoExternGenericUnwrapSpecializesOpaqueHostHandle(t *testing.T) {
	stdout := compileAndRunExecSourceWithOptions(t, "ablec-go-extern-generic-unwrap-handle-", strings.Join([]string{
		"package demo",
		"",
		"struct IOError {",
		"  message: String,",
		"}",
		"",
		"impl Error for IOError {",
		"  fn message(self: Self) -> String { self.message }",
		"  fn cause(self: Self) -> ?Error { nil }",
		"}",
		"",
		"extern go fn open_handle() -> IOError | IoHandle {",
		"  return new(int)",
		"}",
		"",
		"extern go fn handle_present(value: IoHandle) -> bool {",
		"  return value != nil",
		"}",
		"",
		"fn unwrap<T>(value: IOError | T) -> T {",
		"  value match {",
		"    case err: IOError => { raise err },",
		"    case ok: T => ok",
		"  }",
		"}",
		"",
		"fn main() -> void {",
		"  print(handle_present(unwrap(open_handle())))",
		"}",
		"",
	}, "\n"), Options{
		PackageName:              "main",
		EmitMain:                 true,
		RequireStaticNoFallbacks: true,
	})
	if strings.TrimSpace(stdout) != "true" {
		t.Fatalf("expected opaque host handle to survive generic unwrap, got %q", stdout)
	}
}

func TestCompilerGoExternGenericUnwrapPreservesNullableReturnTypeExprs(t *testing.T) {
	stdout := compileAndRunExecSourceWithOptions(t, "ablec-go-extern-generic-unwrap-nullable-return-", strings.Join([]string{
		"package demo",
		"",
		"struct IOError {",
		"  message: String,",
		"}",
		"",
		"impl Error for IOError {",
		"  fn message(self: Self) -> String { self.message }",
		"  fn cause(self: Self) -> ?Error { nil }",
		"}",
		"",
		"extern go fn read_none() -> IOError | ?Array u8 {",
		"  return nil",
		"}",
		"",
		"fn unwrap<T>(value: IOError | T) -> T {",
		"  value match {",
		"    case err: IOError => { raise err },",
		"    case ok: T => ok",
		"  }",
		"}",
		"",
		"fn read_implicit() -> ?Array u8 {",
		"  unwrap(read_none())",
		"}",
		"",
		"fn read_explicit() -> ?Array u8 {",
		"  return unwrap(read_none())",
		"}",
		"",
		"fn main() -> void {",
		"  print(read_implicit() == nil)",
		"  print(read_explicit() == nil)",
		"}",
		"",
	}, "\n"), Options{
		PackageName: "main",
		EmitMain:    true,
	})
	if strings.TrimSpace(stdout) != "true\ntrue" {
		t.Fatalf("expected nullable unwrap return output true/true, got %q", stdout)
	}
}

func TestCompilerGoExternUnionReturnExecutesThroughAnyCarrier(t *testing.T) {
	stdout := compileAndRunExecSourceWithOptions(t, "ablec-go-extern-union-any-return-", strings.Join([]string{
		"package demo",
		"",
		"struct IOError {",
		"  message: String,",
		"}",
		"",
		"impl Error for IOError {",
		"  fn message(self: Self) -> String { self.message }",
		"  fn cause(self: Self) -> ?Error { nil }",
		"}",
		"",
		"extern go fn maybe_name(ok: bool) -> IOError | String {",
		"  if ok {",
		"    return \"open\"",
		"  }",
		"  return map[string]any{ \"message\": \"closed\" }",
		"}",
		"",
		"fn main() -> void {",
		"  maybe_name(true) match {",
		"    case name: String => print(name),",
		"    case err: IOError => print(err.message)",
		"  }",
		"}",
		"",
	}, "\n"), Options{
		PackageName: "main",
		EmitMain:    true,
	})
	if strings.TrimSpace(stdout) != "open" {
		t.Fatalf("expected extern union return output open, got %q", stdout)
	}
}
