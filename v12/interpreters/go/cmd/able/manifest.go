package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"able/interpreter-go/internal/moduleenv"
	"able/interpreter-go/pkg/driver"
)

func loadManifestFrom(start string) (*driver.Manifest, error) {
	return moduleenv.LoadManifestFrom(start)
}

func resolveTargetMain(manifest *driver.Manifest, target *driver.TargetSpec) (string, error) {
	if manifest == nil || target == nil {
		return "", fmt.Errorf("missing manifest or target")
	}
	mainPath := strings.TrimSpace(target.Main)
	if mainPath == "" {
		return "", fmt.Errorf("target %q missing main entrypoint", target.OriginalName)
	}
	if filepath.IsAbs(mainPath) {
		return filepath.Clean(mainPath), nil
	}
	base := filepath.Dir(manifest.Path)
	if base == "" {
		return filepath.Clean(filepath.FromSlash(mainPath)), nil
	}
	return filepath.Join(base, filepath.FromSlash(mainPath)), nil
}

func looksLikePathCandidate(arg string) bool {
	if arg == "" {
		return false
	}
	if strings.Contains(arg, string(os.PathSeparator)) {
		return true
	}
	// Support forward/backward slashes regardless of host OS.
	if strings.Contains(arg, "/") || strings.Contains(arg, "\\") {
		return true
	}
	if filepath.Ext(arg) == ".able" {
		return true
	}
	if strings.HasPrefix(arg, ".") {
		return true
	}
	return false
}

func findManifest(start string) (string, error) { return moduleenv.FindManifest(start) }

func resolveAbleHome() (string, error) { return moduleenv.ResolveAbleHome() }

func loadLockfileForManifest(manifest *driver.Manifest) (*driver.Lockfile, error) {
	return moduleenv.LoadLockfileForManifest(manifest)
}
func manifestHasDependencies(manifest *driver.Manifest) bool {
	return moduleenv.ManifestHasDependencies(manifest)
}
