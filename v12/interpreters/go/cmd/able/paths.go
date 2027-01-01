package main

import (
	"fmt"
	"os"
	"path/filepath"

	"able/interpreter-go/internal/moduleenv"
	"able/interpreter-go/pkg/driver"
)

const defaultStdlibVersion = moduleenv.DefaultStdlibVersion

type searchPathOptions struct{ skipStdlibDiscovery bool }

func collectSearchPaths(base string, opts searchPathOptions, extra ...driver.SearchPath) ([]driver.SearchPath, error) {
	return moduleenv.CollectSearchPaths(base, moduleenv.SearchPathOptions{SkipStdlibDiscovery: opts.skipStdlibDiscovery, EnsureStdlib: ensureCachedStdlib}, extra...)
}
func sourceRootOnlySearchPaths() bool { return moduleenv.SourceRootOnlySearchPaths() }
func finalizeSearchPaths(paths []driver.SearchPath, manifest bool) ([]driver.SearchPath, error) {
	return moduleenv.FinalizeSearchPaths(paths, manifest)
}
func ensureCachedStdlib() (string, error)     { return moduleenv.EnsureCachedStdlib() }
func splitPathListEnv(value string) []string  { return moduleenv.SplitPathListEnv(value) }
func looksLikeStdlibPathCLI(path string) bool { return moduleenv.LooksLikeStdlibPath(path) }
func looksLikeKernelPathCLI(path string) bool { return moduleenv.LooksLikeKernelPath(path) }
func collectKernelPaths(base string) []string { return moduleenv.CollectKernelPaths(base) }
func toolKernelPaths() []string               { return moduleenv.ToolKernelPaths() }
func collectStdlibPaths(base string) []string { return moduleenv.CollectStdlibPaths(base) }
func findKernelRoots(base string) []string    { return moduleenv.FindKernelRoots(base) }
func findStdlibRoots(base string) []string    { return moduleenv.FindStdlibRoots(base) }
func resolveReplEntryPath(base string) (string, error) {
	// Try override first.
	overrides := loadGlobalOverrides()
	if stdlibPath, ok := overrides[normalizeGitURL(defaultStdlibGitURL)]; ok {
		candidate := filepath.Join(resolvePackageSrcPath(stdlibPath), "repl.able")
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate, nil
		}
	}
	// Try cached stdlib.
	if cachedPath, err := ensureCachedStdlib(); err == nil {
		candidate := filepath.Join(cachedPath, "repl.able")
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate, nil
		}
	}
	// Fall back to filesystem walk and env vars.
	for _, root := range collectStdlibPaths(base) {
		candidate := filepath.Join(root, "repl.able")
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("unable to locate stdlib repl.able (set ABLE_PATH or ABLE_MODULE_PATHS)")
}
