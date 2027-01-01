package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"able/interpreter-go/internal/moduleenv"
	"able/interpreter-go/pkg/driver"

	"github.com/go-git/go-git/v5/plumbing"
)

type registryFetcher struct {
	base string
}

var nullRegistryFetcher *registryFetcher

func newRegistryFetcher(cacheDir string) *registryFetcher {
	if cacheDir == "" {
		return nullRegistryFetcher
	}
	return &registryFetcher{
		base: cacheDir,
	}
}

func (r *registryFetcher) Fetch(registry, name, version string) (*driver.LockedPackage, string, error) {
	if r == nil {
		return nil, "", errors.New("registry fetcher not initialised")
	}
	registryDir := os.Getenv("ABLE_REGISTRY")
	if registryDir == "" {
		registryDir = filepath.Join(r.base, "registry")
	}
	packageDir := filepath.Join(registryDir, registry, name, version)
	if entries, err := os.ReadDir(filepath.Dir(packageDir)); err == nil {
		var versions []string
		for _, entry := range entries {
			versions = append(versions, entry.Name())
		}
		if best := driver.BestVersion(version, versions); best != "" {
			version, packageDir = best, filepath.Join(filepath.Dir(packageDir), best)
		}
	}
	info, err := os.Stat(packageDir)
	if err != nil {
		return nil, "", fmt.Errorf("registry: package %s@%s not found in %s: %w", name, version, packageDir, err)
	}
	if !info.IsDir() {
		return nil, "", fmt.Errorf("registry: expected directory at %s", packageDir)
	}

	srcDir := filepath.Join(packageDir, "src")
	if _, err := os.Stat(srcDir); err != nil {
		return nil, "", fmt.Errorf("registry: package %s@%s missing src directory: %w", name, version, err)
	}

	cacheSrc := filepath.Join(r.base, "pkg", "src", sanitizeName(name), version)
	if err := copyOrSyncDir(srcDir, cacheSrc); err != nil {
		return nil, "", fmt.Errorf("registry: copy %s -> %s: %w", srcDir, cacheSrc, err)
	}

	checksum, err := dirChecksum(srcDir)
	if err != nil {
		return nil, "", fmt.Errorf("registry: checksum %s: %w", srcDir, err)
	}

	return &driver.LockedPackage{
		Name:     sanitizeName(name),
		Version:  version,
		Source:   fmt.Sprintf("registry:%s/%s/%s", registry, sanitizeName(name), version),
		Checksum: checksum,
	}, packageDir, nil
}

func copyOrSyncDir(src, dst string) error {
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	// Remove stale files from destination.
	dstEntries, err := os.ReadDir(dst)
	if err == nil {
		for _, entry := range dstEntries {
			found := false
			for _, srcEntry := range entries {
				if srcEntry.Name() == entry.Name() {
					found = true
					break
				}
			}
			if !found {
				if err := os.RemoveAll(filepath.Join(dst, entry.Name())); err != nil {
					return err
				}
			}
		}
	}

	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())
		if entry.IsDir() {
			if err := copyOrSyncDir(srcPath, dstPath); err != nil {
				return err
			}
		} else {
			if err := copyFile(srcPath, dstPath); err != nil {
				return err
			}
		}
	}
	return nil
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}

func dirChecksum(path string) (string, error) {
	h := sha256.New()
	err := filepath.WalkDir(path, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Name() == ".git" && d.IsDir() {
			return filepath.SkipDir // differs between clones of one commit
		}
		if d.IsDir() || d.Name() == ".git" {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		h.Write([]byte(filepath.Base(p)))
		h.Write(data)
		return nil
	})
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

type gitFetcher struct {
	cacheDir string
}

func newGitFetcher(cacheDir string) *gitFetcher {
	if cacheDir == "" {
		return nil
	}
	return &gitFetcher{cacheDir: cacheDir}
}

// Fetch puts the repository's files at the wanted revision in the package
// cache and returns their directory. A package locked before keeps its commit.
func (g *gitFetcher) Fetch(spec *driver.DependencySpec, locked *driver.LockedPackage) (*driver.LockedPackage, string, error) {
	url := strings.TrimSpace(spec.Git)
	baseDir := filepath.Join(g.cacheDir, "pkg", "src", moduleenv.GitCacheName(url))
	var version, commit string
	var err error
	if locked != nil {
		version = locked.Version
		_, commit, _ = moduleenv.GitSource(locked)
		err = moduleenv.EnsureGitCommit(baseDir, url, version, commit)
	} else {
		version, commit, err = ensureGitCheckout(baseDir, url, spec)
	}
	if err != nil {
		return nil, "", err
	}
	checkoutDir := filepath.Join(baseDir, sanitizePathSegment(version))
	checksum, err := dirChecksum(checkoutDir)
	if err != nil {
		return nil, "", err
	}
	return &driver.LockedPackage{Version: version, Source: fmt.Sprintf("git+%s@%s", url, commit), Checksum: checksum}, checkoutDir, nil
}

func ensureGitCheckout(base, url string, spec *driver.DependencySpec) (string, string, error) {
	return moduleenv.EnsureGitCheckout(base, url, spec)
}
func gitPinnedVersion(descriptor, commit string) string {
	return moduleenv.GitPinnedVersion(descriptor, commit)
}
func gitRevisionFromSpec(spec *driver.DependencySpec) (plumbing.Revision, string, error) {
	return moduleenv.GitRevisionFromSpec(spec)
}
func sanitizePathSegment(segment string) string { return moduleenv.SanitizePathSegment(segment) }
