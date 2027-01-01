package moduleenv

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"able/interpreter-go/pkg/driver"
)

// The source of a locked package says where it is without naming a place on
// this machine:
//
//	path:../money            a directory relative to package.lock
//	git+URL@COMMIT           a checkout in the package cache
//	registry:REG/NAME/VERSION
//	override+URL             the directory that `able override` names for URL
//	in:PARENT/lib/money      a directory inside another locked package
const (
	sourcePath     = "path:"
	sourceRegistry = "registry:"
	sourceGit      = "git+"
	sourceOverride = "override+"
	sourceInside   = "in:"
)

func sanitizeName(name string) string { return strings.ReplaceAll(strings.TrimSpace(name), "-", "_") }

// BuildExecutionSearchPaths returns the project's own root and those of its
// locked dependencies, each with the names that its imports use.
func BuildExecutionSearchPaths(manifest *driver.Manifest, lock *driver.Lockfile) ([]driver.SearchPath, error) {
	var paths []driver.SearchPath
	if manifest != nil {
		own := driver.SearchPath{
			Path:         filepath.Dir(manifest.Path),
			Kind:         driver.RootUser,
			StdlibSource: driver.StdlibSourceWorkspace,
			Project:      true,
		}
		if lock != nil {
			own.Imports = importedRoots(lock.Dependencies)
		}
		paths = append(paths, own)
		library, err := projectLibrary(manifest)
		if err != nil {
			return nil, err
		}
		if library != "" {
			paths = append(paths, driver.SearchPath{Path: library, Kind: driver.RootStdlib, StdlibSource: driver.StdlibSourceCache})
		}
	}
	if lock == nil {
		return paths, nil
	}
	places, err := NewLockedPlaces(manifest, lock)
	if err != nil {
		return nil, err
	}
	for _, pkg := range lock.Packages {
		if pkg == nil {
			continue
		}
		dir, err := places.Directory(pkg)
		if err != nil {
			return nil, err
		}
		if info, err := os.Stat(dir); err != nil || !info.IsDir() {
			return nil, fmt.Errorf("dependency %s %s is not installed (%s is missing); run `able deps install`", pkg.Name, pkg.Version, dir)
		}
		path := driver.SearchPath{Path: dir, Kind: driver.RootUser, Name: sanitizeName(pkg.Name), Imports: importedRoots(pkg.Dependencies), Project: true}
		if path.Name == "able" || path.Name == "kernel" {
			path = driver.SearchPath{Path: dir, Kind: driver.RootStdlib}
			if pkg.Name == "able" {
				path.StdlibSource = driver.StdlibSourceLockfile
			}
		}
		paths = append(paths, path)
	}
	return paths, nil
}

// importedRoots lists the dependencies whose import means something else than
// the package of that name, or that only tests may import.
func importedRoots(edges []driver.LockedDependency) map[string]driver.ImportedRoot {
	roots := map[string]driver.ImportedRoot{}
	for _, edge := range edges {
		if edge.Key != edge.Name || edge.Dev {
			roots[edge.Key] = driver.ImportedRoot{Name: edge.Name, TestsOnly: edge.Dev}
		}
	}
	if len(roots) == 0 {
		return nil
	}
	return roots
}

// SelectsLibrary reports search paths that already name the standard library
// of a project, so that none has to be looked for.
func SelectsLibrary(paths []driver.SearchPath) bool {
	for _, path := range paths {
		if path.Kind == driver.RootStdlib && (path.StdlibSource == driver.StdlibSourceLockfile || path.StdlibSource == driver.StdlibSourceCache) {
			return true
		}
	}
	return false
}

// LockedPlaces finds the directories of locked packages on this machine.
type LockedPlaces struct {
	root, home string
	lock       *driver.Lockfile
	overrides  map[string]string
}

func NewLockedPlaces(manifest *driver.Manifest, lock *driver.Lockfile) (*LockedPlaces, error) {
	home, err := ResolveAbleHome()
	if err != nil {
		return nil, err
	}
	places := &LockedPlaces{home: home, lock: lock, overrides: LoadGlobalOverrides()}
	switch {
	case manifest != nil:
		places.root = filepath.Dir(manifest.Path)
	case lock.Path != "":
		places.root = filepath.Dir(lock.Path)
	}
	return places, nil
}

// Directory returns where a locked package is, whether it exists or not.
func (p *LockedPlaces) Directory(pkg *driver.LockedPackage) (string, error) {
	return p.directory(pkg, 0)
}

func (p *LockedPlaces) directory(pkg *driver.LockedPackage, depth int) (string, error) {
	source := strings.TrimSpace(pkg.Source)
	cache := filepath.Join(p.home, "pkg", "src")
	if spec, ok := strings.CutPrefix(source, sourcePath); ok && spec != "" {
		if dir := filepath.FromSlash(spec); filepath.IsAbs(dir) {
			return filepath.Clean(dir), nil
		} else {
			return filepath.Join(p.root, dir), nil
		}
	}
	if url, ok := strings.CutPrefix(source, sourceOverride); ok {
		dir := p.overrides[NormalizeGitURL(url)]
		if dir == "" {
			return "", fmt.Errorf("package.lock takes %s from `able override`, and there is no override for %s; run `able deps install`", pkg.Name, url)
		}
		return dir, nil
	}
	if url, _, ok := GitSource(pkg); ok {
		if dir := p.overrides[NormalizeGitURL(url)]; dir != "" {
			return dir, nil
		}
		return filepath.Join(cache, GitCacheName(url), SanitizePathSegment(pkg.Version)), nil
	}
	if spec, ok := strings.CutPrefix(source, sourceRegistry); ok {
		parts := strings.Split(spec, "/")
		if len(parts) >= 2 {
			return filepath.Join(cache, parts[len(parts)-2], parts[len(parts)-1]), nil
		}
	}
	if spec, ok := strings.CutPrefix(source, sourceInside); ok {
		name, rest, _ := strings.Cut(spec, "/")
		parent := p.lock.Package(name)
		if parent != nil && depth < len(p.lock.Packages) {
			dir, err := p.directory(parent, depth+1)
			return filepath.Join(dir, filepath.FromSlash(rest)), err
		}
	}
	return "", fmt.Errorf("package.lock: cannot read the source %q of %s; run `able deps install`", pkg.Source, pkg.Name)
}

// Overridden reports a package that comes from a directory `able override`
// names.
func (p *LockedPlaces) Overridden(pkg *driver.LockedPackage) bool {
	url, _, ok := GitSource(pkg)
	if !ok {
		url, ok = strings.CutPrefix(pkg.Source, sourceOverride)
	}
	return ok && p.overrides[NormalizeGitURL(url)] != ""
}

// GitSource splits the source of a package that comes from a git repository.
func GitSource(pkg *driver.LockedPackage) (url, commit string, ok bool) {
	rest, ok := strings.CutPrefix(pkg.Source, sourceGit)
	at := strings.LastIndexByte(rest, '@')
	if !ok || at < 0 {
		return "", "", false
	}
	return rest[:at], rest[at+1:], true
}
