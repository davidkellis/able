package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestSemanticBytecodeCallableFixtureSelectsBeforeStart(t *testing.T) {
	dir := t.TempDir()
	enterWorkingDir(t, dir)
	t.Setenv(semanticSelectionTraceEnv, "1")
	t.Setenv(semanticImageCacheDirEnv, filepath.Join(t.TempDir(), "semantic-cache"))
	writeFile(t, filepath.Join(dir, "main.able"), `
fn main() {
  answer := { value => value + 1 }
  print(answer(41))
}
`)

	code, stdout, stderr := captureCLI(t, []string{
		"--exec-mode=semantic-bytecode",
		"run",
		"main.able",
	})
	if code != 0 {
		t.Fatalf("semantic execution returned %d: %s", code, stderr)
	}
	assertOutputContainsAll(t, stdout, "42")
	assertTextContainsAll(t, stderr, "selected before program evaluation")
}

func TestSemanticBytecodeSelectsBeforeProgramEvaluation(t *testing.T) {
	dir := t.TempDir()
	enterWorkingDir(t, dir)
	t.Setenv(semanticSelectionTraceEnv, "1")
	t.Setenv(semanticImageCacheDirEnv, filepath.Join(t.TempDir(), "semantic-cache"))
	writeFile(t, filepath.Join(dir, "main.able"), `
fn main() {
  print(42)
}
`)

	code, stdout, stderr := captureCLI(t, []string{
		"--exec-mode=semantic-bytecode",
		"run",
		"main.able",
	})
	if code != 0 {
		t.Fatalf("semantic execution returned %d: %s", code, stderr)
	}
	assertOutputContainsAll(t, stdout, "42")
	assertTextContainsAll(t, stderr, "selected before program evaluation")
}

func TestSemanticBytecodeTypechecksBeforeSelection(t *testing.T) {
	dir := t.TempDir()
	enterWorkingDir(t, dir)
	t.Setenv(semanticSelectionTraceEnv, "1")
	t.Setenv(semanticImageCacheDirEnv, filepath.Join(t.TempDir(), "semantic-cache"))
	writeFile(t, filepath.Join(dir, "main.able"), `
fn invalid() -> i32 {
  "not an integer"
}

fn main() {
  print("must not execute")
}
`)

	code, stdout, stderr := captureCLI(t, []string{
		"--exec-mode=semantic-bytecode",
		"run",
		"main.able",
	})
	if code == 0 {
		t.Fatalf("invalid semantic program unexpectedly succeeded")
	}
	if stdout != "" {
		t.Fatalf("semantic program printed before typecheck rejection: %q", stdout)
	}
	assertTextContainsAll(t, stderr, "typechecker:")
	if strings.Contains(stderr, "selected before program evaluation") {
		t.Fatalf("semantic executor selected before typecheck rejection: %s", stderr)
	}
}

func TestSemanticBytecodeImageCacheMissHitAndSourceInvalidation(t *testing.T) {
	dir := t.TempDir()
	enterWorkingDir(t, dir)
	t.Setenv(semanticSelectionTraceEnv, "1")
	t.Setenv(semanticImageCacheDirEnv, filepath.Join(t.TempDir(), "semantic-cache"))
	entry := filepath.Join(dir, "main.able")
	writeFile(t, entry, `
fn main() {
  print(41)
}
`)

	args := []string{"--exec-mode=semantic-bytecode", "run", "main.able"}
	code, stdout, stderr := captureCLI(t, args)
	if code != 0 {
		t.Fatalf("semantic cache miss returned %d: %s", code, stderr)
	}
	assertOutputContainsAll(t, stdout, "41")
	assertTextContainsAll(t, stderr, "image cache miss")

	code, stdout, stderr = captureCLI(t, args)
	if code != 0 {
		t.Fatalf("semantic cache hit returned %d: %s", code, stderr)
	}
	assertOutputContainsAll(t, stdout, "41")
	assertTextContainsAll(t, stderr, "image cache hit")

	writeFile(t, entry, `
fn main() {
  print(42)
}
`)
	code, stdout, stderr = captureCLI(t, args)
	if code != 0 {
		t.Fatalf("semantic cache invalidation returned %d: %s", code, stderr)
	}
	assertOutputContainsAll(t, stdout, "42")
	assertTextContainsAll(t, stderr, "image cache miss")
}

func TestSemanticBytecodeFutureCacheMissHitParity(t *testing.T) {
	dir := t.TempDir()
	enterWorkingDir(t, dir)
	t.Setenv(semanticSelectionTraceEnv, "1")
	t.Setenv(semanticImageCacheDirEnv, filepath.Join(t.TempDir(), "semantic-cache"))
	writeFile(t, filepath.Join(dir, "main.able"), `
fn answer() -> i32 { 42 }

fn main() {
  spawn answer()
  future_flush()
  print(42)
}
`)

	args := []string{"--exec-mode=semantic-bytecode", "run", "main.able"}
	code, stdout, stderr := captureCLI(t, args)
	if code != 0 {
		t.Fatalf("semantic Future cache miss returned %d: %s", code, stderr)
	}
	assertOutputContainsAll(t, stdout, "42")
	assertTextContainsAll(t, stderr, "image cache miss", "selected before program evaluation")

	code, stdout, stderr = captureCLI(t, args)
	if code != 0 {
		t.Fatalf("semantic Future cache hit returned %d: %s", code, stderr)
	}
	assertOutputContainsAll(t, stdout, "42")
	assertTextContainsAll(t, stderr, "image cache hit", "selected before program evaluation")
}
