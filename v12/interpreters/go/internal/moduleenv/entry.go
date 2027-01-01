package moduleenv

import (
	"errors"
	"path/filepath"

	"able/interpreter-go/pkg/driver"
)

// EntrySearchPaths resolves the same manifest, lockfile, and ambient sources
// used by the CLI, before a backend parses or lowers imported packages.
func EntrySearchPaths(entry string) ([]driver.SearchPath, error) {
	if err := releasePayloadError(); err != nil {
		return nil, err
	}
	manifest, err := LoadManifestFrom(entry)
	if err != nil && !errors.Is(err, ErrManifestNotFound) {
		return nil, err
	}
	lock, err := LoadLockfileForManifest(manifest)
	if err != nil {
		return nil, err
	}
	extra, err := BuildExecutionSearchPaths(manifest, lock)
	if err != nil {
		return nil, err
	}
	abs, err := filepath.Abs(entry)
	if err != nil {
		return nil, err
	}
	paths, err := CollectSearchPaths(filepath.Dir(abs), SearchPathOptions{SkipStdlibDiscovery: SelectsLibrary(extra)}, extra...)
	if err != nil {
		return nil, err
	}
	return FinalizeSearchPaths(paths, manifest != nil)
}
