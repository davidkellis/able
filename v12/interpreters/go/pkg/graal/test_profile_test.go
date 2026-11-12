package graal

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testProfileEntry(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, source := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(dir, "main.able")
}

func compileTestProfile(t *testing.T, entry string, enabled bool) string {
	t.Helper()
	jar := filepath.Join(t.TempDir(), "profile.jar")
	args := []string{"-o", jar, entry}
	if enabled {
		args = append([]string{"-with-tests"}, args...)
	}
	if code := Run(args); code != 0 {
		t.Fatalf("profile %v compile exit %d", enabled, code)
	}
	return jar
}

func TestCompilerTestProfileMergesPrivateScope(t *testing.T) {
	entry := testProfileEntry(t, map[string]string{
		"main.able":   "private fn secret()->i64 {7_i64};fn main()->void {print(secret())}",
		"a.test.able": "fn verify()->i64 {secret()};print(verify())",
		"b.spec.able": "print(secret()+1_i64)",
	})
	java := graalJava(t)
	if got := runJar(t, java, compileTestProfile(t, entry, false)); got != "7\n" {
		t.Fatalf("production: %q", got)
	}
	if got := runJar(t, java, compileTestProfile(t, entry, true)); got != "7\n8\n7\n" {
		t.Fatalf("test profile: %q", got)
	}
	if compilerIncludeTests {
		t.Fatal("CLI test profile leaked")
	}
}

func TestCompilerTestProfileChecksSelectedFiles(t *testing.T) {
	entry := testProfileEntry(t, map[string]string{"main.able": "fn main()->void {}", "bad.test.able": "value:i32:=1_u64"})
	jar := filepath.Join(t.TempDir(), "checked.jar")
	if code := Run([]string{"-typecheck", "strict", "-o", jar, entry}); code != 0 {
		t.Fatalf("production checker included tests: %d", code)
	}
	invalid := filepath.Join(t.TempDir(), "invalid.jar")
	if code := Run([]string{"-with-tests", "-typecheck", "strict", "-o", invalid, entry}); code != 1 {
		t.Fatalf("test diagnostic exit %d", code)
	}
	if _, err := os.Stat(invalid); !os.IsNotExist(err) {
		t.Fatalf("strict failure emitted JAR: %v", err)
	}
	if compilerIncludeTests {
		t.Fatal("failed invocation leaked test profile")
	}
	previous := compilerIncludeTests
	compilerIncludeTests = true
	defer func() { compilerIncludeTests = previous }()
	var output bytes.Buffer
	if err := checkCompilerSource(entry, entry, "strict", &output); err == nil || !strings.Contains(output.String(), "bad.test.able:") {
		t.Fatalf("test source origin lost: %v %s", err, &output)
	}
}

func TestCompilerTestProfileSkipsMalformedTestFiles(t *testing.T) {
	entry := testProfileEntry(t, map[string]string{"main.able": "fn main()->void {print(7_i64)}", "bad.spec.able": "fn broken( {"})
	compileTestProfile(t, entry, false)
	jar := filepath.Join(t.TempDir(), "bad.jar")
	if code := Run([]string{"-with-tests", "-o", jar, entry}); code != 1 {
		t.Fatalf("malformed selected test accepted: %d", code)
	}
}

func TestCompilerTestEntryRequiresProfile(t *testing.T) {
	for _, name := range []string{"entry.test.able", "entry.spec.able"} {
		entry := testProfileEntry(t, map[string]string{"main.able": "private fn secret()->i64 {9_i64}", name: "fn main()->void {print(secret())}"})
		entry = filepath.Join(filepath.Dir(entry), name)
		jar := filepath.Join(t.TempDir(), "bad.jar")
		if code := Run([]string{"-o", jar, entry}); code != 1 {
			t.Fatalf("test entry admitted in production: %d", code)
		}
		if got := runJar(t, graalJava(t), compileTestProfile(t, entry, true)); got != "9\n" {
			t.Fatalf("test entry private scope: %q", got)
		}
	}
}

func TestCompilerTestProfilePreservesPackagePrivacy(t *testing.T) {
	entry := testProfileEntry(t, map[string]string{"package.yml": "name: profileapp\n", "main.able": "package main;import profileapp.api.{secret};fn main()->void {print(secret())}", "api.able": "package api;private fn secret()->i64 {7_i64}", "api.test.able": "package api;fn verify()->i64 {secret()}"})
	if code := Run([]string{"-with-tests", "-o", filepath.Join(t.TempDir(), "bad.jar"), entry}); code != 1 {
		t.Fatalf("test profile exported a private production function: %d", code)
	}
}
