package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"able/interpreter-go/internal/moduleenv"
	"able/interpreter-go/internal/releaseassets"
	"able/interpreter-go/pkg/driver"
)

const (
	defaultStdlibGitURL = moduleenv.DefaultStdlibGitURL
)

type resolvedPackage struct {
	pkg      *driver.LockedPackage
	manifest *driver.Manifest
	root     string
}

func buildExecutionSearchPaths(manifest *driver.Manifest, lock *driver.Lockfile) ([]driver.SearchPath, error) {
	return moduleenv.BuildExecutionSearchPaths(manifest, lock)
}
func resolvePackageSourcePath(source, manifestRoot, cacheDir string) (string, bool) {
	return moduleenv.ResolvePackageSourcePath(source, manifestRoot, cacheDir)
}

type dependencyInstaller struct {
	manifest        *driver.Manifest
	manifestRoot    string
	cacheDir        string
	logs            []string
	registry        *registryFetcher
	git             *gitFetcher
	resolved        map[string]*driver.LockedPackage
	aliases         map[string]string
	resolving       map[string]bool
	resolvingPkg    map[string]bool
	globalOverrides map[string]string
	locked          []*driver.LockedPackage // the lockfile before this run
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
		resolved:        make(map[string]*driver.LockedPackage),
		aliases:         make(map[string]string),
		resolving:       make(map[string]bool),
		resolvingPkg:    make(map[string]bool),
		globalOverrides: loadGlobalOverrides(),
	}
}

func (d *dependencyInstaller) Install(lock *driver.Lockfile) (bool, []string, error) {
	if d.manifest == nil {
		return false, d.logs, nil
	}

	d.locked = lock.Packages
	d.resolved = make(map[string]*driver.LockedPackage)
	d.aliases = make(map[string]string)
	d.resolving = make(map[string]bool)
	d.resolvingPkg = make(map[string]bool)

	hasStdlibDep := false
	hasKernelDep := false
	names := make([]string, 0, len(d.manifest.Dependencies))
	for name := range d.manifest.Dependencies {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		spec := d.manifest.Dependencies[name]
		if spec == nil {
			return false, d.logs, fmt.Errorf("dependency %q has no descriptor", name)
		}
		if sanitizeName(name) == "able" {
			hasStdlibDep = true
		}
		if sanitizeName(name) == "kernel" {
			hasKernelDep = true
		}
		if err := d.installDependency(name, cloneDependencySpec(spec)); err != nil {
			return false, d.logs, err
		}
	}

	if !hasStdlibDep {
		if err := d.installDependency("able", &driver.DependencySpec{}); err != nil {
			return false, d.logs, fmt.Errorf("resolve stdlib: %w", err)
		}
	}

	if !hasKernelDep {
		if err := d.installDependency("kernel", &driver.DependencySpec{}); err != nil {
			return false, d.logs, fmt.Errorf("resolve kernel: %w", err)
		}
	}

	desired := make([]*driver.LockedPackage, 0, len(d.resolved))
	for _, pkg := range d.resolved {
		if pkg == nil {
			continue
		}
		desired = append(desired, pkg)
	}
	sort.SliceStable(desired, func(i, j int) bool {
		if desired[i].Name == desired[j].Name {
			return desired[i].Version < desired[j].Version
		}
		return desired[i].Name < desired[j].Name
	})

	existing := make(map[string]*driver.LockedPackage, len(lock.Packages))
	for _, pkg := range lock.Packages {
		if pkg == nil {
			continue
		}
		existing[pkg.Name] = pkg
	}

	changed := len(desired) != len(existing)
	for _, pkg := range desired {
		if current, ok := existing[pkg.Name]; ok {
			if !lockedPackageEqual(current, pkg) {
				changed = true
			}
		} else {
			changed = true
		}
	}

	lock.Packages = desired
	return changed, d.logs, nil
}

