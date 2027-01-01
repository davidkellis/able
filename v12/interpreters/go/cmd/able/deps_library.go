package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"able/interpreter-go/internal/moduleenv"
	"able/interpreter-go/internal/releaseassets"
	"able/interpreter-go/pkg/driver"
)

// installedLibrary is a standard library on this machine.
type installedLibrary struct {
	version string
	source  string // the directory of its sources
}

// provideLibrary finds, and if need be installs, the standard library and the
// kernel that the project can use.
func (d *dependencyInstaller) provideLibrary() error {
	var library, kernel driver.DependencySpec
	for key, spec := range d.manifest.Dependencies {
		switch {
		case spec == nil:
		case sanitizeName(key) == "able":
			library = *spec
		case sanitizeName(key) == "kernel":
			kernel = *spec
		}
	}
	if library.Path == "" && library.Git == "" {
		if _, err := d.findStdlib(strings.TrimSpace(library.Version)); err != nil {
			return fmt.Errorf("resolve stdlib: %w", err)
		}
	}
	if kernel.Path == "" && kernel.Git == "" {
		if err := d.findKernel(strings.TrimSpace(kernel.Version)); err != nil {
			return fmt.Errorf("resolve kernel: %w", err)
		}
	}
	return nil
}

// findStdlib follows spec 13.6.3: the global override, the one
// stdlib the environment names, then the installed one, which is fetched when
// absent. Stdlib checkouts elsewhere, for example in a directory above the
// project, are not considered.
func (d *dependencyInstaller) findStdlib(constraint string) (*installedLibrary, error) {
	if dir, ok := d.globalOverrides[normalizeGitURL(defaultStdlibGitURL)]; ok {
		d.logf("using override for stdlib (%s)", dir)
		return d.openStdlib(resolvePackageSrcPath(dir), "from the override")
	}
	src, err := moduleenv.EnvironmentStdlib()
	if err != nil {
		return nil, err
	}
	if src != "" {
		library, err := d.openStdlib(src, "from the environment")
		if err == nil && constraint != "" && !driver.VersionSatisfies(constraint, library.version) {
			return nil, fmt.Errorf("stdlib %s at %s, named by ABLE_MODULE_PATHS, ABLE_PATH or ABLE_STDLIB_ROOT, does not satisfy version %s", library.version, src, constraint)
		}
		return library, err
	}
	if constraint == "" {
		constraint = defaultStdlibVersion
	}
	if releaseassets.Available() && driver.VersionSatisfies(constraint, defaultStdlibVersion) {
		src, err := moduleenv.BundledStdlib()
		if err != nil {
			return nil, err
		}
		return d.openStdlib(src, "bundled")
	}
	best, versions := moduleenv.InstalledLibraryVersion(d.cacheDir, constraint)
	if best != "" {
		src, err := driver.CanonicalizeStdlibCandidateRoot(filepath.Join(d.cacheDir, "pkg", "src", "able", best))
		if err != nil {
			return nil, err
		}
		return d.openStdlib(src, "cached")
	}
	library, err := d.fetchStdlib(constraint)
	if err != nil {
		return nil, stdlibNotFound(constraint, versions, err)
	}
	return library, nil
}

// fetchStdlib installs the best published version as
// $ABLE_HOME/pkg/src/able/VERSION, where every command looks for it.
func (d *dependencyInstaller) fetchStdlib(constraint string) (*installedLibrary, error) {
	base := filepath.Join(d.cacheDir, "pkg", "src", "able")
	checkout, _, err := ensureGitCheckout(base, defaultStdlibGitURL, &driver.DependencySpec{Git: defaultStdlibGitURL, Version: constraint})
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(base, sanitizePathSegment(checkout))
	manifest, err := driver.LoadManifest(filepath.Join(dir, "package.yml"))
	if err != nil {
		return nil, err
	}
	if manifest.Name != "able" || !driver.VersionSatisfies(constraint, manifest.Version) {
		return nil, fmt.Errorf("the tag for %s contains package %s version %s", constraint, manifest.Name, manifest.Version)
	}
	installed := filepath.Join(base, sanitizePathSegment(manifest.Version))
	if err := os.Rename(dir, installed); err != nil {
		if _, exists := os.Stat(installed); exists != nil {
			return nil, err
		}
	}
	d.logf("fetched stdlib %s from git (%s)", manifest.Version, defaultStdlibGitURL)
	return d.openStdlib(resolvePackageSrcPath(installed), "installed")
}

func stdlibNotFound(constraint string, installed []string, fetching error) error {
	if len(installed) == 0 {
		return fmt.Errorf("no stdlib is installed, and fetching version %s failed: %w", constraint, fetching)
	}
	return fmt.Errorf("stdlib %s, which the project asks for, is not installed (installed: %s), and fetching it failed: %w", constraint, strings.Join(installed, ", "), fetching)
}

// openStdlib describes the stdlib whose sources are in src.
func (d *dependencyInstaller) openStdlib(src, origin string) (*installedLibrary, error) {
	_, manifestPath := ascendToManifest(src)
	if manifestPath == "" {
		return nil, fmt.Errorf("stdlib at %s has no package.yml", src)
	}
	manifest, err := driver.LoadManifest(manifestPath)
	if err != nil {
		return nil, err
	}
	version := strings.TrimSpace(manifest.Version)
	if version == "" {
		version = "0.0.0"
	}
	d.logf("using stdlib %s (%s, %s)", version, d.displayPath(src), origin)
	return &installedLibrary{version: version, source: src}, nil
}

func (d *dependencyInstaller) findKernel(constraint string) error {
	for _, src := range append(toolKernelPaths(), "") {
		if src == "" { // the embedded one
			var err error
			if src, err = ensureEmbeddedKernel(); err != nil {
				return fmt.Errorf("no kernel distribution found (embedded fallback: %w)", err)
			}
		}
		_, manifestPath := ascendToManifest(src)
		if manifestPath == "" {
			continue
		}
		manifest, err := driver.LoadManifest(manifestPath)
		if err != nil || sanitizeName(manifest.Name) != "kernel" {
			continue
		}
		version := strings.TrimSpace(manifest.Version)
		if version == "" {
			version = "0.0.0"
		}
		if constraint != "" && !driver.VersionSatisfies(constraint, version) {
			continue
		}
		d.logf("using kernel %s (%s)", version, d.displayPath(src))
		return nil
	}
	return fmt.Errorf("no kernel satisfies version %s", constraint)
}

func ascendToManifest(start string) (string, string) {
	dir := filepath.Clean(start)
	for {
		candidate := filepath.Join(dir, "package.yml")
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return dir, candidate
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", ""
		}
		dir = parent
	}
}
