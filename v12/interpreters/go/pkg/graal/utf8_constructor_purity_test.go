package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUTF8LiteralProofRetainsUserArrayLengthEffects(t *testing.T) {
	provider := primitiveStringProvider + `
calls:i64:=0
fn len(bytes:Array u8)->i32 {calls=calls+1;bytes.size() as i32}
fn observed()->i64 {calls}
`
	source := `import able.text.string.{String::Text,observed}
import able.kernel.{__able_String_from_builtin}
fn main() {
 original:=[65_u8]
 text:=Text.from_bytes(original)
 snapshot:=__able_String_from_builtin(text)
 print(observed());print(snapshot[0])
}`
	var observed []string
	for _, input := range []string{source, strings.Replace(source, "snapshot:=", "_ = text; snapshot:=", 1)} {
		entry := primitiveStringEntry(t, provider, input)
		body, err := compileFile(entry)
		if err != nil {
			t.Fatal(err)
		}
		jar := filepath.Join(t.TempDir(), "effects.jar")
		if err := os.WriteFile(jar, body, 0600); err != nil {
			t.Fatal(err)
		}
		observed = append(observed, runJar(t, graalJava(t), jar))
	}
	if observed[0] != observed[1] || observed[0] != "1\n65\n" {
		t.Fatalf("optimized/ordinary Array.len effects differ: %q vs %q", observed[0], observed[1])
	}
}
