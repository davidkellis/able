package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"able/interpreter-go/internal/moduleenv"
	"able/interpreter-go/pkg/driver"
)

const (
	defaultStdlibGitURL = moduleenv.DefaultStdlibGitURL
)

// resolvedPackage is a dependency that was found.
type resolvedPackage struct {
	pkg      *driver.LockedPackage
	manifest *driver.Manifest // nil when it has none
	root     string           // its directory on this machine
	identity string           // equal for the same package asked for twice
	local    bool             // a directory relative to the project, not a cached copy
}

func buildExecutionSearchPaths(manifest *driver.Manifest, lock *driver.Lockfile) ([]driver.SearchPath, error) {
	return moduleenv.BuildExecutionSearchPaths(manifest, lock)
}

type dependencyInstaller struct {
	manifest        *driver.Manifest
	manifestRoot    string
	cacheDir        string
	logs            []string
	registry        *registryFetcher
	git             *gitFetcher
	resolved        map[string]*resolvedPackage // by identity
	names           map[string]bool             // of the lockfile's packages
	globalOverrides map[string]string
	locked          *driver.Lockfile // the lockfile before this run
}

func newDependencyInstaller(manifest *driver.Manifest, cacheDir string) *dependencyInstaller {
	var root string
	if manifest != nil {
		root = filepath.Dir(manifest.Path)
	}
	return &dependencyInstaller{
		manifest:        manifest,
		manifestRoot:    root,
		cacheDir:        cacheDir,
		logs:            []string{},
		registry:        newRegistryFetcher(cacheDir),
		git:             newGitFetcher(cacheDir),
		globalOverrides: loadGlobalOverrides(),
	}
}

func (d *dependencyInstaller) logf(format string, args ...any) {
	d.logs = append(d.logs, fmt.Sprintf(format, args...))
}

// Install resolves the project's dependencies, puts them in the package cache
// and records them in lock. It also makes sure that there are a standard
// library and a kernel the project can use; the lockfile does not name them.
func (d *dependencyInstaller) Install(lock *driver.Lockfile) (bool, []string, error) {
	if d.manifest == nil {
		return false, d.logs, nil
	}
	changed, err := d.installPackages(lock)
	if err == nil {
		err = d.provideLibrary()
	}
	return changed, d.logs, err
}

// installPackages is Install for the packages in the lockfile alone.
func (d *dependencyInstaller) installPackages(lock *driver.Lockfile) (bool, error) {
	d.locked = &driver.Lockfile{Packages: lock.Packages, Dependencies: lock.Dependencies}
	d.resolved = map[string]*resolvedPackage{}
	// No package can have the name of the project or of what is always there.
	d.names = map[string]bool{sanitizeName(d.manifest.Name): true, "able": true, "kernel": true}
	requirements := moduleenv.Requirements(d.manifest, true)
	for _, want := range requirements {
		d.names[want.Key] = true
	}
	project := &resolvedPackage{manifest: d.manifest, root: d.manifestRoot, local: true}
	// The project's own dependencies come first: they have their keys as names.
	direct := make([]*resolvedPackage, len(requirements))
	for i, want := range requirements {
		found, err := d.resolve(want, project, true)
		if err != nil {
			return false, err
		}
		direct[i] = found
	}
	edges := make([]driver.LockedDependency, len(requirements))
	for i, want := range requirements {
		if err := d.installChildren(direct[i], []*resolvedPackage{direct[i]}); err != nil {
			return false, err
		}
		edges[i] = lockedEdge(want, direct[i])
	}

	packages := make([]*driver.LockedPackage, 0, len(d.resolved))
	for _, found := range d.resolved {
		packages = append(packages, found.pkg)
	}
	sort.Slice(packages, func(i, j int) bool { return packages[i].Name < packages[j].Name })
	root := sanitizeName(d.manifest.Name)
	changed := lock.Obsolete || lock.Root != root || !sameEdges(lock.Dependencies, edges) || len(packages) != len(lock.Packages)
	for _, pkg := range packages {
		changed = changed || !lockedPackageEqual(lock.Package(pkg.Name), pkg)
	}
	lock.Root, lock.Obsolete, lock.Dependencies, lock.Packages = root, false, edges, packages
	return changed, nil
}

func lockedEdge(want moduleenv.Requirement, found *resolvedPackage) driver.LockedDependency {
	return driver.LockedDependency{Key: want.Key, Name: found.pkg.Name, Version: found.pkg.Version, Dev: want.Dev}
}

