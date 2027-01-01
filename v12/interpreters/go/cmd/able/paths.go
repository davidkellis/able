package main

import (
	"errors"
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
func findKernelRoots(base string) []string    { return moduleenv.FindKernelRoots(base) }
func findStdlibRoots(base string) []string    { return moduleenv.FindStdlibRoots(base) }

// resolveReplEntryPath finds the REPL of the standard library that a program in
// the directory base would use.
func resolveReplEntryPath(base string, manifest *driver.Manifest, lock *driver.Lockfile) (string, error) {
	extras, err := buildExecutionSearchPaths(manifest, lock)
	if err != nil {
		return "", err
	}
	paths, err := collectSearchPaths(base, searchPathOptions{skipStdlibDiscovery: moduleenv.SelectsLibrary(extras)}, extras...)
	if err != nil {
		return "", err
	}
	if paths, err = finalizeSearchPaths(paths, manifest != nil); err != nil {
		return "", err
	}
	for _, path := range paths {
		for _, directory := range []string{path.Path, filepath.Join(path.Path, "src")} {
			if candidate := filepath.Join(directory, "repl.able"); path.Kind == driver.RootStdlib && isRegularFile(candidate) {
				return candidate, nil
			}
		}
	}
	return "", errors.New("the standard library in use has no repl.able")
}
