package graal

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"testing"

	"able/interpreter-go/pkg/parser"
)

func errorClassBytes(t *testing.T, jar string, class string) []byte {
	t.Helper()
	data, err := os.ReadFile(jar)
	if err != nil {
		t.Fatal(err)
	}
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range archive.File {
		if file.Name != class+".class" {
			continue
		}
		reader, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(reader)
		reader.Close()
		if err != nil {
			t.Fatal(err)
		}
		return body
	}
	t.Fatalf("missing class %s", class)
	return nil
}

func TestErrorPayloadCanonicalRuntimeClassABI(t *testing.T) {
	openJars(t)
	bootstrap := compileJar(t, "bootstrap_errors.able", `fn main() {}`)
	canonical := hashKernelJar(t, `import able.core.errors.{IndexError,RangeError,MatchError}
fn main() {}`)
	for _, class := range []string{indexErrorClass, rangeErrorClass, matchErrorClass} {
		if !bytes.Equal(errorClassBytes(t, bootstrap, class), errorClassBytes(t, canonical, class)) {
			t.Fatalf("canonical provider changed shared runtime class %s", class)
		}
	}
}

func TestErrorPayloadCustomProviderIsNotNormalized(t *testing.T) {
	moduleParser, err := parser.NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer moduleParser.Close()
	module, err := moduleParser.ParseModule([]byte(`struct IndexError {index:i64,length:i64}
impl Error for IndexError {fn message(self:Self)->String {"custom"};fn cause(self:Self)->?Error {nil}}`))
	if err != nil {
		t.Fatal(err)
	}
	if class := canonicalRuntimeErrorClass("able.core.errors", "IndexError", module); class != "" {
		t.Fatalf("custom body acquired kernel class %s", class)
	}
	if class := canonicalRuntimeErrorClass("user.errors", "IndexError", module); class != "" {
		t.Fatalf("user nominal acquired kernel class %s", class)
	}
}

func TestErrorPayloadAcrossDynamicLoaders(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main() {
 pkg:=dyn.def_package("payload.dynamic")!
 pkg.def("import able.core.errors.{IndexError}\nfn index()->i64 {values:Array i32:=[3];do {values[8]!;0_i64} rescue {case error=>error.value match {case IndexError {index,length}=>index+length,case _=>-1_i64}}}")!
 dynimport payload.dynamic.{index}
 print(index())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_payload.able", source)); got != "9\n" {
		t.Fatalf("dynamic payload: %q", got)
	}
}