// installChildren resolves what a package needs, and what that needs; path
// holds the packages that led here.
func (d *dependencyInstaller) installChildren(parent *resolvedPackage, path []*resolvedPackage) error {
	if parent.manifest == nil || parent.pkg.Dependencies != nil {
		return nil
	}
	edges := []driver.LockedDependency{}
	for _, want := range moduleenv.Requirements(parent.manifest, false) {
		found, err := d.resolve(want, parent, false)
		if err != nil {
			return err
		}
		for _, above := range path {
			if above == found {
				return fmt.Errorf("dependency cycle detected at %s", found.pkg.Name)
			}
		}
		if err := d.installChildren(found, append(path, found)); err != nil {
			return err
		}
		edges = append(edges, lockedEdge(want, found))
	}
	parent.pkg.Dependencies = edges
	return nil
}

// resolve finds a dependency. Two requirements for the same source are one
// package, which has to satisfy both.
func (d *dependencyInstaller) resolve(want moduleenv.Requirement, parent *resolvedPackage, direct bool) (*resolvedPackage, error) {
	found, err := d.find(want.Key, want.Spec, parent)
	if err != nil {
		return nil, err
	}
	if known := d.resolved[found.identity]; known != nil {
		if problem := moduleenv.Mismatch(want.Spec, known.pkg, direct); problem != "" {
			return nil, fmt.Errorf("%s needs %s %s for another dependency", parent.manifest.Name, want.Key, problem)
		}
		return known, nil
	}
	found.pkg.Name = d.nameFor(want.Key, found.manifest, direct)
	found.pkg.Dependencies = nil
	d.resolved[found.identity] = found
	return found, nil
}

// nameFor chooses the name a package is loaded under: its key for a dependency
// of the project, so that messages name it as the project does, else one that
// no other package has.
func (d *dependencyInstaller) nameFor(key string, manifest *driver.Manifest, direct bool) string {
	if direct {
		return key
	}
	candidates := []string{key}
	if manifest != nil {
		candidates = append(candidates, sanitizeName(manifest.Name))
	}
	for i := 2; i <= len(d.names)+2; i++ {
		candidates = append(candidates, fmt.Sprintf("%s_%d", key, i))
	}
	for _, name := range candidates {
		if name != "" && !d.names[name] {
			d.names[name] = true
			return name
		}
	}
	return key // not reached: there are more candidates than names
}

func (d *dependencyInstaller) find(key string, spec *driver.DependencySpec, parent *resolvedPackage) (*resolvedPackage, error) {
	switch {
	case spec.Path != "":
		return d.findPath(key, spec.Path, parent)
	case spec.Git != "":
		return d.findGit(key, spec)
	case spec.Version != "":
		return d.findRegistry(key, spec)
	}
	return nil, fmt.Errorf("dependency %q: unsupported descriptor", key)
}

func (d *dependencyInstaller) findPath(key, path string, parent *resolvedPackage) (*resolvedPackage, error) {
	dir := filepath.FromSlash(path)
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(parent.root, dir)
	}
	found, err := d.openDirectory(key, dir)
	if err != nil {
		return nil, err
	}
	found.local = parent.local
	switch {
	case filepath.IsAbs(filepath.FromSlash(path)):
		found.pkg.Source = "path:" + filepath.ToSlash(dir)
	case parent.local:
		relative, err := filepath.Rel(d.manifestRoot, dir)
		if err != nil {
			relative = dir
		}
		found.pkg.Source = "path:" + filepath.ToSlash(relative)
	default:
		relative, err := filepath.Rel(parent.root, dir)
		if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
			return nil, fmt.Errorf("dependency %q of %s: %s is outside of its package, which comes from elsewhere", key, parent.pkg.Name, path)
		}
		found.pkg.Source = "in:" + parent.pkg.Name + "/" + filepath.ToSlash(relative)
	}
	d.logf("linked %s %s (%s)", key, found.pkg.Version, d.displayPath(dir))
	return found, nil
}

// openDirectory reads a dependency that is a directory at hand.
func (d *dependencyInstaller) openDirectory(key, dir string) (*resolvedPackage, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("dependency %q: %w", key, err)
	}
	info, err := os.Stat(dir)
	if err != nil {
		return nil, fmt.Errorf("dependency %q: %w", key, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("dependency %q: %s is not a directory", key, dir)
	}
	manifestPath := filepath.Join(dir, "package.yml")
	manifest, err := driver.LoadManifest(manifestPath)
	if err != nil {
		return nil, fmt.Errorf("dependency %q: load manifest %s: %w", key, manifestPath, err)
	}
	version := strings.TrimSpace(manifest.Version)
	if version == "" {
		version = "0.0.0-dev"
	}
	identity := dir
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		identity = real
	}
	return &resolvedPackage{
		pkg:      &driver.LockedPackage{Version: version},
		manifest: manifest,
		root:     dir,
		identity: "path:" + identity,
	}, nil
}

