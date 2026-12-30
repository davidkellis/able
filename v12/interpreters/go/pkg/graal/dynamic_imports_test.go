package graal

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"able/interpreter-go/pkg/parser"
)

func TestDynamicImportMetadataUsesOnlyParsedTopLevelDeclarations(t *testing.T) {
	p, err := parser.NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	module, err := p.ParseModule([]byte(`import sample.types.{
 Thing::别名,
 Other
}
import sample.tools::工具
import sample.more.*
fn main() {import hidden.local.*}
`))
	if err != nil {
		t.Fatal(err)
	}
	metadata := dynamicImportMetadata(module)
	if strings.Contains(string(metadata), "hidden") {
		t.Fatal("local import escaped its lexical scope")
	}
	source := strings.TrimPrefix(string(metadata), "ABLE-JVM-IMPORTS-1\n") + "fn main() {}\n"
	reparsed, err := p.ParseModule([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	before, _ := json.Marshal(module.Imports)
	after, _ := json.Marshal(reparsed.Imports)
	if !bytes.Equal(before, after) {
		t.Fatalf("import declaration roundtrip: %s / %s", before, after)
	}
	original, err := jarBytes(map[string][]byte{"unchanged.txt": []byte("retained")})
	if err != nil {
		t.Fatal(err)
	}
	body, err := withDynamicImports(original, module)
	if err != nil {
		t.Fatal(err)
	}
	archive, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, file := range archive.File {
		r, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		content, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			t.Fatal(err)
		}
		if file.Name == dynamicImportsPath {
			found++
			if !bytes.Equal(content, metadata) {
				t.Fatal("import metadata changed in archive")
			}
		}
		if file.Name == "unchanged.txt" && string(content) != "retained" {
			t.Fatal("archive metadata rewrite changed an existing entry")
		}
	}
	if found != 1 {
		t.Fatal("missing import metadata")
	}
}

func TestDynamicPackageRetainsImportsAcrossAliasesAndFailedDefinitions(t *testing.T) {
	openJars(t)
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	jar := compileJar(t, "imports_oracle.able", "fn main() {}")
	java := graalJava(t)
	classes := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "--release", "21", "-cp", jar, "-d", classes, "testdata/DynamicImportsOracle.java")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compile import oracle: %v\n%s", err, output)
	}
	cmd = exec.CommandContext(ctx, java, "-cp", jar+string(os.PathListSeparator)+classes, "able.prog.DynamicImportsOracle")
	if output, err := cmd.CombinedOutput(); err != nil || !strings.HasPrefix(string(output), "dynamic imports oracle passed") {
		t.Fatalf("retained dynamic imports: %v\n%s", err, output)
	}
}
