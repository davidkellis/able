package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"able/interpreter-go/internal/moduleenv"

	"gopkg.in/yaml.v3"
)

func loadGlobalOverrides() map[string]string { return moduleenv.LoadGlobalOverrides() }
func loadGlobalOverridesFrom(path string) map[string]string {
	return moduleenv.LoadGlobalOverridesFrom(path)
}
func normalizeGitURL(url string) string        { return moduleenv.NormalizeGitURL(url) }
func resolvePackageSrcPath(path string) string { return moduleenv.ResolvePackageSrcPath(path) }

// saveGlobalOverrides writes the override map to $ABLE_HOME/overrides.yml.
func saveGlobalOverrides(overrides map[string]string) error {
	home, err := resolveAbleHome()
	if err != nil {
		return err
	}
	return saveGlobalOverridesTo(overrides, filepath.Join(home, "overrides.yml"))
}

func saveGlobalOverridesTo(overrides map[string]string, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create override directory: %w", err)
	}
	// Sort keys for deterministic output.
	keys := make([]string, 0, len(overrides))
	for k := range overrides {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	sorted := make(map[string]string, len(overrides))
	for _, k := range keys {
		sorted[k] = overrides[k]
	}
	data, err := yaml.Marshal(sorted)
	if err != nil {
		return fmt.Errorf("marshal overrides: %w", err)
	}
	return os.WriteFile(path, data, 0o644)
}
