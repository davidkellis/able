package graal

import (
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/parser"
)

// Some canonical stdlib smoke files put assertions in main. Framework
// discovery alone can exit successfully without running any of them.
func TestGraalStdlibSmokePrograms(t *testing.T) {
	if os.Getenv("ABLE_GRAAL_STDLIB_SMOKE") != "1" {
		t.Skip("set ABLE_GRAAL_STDLIB_SMOKE=1 to run standalone stdlib smoke programs")
	}
	root, compiler := os.Getenv("ABLE_STDLIB_ROOT"), os.Getenv("ABLEGRAAL")
	if root == "" || !filepath.IsAbs(compiler) {
		t.Fatal("set ABLE_STDLIB_ROOT to a stdlib checkout and ABLEGRAAL to the absolute path of a built compiler")
	}
	root = filepath.Clean(root)
	if filepath.Base(root) == "src" {
		root = filepath.Dir(root)
	}
	root, err := filepath.Abs(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("ABLE_STDLIB_ROOT", root)
	java := graalJava(t)
	p, err := parser.NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	tests := filepath.Join(root, "tests")
	found := 0
	err = filepath.WalkDir(tests, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(entry.Name(), "_smoke.test.able") {
			return err
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		module, err := p.ParseModule(source)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		for _, stmt := range module.Body {
			fn, ok := stmt.(*ast.FunctionDefinition)
			if !ok || fn.ID == nil || fn.ID.Name != "main" {
				continue
			}
			found++
			name, err := filepath.Rel(tests, path)
			if err != nil {
				return err
			}
			t.Run(filepath.ToSlash(name), func(t *testing.T) {
				runStdlibSmokeProgram(t, compiler, java, entry.Name(), source)
			})
			break
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if found == 0 {
		t.Fatalf("no standalone smoke programs found in %s", tests)
	}
}

func runStdlibSmokeProgram(t *testing.T, compiler, java, name string, source []byte) {
	t.Helper()
	// Isolate sibling programs that each declare their own main.
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, name), source, 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 55*time.Second)
	defer cancel()
	for _, cmd := range []*exec.Cmd{
		exec.CommandContext(ctx, compiler, "-with-tests", "-o", "smoke.jar", name),
		exec.CommandContext(ctx, java, "-Xverify:all", "-jar", "smoke.jar"),
	} {
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", cmd, err, out)
		}
	}
}
