package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDiamondReexportsPreserveDeclarationIdentity(t *testing.T) {
	entry := filepath.Join("..", "..", "..", "..", "fixtures", "exec", "13_12_diamond_reexports", "main.able")
	body, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "diamond.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "initialize\n7\n7\n7\n7\ninteger\ntext\ninteger\nalias\ncell\nnamed\n7\n2\nnamespace\ninteger\n" {
		t.Fatalf("diamond re-exports: %q", got)
	}
}

func TestQualifiedGenericTypeThroughWildcardSourceExport(t *testing.T) {
	fixture := filepath.Join("..", "..", "..", "..", "fixtures", "exec", "13_12_diamond_reexports")
	root := t.TempDir()
	for _, name := range []string{"package.yml", "base.able", "left.able", "right.able", "main.able"} {
		body, err := os.ReadFile(filepath.Join(fixture, name))
		if err != nil {
			t.Fatal(err)
		}
		if name == "main.able" {
			if !strings.Contains(string(body), "second:Box i32") {
				t.Fatal("shared qualified-type probe changed")
			}
			body = []byte(strings.Replace(string(body), "second:Box i32", "second:bundle.Box i32", 1))
		}
		if err := os.WriteFile(filepath.Join(root, name), body, 0600); err != nil {
			t.Fatal(err)
		}
	}
	body, err := compileFile(filepath.Join(root, "main.able"))
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "qualified.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); !strings.HasSuffix(got, "7\n2\nnamespace\ninteger\n") {
		t.Fatalf("qualified exported generic type: %q", got)
	}
}

func TestDistinctReexportsStillConflict(t *testing.T) {
	for name, definition := range map[string]string{
		"alias":            `type Item = i32`,
		"generic_alias":    `type Item T = ?T`,
		"struct":           `struct Item {value:i32}`,
		"generic_struct":   `struct Item T {value:T}`,
		"union":            `union Item = i32 | nil`,
		"generic_union":    `union Item<T> = T | nil`,
		"interface":        `interface Item {fn value(self:Self)->i32}`,
		"function":         `fn Item(value:i32)->i32 {value}`,
		"generic_function": `fn Item<T>(value:T)->T {value}`,
		"global":           `Item := 1`,
		"runtime_spelling": `struct IndexError {value:i32}`,
	} {
		t.Run(name, func(t *testing.T) {
			right := definition
			if name == "alias" {
				// Two aliases of one type are the same type (spec 4.7).
				right = `type Item = i64`
			}
			item := "Item"
			if name == "runtime_spelling" {
				item = "IndexError"
			}
			entry := writeReexportPackage(t, map[string]string{
				"main.able":  "package main\nimport collisions.left.{" + item + "}\nimport collisions.right.{" + item + "}\nfn main() {}",
				"left.able":  "package left\n" + definition,
				"right.able": "package right\n" + right,
			})
			if _, err := compileFile(entry); err == nil || !strings.Contains(err.Error(), "conflict") {
				t.Fatalf("distinct %s imports: %v", name, err)
			}
		})
	}
}

func TestAmbientRuntimeTypesAreNotPackageExports(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"main.able":  "package main\nimport collisions.empty.{IndexError}\nfn main() {}",
		"empty.able": "package empty\nfn value()->i32 {1}",
	})
	if _, err := compileFile(entry); err == nil || !strings.Contains(err.Error(), "not exported") {
		t.Fatalf("ambient type export: %v", err)
	}
}

func TestPrivateReexportsAreRejected(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"main.able": "package main\nimport collisions.left.{Secret}\nfn main() {}",
		"left.able": "package left\nprivate struct Secret {}",
	})
	if _, err := compileFile(entry); err == nil || !strings.Contains(err.Error(), "private") {
		t.Fatalf("private type export: %v", err)
	}
}

func TestWildcardExportsDoNotImportNamesIntoLexicalBodies(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"main.able":    "package main\nimport collisions.wrapper.*\nfn main() {print(local())}",
		"wrapper.able": "package wrapper\nexport * from collisions.source\nfn local()->i32 {value()}",
		"source.able":  "package source\nfn value()->i32 {1}",
	})
	if _, err := compileFile(entry); err == nil || !strings.Contains(err.Error(), "value") {
		t.Fatalf("export accidentally imported a local binding: %v", err)
	}
}

func TestInvalidNamedSourceExportsAreRejected(t *testing.T) {
	for _, definition := range []string{"export Missing", "private struct Hidden {}\nexport Hidden"} {
		entry := writeReexportPackage(t, map[string]string{
			"main.able": "package main\n" + definition + "\nfn main() {}",
		})
		if _, err := compileFile(entry); err == nil {
			t.Fatalf("invalid source export accepted: %s", definition)
		}
	}
}

func writeReexportPackage(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	files["package.yml"] = "name: collisions\n"
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(root, "main.able")
}