func (d *dependencyInstaller) installDependency(name string, spec *driver.DependencySpec) error {
	if spec == nil {
		return fmt.Errorf("dependency %q has no descriptor", name)
	}
	alias := sanitizeName(name)
	if canonical, ok := d.aliases[alias]; ok {
		if _, exists := d.resolved[canonical]; exists {
			return nil
		}
		if d.resolvingPkg[canonical] {
			return fmt.Errorf("dependency cycle detected at %s", canonical)
		}
	}
	if d.resolving[alias] {
		return fmt.Errorf("dependency cycle detected at %s", alias)
	}
	d.resolving[alias] = true
	defer delete(d.resolving, alias)

	resolvedPkg, err := d.resolveDependency(name, spec)
	if err != nil {
		return err
	}
	if resolvedPkg == nil || resolvedPkg.pkg == nil {
		return nil
	}

	pkg := resolvedPkg.pkg
	canonical := pkg.Name
	if canonical == "" {
		canonical = alias
	}

	if d.resolvingPkg[canonical] {
		return fmt.Errorf("dependency cycle detected at %s", canonical)
	}
	d.resolvingPkg[canonical] = true
	defer delete(d.resolvingPkg, canonical)

	d.aliases[alias] = canonical
	if _, exists := d.resolved[canonical]; exists {
		return nil
	}

	pkg.Dependencies = nil

	if resolvedPkg.manifest != nil && len(resolvedPkg.manifest.Dependencies) > 0 {
		childNames := make([]string, 0, len(resolvedPkg.manifest.Dependencies))
		for childName, childSpec := range resolvedPkg.manifest.Dependencies {
			if childSpec == nil {
				return fmt.Errorf("dependency %s lists %s without descriptor", pkg.Name, childName)
			}
			if childSpec.Optional {
				continue
			}
			childNames = append(childNames, childName)
		}
		sort.Strings(childNames)
		seen := make(map[string]struct{}, len(childNames))
		for _, childName := range childNames {
			childSpec := cloneDependencySpec(resolvedPkg.manifest.Dependencies[childName])
			if childSpec == nil {
				return fmt.Errorf("dependency %s lists %s without descriptor", pkg.Name, childName)
			}
			if childSpec.Path != "" && !filepath.IsAbs(childSpec.Path) {
				base := resolvedPkg.root
				if base == "" {
					base = d.manifestRoot
				}
				if base != "" {
					childSpec.Path = filepath.Clean(filepath.Join(base, childSpec.Path))
				}
			}
			if err := d.installDependency(childName, childSpec); err != nil {
				return err
			}
			childAlias := sanitizeName(childName)
			canonicalChild := d.aliases[childAlias]
			if canonicalChild == "" {
				canonicalChild = childAlias
			}
			childPkg, ok := d.resolved[canonicalChild]
			if !ok {
				return fmt.Errorf("resolved child package %s missing from cache", childName)
			}
			if _, dup := seen[childPkg.Name]; dup {
				continue
			}
			seen[childPkg.Name] = struct{}{}
			pkg.Dependencies = append(pkg.Dependencies, driver.LockedDependency{
				Name:    childPkg.Name,
				Version: childPkg.Version,
			})
		}
		sort.SliceStable(pkg.Dependencies, func(i, j int) bool {
			if pkg.Dependencies[i].Name == pkg.Dependencies[j].Name {
				return pkg.Dependencies[i].Version < pkg.Dependencies[j].Version
			}
			return pkg.Dependencies[i].Name < pkg.Dependencies[j].Name
		})
	}

	d.resolved[canonical] = pkg
	return nil
}

func (d *dependencyInstaller) resolveDependency(name string, spec *driver.DependencySpec) (*resolvedPackage, error) {
	if spec.Path != "" {
		return d.resolvePathDependency(name, spec)
	}
	if sanitizeName(name) == "able" {
		return d.resolveStdlibDependency(spec)
	}
	if sanitizeName(name) == "kernel" {
		return d.resolveKernelDependency(spec)
	}
	if spec.Git != "" {
		return d.resolveGitDependency(name, spec)
	}
	if spec.Version != "" {
		return d.resolveRegistryDependency(name, spec)
	}
	return nil, fmt.Errorf("dependency %q: unsupported descriptor", name)
}

