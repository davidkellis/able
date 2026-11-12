package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func genericDefaultScopeEntry(t *testing.T, override string) string {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"package.yml": "name: default_scope\n",
		"contracts.able": `package contracts
interface Build {fn build()->Self}
interface Convert T {
 fn source(self:Self)->T
 fn into<U>(self:Self)->U where U:Build {U.build()}
}`,
		"main.able": `package main
import default_scope.contracts.{Build::Factory,Convert}
interface Build {fn unrelated(self:Self)->bool}
struct Product {value:i32}
impl Factory for Product {fn build()->Self {Product {value:42}}}
struct Source {}
impl Convert i32 for Source {
 fn source(self:Self)->i32 {7}
` + override + `
}
fn main() {print(Source {}.into<Product>().value);print(Source {}.source())}`,
	}
	for name, source := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	return filepath.Join(root, "main.able")
}

func TestGenericDefaultWhereClauseUsesDeclarationScope(t *testing.T) {
	for _, override := range []string{"", `fn into<U>(self:Self)->U where U:Factory {U.build()}`} {
		entry := genericDefaultScopeEntry(t, override)
		body, err := compileFile(entry)
		if err != nil {
			t.Fatal(err)
		}
		jar := filepath.Join(t.TempDir(), "default.jar")
		if err := os.WriteFile(jar, body, 0600); err != nil {
			t.Fatal(err)
		}
		if got := runJar(t, graalJava(t), jar); got != "42\n7\n" {
			t.Fatalf("generic default scope: %q", got)
		}
	}
}

func TestExplicitGenericOverrideRetainsImplementationScope(t *testing.T) {
	entry := genericDefaultScopeEntry(t, `fn into<U>(self:Self)->U where U:Build {U.build()}`)
	if _, err := compileFile(entry); err == nil || !strings.Contains(err.Error(), "where clause does not match") {
		t.Fatalf("unrelated same-named constraint accepted: %v", err)
	}
}
