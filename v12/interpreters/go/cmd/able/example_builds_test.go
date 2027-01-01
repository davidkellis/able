package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"able/interpreter-go/pkg/graal"
)

// A program that passes the checker and does not build is a defect. The
// examples are built in parts, so that each test stays short.
func TestExampleProgramsBuild1(t *testing.T) { buildExamplePrograms(t, 0) }
func TestExampleProgramsBuild2(t *testing.T) { buildExamplePrograms(t, 1) }
func TestExampleProgramsBuild3(t *testing.T) { buildExamplePrograms(t, 2) }
func TestExampleProgramsBuild4(t *testing.T) { buildExamplePrograms(t, 3) }
func TestExampleProgramsBuild5(t *testing.T) { buildExamplePrograms(t, 4) }
func TestExampleProgramsBuild6(t *testing.T) { buildExamplePrograms(t, 5) }

const exampleBuildParts = 6

var mainFunction = regexp.MustCompile(`(?m)^fn main *\(`)

func buildExamplePrograms(t *testing.T, part int) {
	if testing.Short() {
		t.Skip("builds many programs")
	}
	requireJava(t)
	useJVMTestHome(t)
	root, err := filepath.Abs("../../../..")
	if err != nil {
		t.Fatal(err)
	}
	dir, count := t.TempDir(), 0
	for _, tree := range exampleProgramTrees {
		err := filepath.WalkDir(filepath.Join(root, tree), func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".able") {
				return err
			}
			name, _ := filepath.Rel(root, path)
			name = filepath.ToSlash(name)
			if _, wrong := exampleProgramsWithErrors[name]; wrong {
				return nil
			}
			source, err := os.ReadFile(path)
			if err != nil || !mainFunction.Match(source) {
				return err
			}
			count++
			if count%exampleBuildParts != part {
				return nil
			}
			if code := graal.Run([]string{"-quiet", "-typecheck", "strict", "-o", filepath.Join(dir, "program.jar"), path}); code != 0 {
				t.Errorf("%s does not build", name)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if count < 100 {
		t.Fatalf("found only %d programs", count)
	}
}