func (d *dependencyInstaller) resolvePathDependency(name string, spec *driver.DependencySpec) (*resolvedPackage, error) {
	pathSpec := spec.Path
	if !filepath.IsAbs(pathSpec) {
		pathSpec = filepath.Join(d.manifestRoot, pathSpec)
	}
	abs, err := filepath.Abs(pathSpec)
	if err != nil {
		return nil, fmt.Errorf("dependency %q: resolve path %q: %w", name, spec.Path, err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return nil, fmt.Errorf("dependency %q: stat %s: %w", name, abs, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("dependency %q: expected directory at %s", name, abs)
	}

	manifestPath := filepath.Join(abs, "package.yml")
	depManifest, err := driver.LoadManifest(manifestPath)
	if err != nil {
		return nil, fmt.Errorf("dependency %q: load manifest %s: %w", name, manifestPath, err)
	}

	version := strings.TrimSpace(depManifest.Version)
	if version == "" {
		version = "0.0.0-dev"
	}
	pkgName := depManifest.Name
	if pkgName == "" {
		pkgName = sanitizeName(name)
	}

	d.logs = append(d.logs, fmt.Sprintf("linked %s %s (%s)", pkgName, version, d.displayPath(abs)))

	lock := &driver.LockedPackage{
		Name:     pkgName,
		Version:  version,
		Source:   fmt.Sprintf("path:%s", abs),
		Checksum: "",
	}

	return &resolvedPackage{
		pkg:      lock,
		manifest: depManifest,
		root:     abs,
	}, nil
}

// resolveStdlibDependency follows spec 13.6.3: the global override, the one
// stdlib the environment names, then the installed one, which is fetched when
// absent. Stdlib checkouts elsewhere, for example in a directory above the
// project, are not considered.
func (d *dependencyInstaller) resolveStdlibDependency(spec *driver.DependencySpec) (*resolvedPackage, error) {
	constraint := ""
	if spec != nil {
		if spec.Git != "" {
			return d.resolveGitDependency("able", spec)
		}
		constraint = strings.TrimSpace(spec.Version)
	}
	// Check if the default stdlib URL has a global override.
	if overridePath, ok := d.globalOverrides[normalizeGitURL(defaultStdlibGitURL)]; ok {
		d.logs = append(d.logs, fmt.Sprintf("using override for stdlib (%s)", overridePath))
		return d.resolvePathDependency("able", &driver.DependencySpec{Path: overridePath})
	}

	src, err := moduleenv.EnvironmentStdlib()
	if err != nil {
		return nil, err
	}
	if src != "" {
		resolved, err := d.lockStdlibSource(src, "from the environment")
		if err == nil && constraint != "" && !driver.VersionSatisfies(constraint, resolved.pkg.Version) {
			return nil, fmt.Errorf("stdlib %s at %s, named by ABLE_MODULE_PATHS, ABLE_PATH or ABLE_STDLIB_ROOT, does not satisfy version %s", resolved.pkg.Version, src, constraint)
		}
		return resolved, err
	}
	if constraint == "" {
		constraint = defaultStdlibVersion
	}

	if releaseassets.Available() && driver.VersionSatisfies(constraint, defaultStdlibVersion) {
		source, err := moduleenv.BundledStdlib()
		if err != nil {
			return nil, err
		}
		d.logs = append(d.logs, fmt.Sprintf("using bundled stdlib %s", defaultStdlibVersion))
		return d.resolvePathDependency("able", &driver.DependencySpec{Path: filepath.Dir(source)})
	}

	// Try the installed versions in $ABLE_HOME.
	installed := filepath.Join(d.cacheDir, "pkg", "src", "able")
	var versions []string
	if entries, err := os.ReadDir(installed); err == nil {
		for _, entry := range entries {
			if _, err := os.Stat(filepath.Join(installed, entry.Name(), "package.yml")); err == nil {
				versions = append(versions, entry.Name())
			}
		}
	}
	if best := driver.BestVersion(constraint, versions); best != "" {
		src, err := driver.CanonicalizeStdlibCandidateRoot(filepath.Join(installed, best))
		if err != nil {
			return nil, err
		}
		return d.lockStdlibSource(src, "cached")
	}

	// Download from default source via git.
	resolved, err := d.resolveGitDependency("able", &driver.DependencySpec{Git: defaultStdlibGitURL, Version: constraint})
	if err != nil {
		return nil, stdlibNotFound(constraint, versions, err)
	}
	d.logs = append(d.logs, fmt.Sprintf("fetched stdlib %s from git (%s)", resolved.pkg.Version, defaultStdlibGitURL))
	return resolved, nil
}

func stdlibNotFound(constraint string, installed []string, fetching error) error {
	if len(installed) == 0 {
		return fmt.Errorf("no stdlib is installed, and fetching version %s failed: %w", constraint, fetching)
	}
	return fmt.Errorf("stdlib %s, which the project asks for, is not installed (installed: %s), and fetching it failed: %w", constraint, strings.Join(installed, ", "), fetching)
}

// lockStdlibSource describes the stdlib whose sources are in src.
func (d *dependencyInstaller) lockStdlibSource(src, origin string) (*resolvedPackage, error) {
	root, manifestPath := ascendToManifest(src)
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
	d.logs = append(d.logs, fmt.Sprintf("using stdlib %s (%s, %s)", version, d.displayPath(src), origin))
	return &resolvedPackage{
		pkg:      &driver.LockedPackage{Name: "able", Version: version, Source: fmt.Sprintf("path:%s", src)},
		manifest: manifest,
		root:     root,
	}, nil
}

func (d *dependencyInstaller) resolveKernelDependency(spec *driver.DependencySpec) (*resolvedPackage, error) {
	paths := toolKernelPaths()
	for _, candidate := range paths {
		root, manifestPath := ascendToManifest(candidate)
		if manifestPath == "" {
			continue
		}
		kernelManifest, err := driver.LoadManifest(manifestPath)
		if err != nil {
			continue
		}
		pkgName := sanitizeName(kernelManifest.Name)
		if pkgName == "" {
			pkgName = "kernel"
		}
		if pkgName != "kernel" {
			continue
		}
		version := strings.TrimSpace(kernelManifest.Version)
		if version == "" {
			version = "0.0.0"
		}
		if spec.Version != "" && !driver.VersionSatisfies(spec.Version, version) {
			continue
		}
		src := candidate
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			// already src directory
		} else {
			src = filepath.Join(root, "src")
		}
		d.logs = append(d.logs, fmt.Sprintf("using kernel %s (%s)", version, d.displayPath(src)))
		lock := &driver.LockedPackage{
			Name:    "kernel",
			Version: version,
			Source:  fmt.Sprintf("path:%s", src),
		}
		return &resolvedPackage{
			pkg:      lock,
			manifest: kernelManifest,
			root:     root,
		}, nil
	}
	// Fall back to embedded kernel.
	kernelSrc, err := ensureEmbeddedKernel()
	if err != nil {
		return nil, fmt.Errorf("kernel dependency requested but no kernel distribution found (embedded fallback: %w)", err)
	}
	kernelRoot := filepath.Dir(kernelSrc)
	manifestPath := filepath.Join(kernelRoot, "package.yml")
	kernelManifest, err := driver.LoadManifest(manifestPath)
	if err != nil {
		return nil, fmt.Errorf("kernel embedded manifest: %w", err)
	}
	version := strings.TrimSpace(kernelManifest.Version)
	if version == "" {
		version = "0.0.0"
	}
	d.logs = append(d.logs, fmt.Sprintf("using kernel %s (embedded)", version))
	lock := &driver.LockedPackage{
		Name:    "kernel",
		Version: version,
		Source:  fmt.Sprintf("path:%s", kernelSrc),
	}
	return &resolvedPackage{
		pkg:      lock,
		manifest: kernelManifest,
		root:     kernelRoot,
	}, nil
}

func (d *dependencyInstaller) resolveRegistryDependency(name string, spec *driver.DependencySpec) (*resolvedPackage, error) {
	if d.registry == nullRegistryFetcher {
		return nil, fmt.Errorf("dependency %q: registry support unavailable", name)
	}
	regName := spec.Registry
	if regName == "" {
		regName = "default"
	}
	version := strings.TrimSpace(spec.Version)
	if version == "" {
		return nil, fmt.Errorf("dependency %q: registry dependencies must specify a version", name)
	}

	pkg, packageDir, err := d.registry.Fetch(regName, name, version)
	if err != nil {
		return nil, err
	}

	d.logs = append(d.logs, fmt.Sprintf("downloaded %s %s from registry %s", pkg.Name, pkg.Version, regName))

	manifestPath := filepath.Join(packageDir, "package.yml")
	var manifest *driver.Manifest
	if data, err := driver.LoadManifest(manifestPath); err == nil {
		manifest = data
		cachePkgDir := filepath.Join(d.cacheDir, "pkg", "src", pkg.Name, sanitizePathSegment(pkg.Version))
		cacheManifest := filepath.Join(cachePkgDir, "package.yml")
		if err := copyFile(manifestPath, cacheManifest); err != nil {
			return nil, fmt.Errorf("dependency %q: cache manifest %s: %w", name, cacheManifest, err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("dependency %q: load manifest %s: %w", name, manifestPath, err)
	}

	return &resolvedPackage{
		pkg:      pkg,
		manifest: manifest,
		root:     packageDir,
	}, nil
}

func (d *dependencyInstaller) resolveGitDependency(name string, spec *driver.DependencySpec) (*resolvedPackage, error) {
	if spec.Git != "" {
		if overridePath, ok := d.globalOverrides[normalizeGitURL(spec.Git)]; ok {
			d.logs = append(d.logs, fmt.Sprintf("using override for %s (%s → %s)", name, spec.Git, overridePath))
			return d.resolvePathDependency(name, &driver.DependencySpec{Path: overridePath})
		}
	}
	if d.git == nil {
		return nil, fmt.Errorf("dependency %q: git support unavailable", name)
	}
	result, _, err := d.git.Fetch(name, d.pinnedGitSpec(spec))
	if err != nil {
		return nil, fmt.Errorf("dependency %q: %w", name, err)
	}
	d.logs = append(d.logs, fmt.Sprintf("fetched git dependency %s (%s)", result.Name, result.Version))
	rootDir := filepath.Join(d.git.cacheDir, "pkg", "src", sanitizeName(name), sanitizePathSegment(result.Version))
	manifestPath := filepath.Join(rootDir, "package.yml")
	var manifest *driver.Manifest
	if data, err := driver.LoadManifest(manifestPath); err == nil {
		manifest = data
		if manifest.Name != "" && sanitizeName(manifest.Name) != result.Name {
			// The lockfile finds a package by its own name, which may differ
			// from the name of the dependency entry.
			result.Name = sanitizeName(manifest.Name)
			named := filepath.Join(d.git.cacheDir, "pkg", "src", result.Name, sanitizePathSegment(result.Version))
			if err := copyOrSyncDir(rootDir, named); err != nil {
				return nil, fmt.Errorf("dependency %q: cache %s: %w", name, named, err)
			}
			rootDir = named
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("dependency %q: load manifest %s: %w", name, manifestPath, err)
	}
	return &resolvedPackage{
		pkg:      result,
		manifest: manifest,
		root:     rootDir,
	}, nil
}

// pinnedGitSpec keeps the tag the lockfile chose for a version constraint while
// it still satisfies it; `able deps update` drops that entry first.
func (d *dependencyInstaller) pinnedGitSpec(spec *driver.DependencySpec) *driver.DependencySpec {
	if spec.Version == "" || spec.Rev+spec.Tag+spec.Branch != "" {
		return spec
	}
	for _, pkg := range d.locked {
		if pkg == nil || !strings.HasPrefix(pkg.Source, "git+"+spec.Git+"@") {
			continue
		}
		if tag, _, _ := strings.Cut(pkg.Version, "@"); driver.VersionSatisfies(spec.Version, tag) {
			return &driver.DependencySpec{Git: spec.Git, Tag: tag}
		}
	}
	return spec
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
	if a.Name != b.Name || a.Version != b.Version || a.Source != b.Source || a.Checksum != b.Checksum {
		return false
	}
	if len(a.Dependencies) != len(b.Dependencies) {
		return false
	}
	for i := range a.Dependencies {
		if a.Dependencies[i].Name != b.Dependencies[i].Name || a.Dependencies[i].Version != b.Dependencies[i].Version {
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

func cloneDependencySpec(spec *driver.DependencySpec) *driver.DependencySpec {
	if spec == nil {
		return nil
	}
	clone := *spec
	if len(spec.Features) > 0 {
		clone.Features = append([]string{}, spec.Features...)
	}
	return &clone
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
			break
		}
		dir = parent
	}
	return "", ""
}