func (d *dependencyInstaller) findRegistry(key string, spec *driver.DependencySpec) (*resolvedPackage, error) {
	if d.registry == nullRegistryFetcher {
		return nil, fmt.Errorf("dependency %q: registry support unavailable", key)
	}
	registry := spec.Registry
	if registry == "" {
		registry = "default"
	}
	pkg, dir, err := d.registry.Fetch(registry, key, strings.TrimSpace(spec.Version))
	if err != nil {
		return nil, err
	}
	d.logf("downloaded %s %s from registry %s", pkg.Name, pkg.Version, registry)
	found := &resolvedPackage{pkg: pkg, root: dir, identity: "registry:" + registry + "/" + pkg.Name}
	manifestPath := filepath.Join(dir, "package.yml")
	found.manifest, err = driver.LoadManifest(manifestPath)
	if errors.Is(err, os.ErrNotExist) {
		return found, nil
	}
	if err != nil {
		return nil, fmt.Errorf("dependency %q: load manifest %s: %w", key, manifestPath, err)
	}
	cached := filepath.Join(d.cacheDir, "pkg", "src", pkg.Name, pkg.Version, "package.yml")
	if err := copyFile(manifestPath, cached); err != nil {
		return nil, fmt.Errorf("dependency %q: cache manifest %s: %w", key, cached, err)
	}
	return found, nil
}

func (d *dependencyInstaller) findGit(key string, spec *driver.DependencySpec) (*resolvedPackage, error) {
	identity := "git:" + normalizeGitURL(spec.Git)
	before := d.lockedGit(spec)
	if dir, ok := d.globalOverrides[normalizeGitURL(spec.Git)]; ok {
		d.logf("using override for %s (%s → %s)", key, spec.Git, dir)
		found, err := d.openDirectory(key, dir)
		if err != nil {
			return nil, err
		}
		// What was locked stays: the override concerns this machine only.
		if before != nil {
			found.pkg = &driver.LockedPackage{Version: before.Version, Source: before.Source, Checksum: before.Checksum}
		} else {
			found.pkg.Source = "override+" + spec.Git
		}
		found.identity = identity
		return found, nil
	}
	if d.git == nil {
		return nil, fmt.Errorf("dependency %q: git support unavailable", key)
	}
	pkg, dir, err := d.git.Fetch(spec, before)
	if err != nil {
		return nil, fmt.Errorf("dependency %q: %w", key, err)
	}
	d.logf("fetched git dependency %s (%s)", key, pkg.Version)
	found := &resolvedPackage{pkg: pkg, root: dir, identity: identity}
	manifestPath := filepath.Join(dir, "package.yml")
	found.manifest, err = driver.LoadManifest(manifestPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("dependency %q: load manifest %s: %w", key, manifestPath, err)
	}
	return found, nil
}

// lockedGit finds the locked package that still satisfies a requirement: the
// commit stays until `able deps update` drops the entry.
func (d *dependencyInstaller) lockedGit(spec *driver.DependencySpec) *driver.LockedPackage {
	for _, pkg := range d.locked.Packages {
		if pkg == nil {
			continue
		}
		if _, _, ok := moduleenv.GitSource(pkg); ok && moduleenv.Mismatch(spec, pkg, true) == "" {
			return pkg
		}
	}
	return nil
}

func (d *dependencyInstaller) displayPath(path string) string {
	if d.manifestRoot != "" {
		if rel, err := filepath.Rel(d.manifestRoot, path); err == nil && !strings.HasPrefix(rel, "..") {
			return rel
		}
	}
	return path
}

func lockedPackageEqual(a, b *driver.LockedPackage) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Name == b.Name && a.Version == b.Version && a.Source == b.Source && a.Checksum == b.Checksum && sameEdges(a.Dependencies, b.Dependencies)
}

func sameEdges(a, b []driver.LockedDependency) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func sanitizeName(name string) string {
	name = strings.TrimSpace(name)
	name = strings.ReplaceAll(name, "-", "_")
	return name
}
