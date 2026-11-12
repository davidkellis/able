package graal

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestLargeStringLiteralChunks(t *testing.T) {
	for _, value := range []string{
		strings.Repeat("x", 65534), strings.Repeat("x", 65535), strings.Repeat("x", 65536),
		strings.Repeat("\x00", 40000), strings.Repeat("é", 40000),
		strings.Repeat("世", 30000), strings.Repeat("🌍", 20000),
		strings.Repeat("a\x00é世🌍", 20000),
	} {
		chunks := stringLiteralChunks(value)
		if strings.Join(chunks, "") != value {
			t.Fatal("changed literal content")
		}
		for _, chunk := range chunks {
			if !utf8.ValidString(chunk) || len(modifiedUTF8(chunk)) > 65535 {
				t.Fatal("chunk splits a scalar or exceeds the classfile limit")
			}
		}
	}
}

func TestLargeStringLiterals(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, row := range []struct{ name, value string }{
		{"ascii_boundary", strings.Repeat("x", 65535)},
		{"ascii_large", strings.Repeat("x", 90000)},
		{"nul", strings.Repeat("\x00", 40000)},
		{"unicode", strings.Repeat("é世🌍", 20000)},
	} {
		for _, dynamic := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/dynamic=%t", row.name, dynamic), func(t *testing.T) {
				quoted, _ := json.Marshal(row.value)
				body := "import able.text.string\nfn text()->String {" + string(quoted) + "};fn run(){print(text().len_bytes());print(text()==text());return}"
				source := body + "\nfn main(){run()}"
				if dynamic {
					source = fmt.Sprintf(`fn main(){p:=dyn.def_package("large.literal")!;p.def(%q)!;dynimport large.literal.{run};run()}`, body)
				}
				want := fmt.Sprintf("%d\ntrue\n", len(row.value))
				entry := filepath.Join(t.TempDir(), "main.able")
				if err := os.WriteFile(entry, []byte(source), 0600); err != nil {
					t.Fatal(err)
				}
				runImplementationEntry(t, entry, want)
			})
		}
	}
}

func TestLargeStringHolderReuseAndReset(t *testing.T) {
	value := strings.Repeat("🌍", 16000)
	quoted, _ := json.Marshal(value)
	body, err := compileSource("holder.able", []byte("fn main(){print("+string(quoted)+"=="+string(quoted)+")}"))
	if err != nil {
		t.Fatal(err)
	}
	archive, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, file := range archive.File {
		if strings.HasPrefix(file.Name, "able/prog/StringLiteral_") {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("literal holder count: %d", count)
	}
	if _, err := compileSource("next.able", []byte("fn main(){print(1)}")); err != nil {
		t.Fatal(err)
	}
	if len(largeStringImages) != 0 || len(largeStringValues) != 0 {
		t.Fatal("literal registry leaked across compilations")
	}
}

func TestClassfileMethodLimitIsReported(t *testing.T) {
	a := newAssembler(newConstPool())
	a.code = make([]byte, 65536)
	if _, err := a.finish(0x0009, "oversized", "()V"); err == nil || !strings.Contains(err.Error(), "JVM code") {
		t.Fatalf("method limit: %v", err)
	}
}

func TestLargeStringSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	entry := filepath.Join("..", "..", "..", "..", "fixtures", "exec", "06_05_large_string_literals", "main.able")
	manifest, err := os.ReadFile(filepath.Join(filepath.Dir(entry), "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var expected struct {
		Expect struct {
			Stdout []string `json:"stdout"`
		} `json:"expect"`
	}
	if err := json.Unmarshal(manifest, &expected); err != nil {
		t.Fatal(err)
	}
	runImplementationEntry(t, entry, strings.Join(expected.Expect.Stdout, "\n")+"\n")
}
