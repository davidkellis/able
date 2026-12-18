package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEnsureEmbeddedKernelRefreshesStaleSameVersionCache(t *testing.T) {
	home := t.TempDir()
	t.Setenv("ABLE_HOME", home)

	target, err := ensureEmbeddedKernel()
	if err != nil {
		t.Fatalf("initial ensureEmbeddedKernel: %v", err)
	}
	kernelPath := filepath.Join(target, "kernel.able")
	if err := os.WriteFile(kernelPath, []byte("stale kernel"), 0o644); err != nil {
		t.Fatalf("write stale kernel: %v", err)
	}

	refreshed, err := ensureEmbeddedKernel()
	if err != nil {
		t.Fatalf("refresh ensureEmbeddedKernel: %v", err)
	}
	if refreshed != target {
		t.Fatalf("refreshed target = %q, want %q", refreshed, target)
	}
	if !embeddedKernelCacheCurrent(target, filepath.Dir(target)) {
		t.Fatal("cached embedded kernel was not refreshed")
	}
}

// Builds of one kernel version share the cache directory. A kernel module
// that another build embedded must not stay behind and load with this one.
func TestEnsureEmbeddedKernelDropsModulesThisBuildDoesNotEmbed(t *testing.T) {
	home := t.TempDir()
	t.Setenv("ABLE_HOME", home)

	target, err := ensureEmbeddedKernel()
	if err != nil {
		t.Fatalf("initial ensureEmbeddedKernel: %v", err)
	}
	foreign := filepath.Join(target, "other_build_module.able")
	if err := os.WriteFile(foreign, []byte("package kernel\nstruct OtherBuild {}\n"), 0o644); err != nil {
		t.Fatalf("write foreign module: %v", err)
	}
	if embeddedKernelCacheCurrent(target, filepath.Dir(target)) {
		t.Fatal("a cache holding a module this build does not embed counts as current")
	}

	refreshed, err := ensureEmbeddedKernel()
	if err != nil {
		t.Fatalf("refresh ensureEmbeddedKernel: %v", err)
	}
	if refreshed != target {
		t.Fatalf("refreshed target = %q, want %q", refreshed, target)
	}
	if _, err := os.Stat(foreign); !os.IsNotExist(err) {
		t.Fatalf("foreign module still cached (stat err %v)", err)
	}
	if !embeddedKernelCacheCurrent(target, filepath.Dir(target)) {
		t.Fatal("cached embedded kernel was not refreshed")
	}
}
