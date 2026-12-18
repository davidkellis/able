package moduleenv

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"able/interpreter-go/internal/releaseassets"

	"gopkg.in/yaml.v3"
)

// EmbeddedKernelVersion parses the version from the embedded kernel package.yml.
func EmbeddedKernelVersion() string {
	data, err := embeddedKernelFS.ReadFile("embedded/kernel/package.yml")
	if err != nil {
		return "0.0.0"
	}
	var manifest struct {
		Version string `yaml:"version"`
	}
	if err := yaml.Unmarshal(data, &manifest); err != nil || manifest.Version == "" {
		return "0.0.0"
	}
	return manifest.Version
}

// EnsureEmbeddedKernel extracts the embedded kernel to the ABLE_HOME cache
// and returns the path to the kernel src directory.
func EnsureEmbeddedKernel() (string, error) {
	if releaseassets.Available() {
		root, err := ReleaseRoot()
		if err != nil {
			return "", err
		}
		return filepath.Join(root, "kernel", "src"), nil
	}
	version := EmbeddedKernelVersion()
	cacheDir, err := ResolveAbleHome()
	if err != nil {
		return "", fmt.Errorf("resolve ABLE_HOME for embedded kernel: %w", err)
	}
	target := filepath.Join(cacheDir, "pkg", "src", "kernel", version, "src")
	parentDir := filepath.Dir(target)
	if EmbeddedKernelCacheCurrent(target, parentDir) {
		return target, nil
	}
	if err := extractEmbeddedFS(embeddedKernelFS, "embedded/kernel/src", target); err != nil {
		return "", fmt.Errorf("extract embedded kernel: %w", err)
	}
	// Every build of one kernel version shares this directory, so a file
	// another build embedded (a kernel module this one does not have) would
	// otherwise stay behind and load as part of this build's kernel.
	if err := pruneUnembeddedKernelFiles(target); err != nil {
		return "", fmt.Errorf("prune embedded kernel cache: %w", err)
	}
	// Also extract package.yml to parent directory for manifest loading.
	if err := extractEmbeddedFS(embeddedKernelFS, "embedded/kernel/package.yml", filepath.Join(parentDir, "package.yml")); err != nil {
		return "", fmt.Errorf("extract embedded kernel manifest: %w", err)
	}
	return target, nil
}

// EmbeddedKernelCacheCurrent reports whether the cached embedded files still
// match this CLI build, with no other file beside them. The kernel version
// intentionally changes less often than its declarations, so versioned cache
// paths alone cannot detect updates.
func EmbeddedKernelCacheCurrent(srcDir, packageDir string) bool {
	entries, err := fs.ReadDir(embeddedKernelFS, "embedded/kernel/src")
	if err != nil || len(entries) == 0 {
		return false
	}
	if stale, err := unembeddedKernelFiles(srcDir); err != nil || len(stale) > 0 {
		return false
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if !embeddedFileMatches(filepath.Join(srcDir, entry.Name()), "embedded/kernel/src/"+entry.Name()) {
			return false
		}
	}
	return embeddedFileMatches(filepath.Join(packageDir, "package.yml"), "embedded/kernel/package.yml")
}

// unembeddedKernelFiles lists the entries of a cached kernel src directory
// that this build does not embed.
func unembeddedKernelFiles(srcDir string) ([]string, error) {
	cached, err := os.ReadDir(srcDir)
	if err != nil {
		return nil, err
	}
	var stale []string
	for _, entry := range cached {
		if _, err := fs.Stat(embeddedKernelFS, "embedded/kernel/src/"+entry.Name()); err != nil {
			stale = append(stale, filepath.Join(srcDir, entry.Name()))
		}
	}
	return stale, nil
}

func pruneUnembeddedKernelFiles(srcDir string) error {
	stale, err := unembeddedKernelFiles(srcDir)
	if err != nil {
		return err
	}
	for _, path := range stale {
		if err := os.RemoveAll(path); err != nil {
			return err
		}
	}
	return nil
}

func embeddedFileMatches(path, embeddedPath string) bool {
	cached, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	embedded, err := embeddedKernelFS.ReadFile(embeddedPath)
	return err == nil && bytes.Equal(cached, embedded)
}

// extractEmbeddedFS extracts files from an embed.FS subtree to a target path.
// If srcPath points to a single file, dstPath is treated as the destination file path.
// If srcPath points to a directory, dstPath is treated as the destination directory.
func extractEmbeddedFS(fsys fs.FS, srcPath, dstPath string) error {
	info, err := fs.Stat(fsys, srcPath)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		// Single file extraction
		data, err := fs.ReadFile(fsys, srcPath)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(dstPath), 0o755); err != nil {
			return err
		}
		return os.WriteFile(dstPath, data, 0o644)
	}
	// Directory extraction
	return fs.WalkDir(fsys, srcPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(srcPath, path)
		if err != nil {
			return err
		}
		rel = strings.ReplaceAll(rel, "/", string(filepath.Separator))
		target := filepath.Join(dstPath, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, readErr := fs.ReadFile(fsys, path)
		if readErr != nil {
			return readErr
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}
