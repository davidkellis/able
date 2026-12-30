package graal

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCompiledHashOwnershipRegistryRoots(t *testing.T) {
	openJars(t)
	source := `import able.kernel.{HashMap}
fn owned_factory()->HashMap String i64 {map:HashMap String i64:=HashMap.new();map.raw_set("a",7_i64);map}
fn owned_copy(map:HashMap String i64)->HashMap String i64 {map.raw_clone()}
fn owned_token(map:HashMap String i64)->i64 {map.handle}
fn main() {}`
	jar := hashKernelJar(t, source)
	archive, err := zip.OpenReader(jar)
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	mode := "registered"
	for _, file := range archive.File {
		if file.Name == "able/prog/Program.class" {
			r, err := file.Open()
			if err != nil {
				t.Fatal(err)
			}
			body, err := io.ReadAll(r)
			r.Close()
			if err != nil {
				t.Fatal(err)
			}
			if bytes.Contains(body, []byte("createOwned")) {
				mode = "owned"
			}
		}
	}
	java := graalJava(t)
	classes := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "--release", "21", "-cp", jar, "-d", classes, "testdata/OwnedCompilerOracle.java")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compile ownership oracle: %v\n%s", err, output)
	}
	cmd = exec.CommandContext(ctx, java, "-cp", jar+string(os.PathListSeparator)+classes, "able.prog.OwnedCompilerOracle", mode)
	output, err := cmd.CombinedOutput()
	if err != nil || !strings.HasPrefix(string(output), "compiled hash ownership oracle passed ") {
		t.Fatalf("compiled ownership oracle: %v\n%s", err, output)
	}
	t.Log(strings.TrimSpace(string(output)))
}
