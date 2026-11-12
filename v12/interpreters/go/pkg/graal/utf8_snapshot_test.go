package graal

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestUTF8SnapshotProjectionPreservesConstructorDiagnosticFrames(t *testing.T) {
	source := `import able.text.string.{String::Text}
import able.kernel.{__able_String_from_builtin}
fn failing(bytes:Array u8)->i64 {
 text:=Text.from_bytes(bytes)
 snapshot:=__able_String_from_builtin(text)
 snapshot.len() as i64
}
fn main() {print(failing([255_u8]))}`
	var messages []string
	for _, input := range []string{source, strings.Replace(source, "snapshot:=", "_ = text; snapshot:=", 1)} {
		entry := primitiveStringEntry(t, primitiveStringProvider, input)
		body, err := compileFile(entry)
		if err != nil {
			t.Fatal(err)
		}
		jar := filepath.Join(t.TempDir(), "invalid.jar")
		if err := os.WriteFile(jar, body, 0600); err != nil {
			t.Fatal(err)
		}
		message := jarFailure(t, jar)
		messages = append(messages, strings.ReplaceAll(message, filepath.Dir(filepath.Dir(entry)), "fixture"))
	}
	if messages[0] != messages[1] || !strings.Contains(messages[0], "invalid UTF-8 at byte 0") {
		t.Fatalf("optimized/fallback diagnostics differ:\n%s\n%s", messages[0], messages[1])
	}
}

func runUTF8SnapshotCase(t *testing.T, source, want string, projected bool) {
	t.Helper()
	entry := primitiveStringEntry(t, primitiveStringProvider, source)
	body, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	archive, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range archive.File {
		if file.Name != "able/prog/Program.class" {
			continue
		}
		reader, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		code, err := io.ReadAll(reader)
		reader.Close()
		if err != nil {
			t.Fatal(err)
		}
		if !projected && !bytes.Contains(code, []byte("kernel_encode_utf8")) {
			t.Fatal("ordinary encoder missing from unproven use")
		}
	}
	jar := filepath.Join(t.TempDir(), "snapshot.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	if projected {
		dump, err := exec.Command(filepath.Join(filepath.Dir(graalJava(t)), "javap"), "-c", "-p", "-classpath", jar, "able.prog.Program").CombinedOutput()
		if err != nil {
			t.Fatalf("javap: %v\n%s", err, dump)
		}
		selected, copied := false, false
		for _, line := range strings.Split(string(dump), "\n") {
			if strings.HasPrefix(line, "  ") && !strings.HasPrefix(line, "    ") && strings.Contains(line, "(") && strings.HasSuffix(line, ";") {
				selected = strings.Contains(line, " able_main(") || strings.Contains(line, " failing(") || strings.Contains(line, " project(")
			}
			if selected && strings.Contains(line, "invokestatic") {
				if strings.Contains(line, "kernel_encode_utf8:") {
					t.Fatalf("projected function still encodes UTF-8:\n%s", dump)
				}
				copied = copied || strings.Contains(line, "java/util/Arrays.copyOf:")
			}
		}
		if !copied {
			t.Fatalf("projected function has no owned snapshot:\n%s", dump)
		}
	}
	if got := runJar(t, graalJava(t), jar); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestUTF8SnapshotProjectionPreservesConstructionAndAliasIsolation(t *testing.T) {
	runUTF8SnapshotCase(t, `import able.text.string.{String::Text}
import able.kernel.{__able_String_from_builtin::encode}
fn source()->Array u8 {print("source");[65_u8,195_u8,169_u8]}
fn main() {
 original:=source()
 text:=Text.from_bytes(original)
 original[0]=90_u8
 snapshot:=encode(text)
 snapshot[1]=88_u8
 print(snapshot[0]);print(snapshot.len());print(original[0]);print(original[1])
}`, "source\n65\n3\n90\n195\n", true)
}

func TestUTF8SnapshotProjectionPreservesStrictErrors(t *testing.T) {
	runUTF8SnapshotCase(t, `import able.text.string.{String::Text}
import able.kernel.{__able_String_from_builtin}
fn failing(bytes:Array u8)->i64 {
 text:=Text.from_bytes(bytes)
 snapshot:=__able_String_from_builtin(text)
 snapshot.size() as i64
}
fn main() {
 print(failing([128_u8]) rescue {case _:Error=>-1_i64})
 print(failing([240_u8,159_u8,152_u8,128_u8]))
}`, "-1\n4\n", true)
}

func TestUTF8SnapshotProjectionRejectsRepeatedAndDeferredUses(t *testing.T) {
	for _, source := range []string{
		`fn main() {text:=__able_String_to_builtin([65_u8]);a:=__able_String_from_builtin(text);a[0]=90_u8;b:=__able_String_from_builtin(text);print(b[0])}`,
		`fn main() {text:=__able_String_to_builtin([65_u8]);read:={=>__able_String_from_builtin(text)};a:=read();a[0]=90_u8;print(read()[0])}`,
		`fn main() {text:=__able_String_to_builtin([65_u8]);for n in 0...2 {a:=__able_String_from_builtin(text);print(a[0]);a[0]=90_u8}}`,
	} {
		want := "65\n"
		if bytes.Contains([]byte(source), []byte("for n")) {
			want = "65\n65\n"
		}
		runUTF8SnapshotCase(t, source, want, false)
	}
}

func TestUTF8SnapshotProjectionRejectsRebindingAndVisibleStrings(t *testing.T) {
	runUTF8SnapshotCase(t, `fn main() {
 text:=__able_String_to_builtin([65_u8]);text="B"
 snapshot:=__able_String_from_builtin(text);print(snapshot[0]);print(text)
}`, "66\nB\n", false)
}

func TestUTF8SnapshotProjectionRetainsDirectDecodeErrors(t *testing.T) {
	runUTF8SnapshotCase(t, `fn project(bytes:Array u8)->i64 {
 text:=__able_String_to_builtin(bytes)
 snapshot:=__able_String_from_builtin(text)
 snapshot.len() as i64
}

fn main() {print(project([65_u8]));print(project([255_u8]) rescue {case _:Error=>-1_i64})}`,
		"1\n-1\n", true)
}

func TestUTF8SnapshotProjectionUsesGeneralPrimitiveConstructorBodies(t *testing.T) {
	runUTF8SnapshotCase(t, `import able.text.string.{String::Text}
import able.kernel.{__able_String_from_builtin}
fn bake(bytes:Array u8)->String {Text {bytes:bytes,len_bytes:bytes.len()}}
fn main() {
 source:=[65_u8,0_u8,195_u8,169_u8]
 text:=bake(source)
 source.clear()
 snapshot:=__able_String_from_builtin(text)
 print(snapshot[0]);print(snapshot[1]);print(snapshot.len());print(snapshot.capacity());print(source.len())
}`, "65\n0\n4\n4\n0\n", true)
}

func TestUTF8SnapshotProjectionDoesNotAssumeFactoryNames(t *testing.T) {
	runUTF8SnapshotCase(t, `import able.text.string.{String::Text}
import able.kernel.{__able_String_from_builtin}
fn from_bytes_unchecked(bytes:Array u8)->String {print("factory");Text {bytes:bytes,len_bytes:bytes.len()}}
fn main() {
 source:=[65_u8]
 text:=from_bytes_unchecked(source)
 source[0]=90_u8
 snapshot:=__able_String_from_builtin(text)
 print(snapshot[0])
}`, "factory\n65\n", false)
}
