package moduleenv

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"able/interpreter-go/pkg/driver"
)

// ReadLockfile reads the project's package.lock; nil when there is none.
func ReadLockfile(manifest *driver.Manifest) (*driver.Lockfile, error) {
	path := filepath.Join(filepath.Dir(manifest.Path), "package.lock")
	lock, err := driver.LoadLockfile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read lockfile %s: %w", path, err)
	}
	return lock, nil
}

// LockProblem says why a lockfile does not give the project what package.yml
// asks for ("" when it does, spec 13.3). Versions that are newer or older than
// the newest one are no problem as long as they satisfy every constraint.
func LockProblem(manifest *driver.Manifest, lock *driver.Lockfile) (string, error) {
	if lock == nil {
		if ManifestHasDependencies(manifest) {
			return "there was none", nil
		}
		return "", nil
	}
	if lock.Obsolete {
		return "an earlier version of able wrote it", nil
	}
	if lock.Root != sanitizeName(manifest.Name) {
		return fmt.Sprintf("it is for project %s", lock.Root), nil
	}
	places, err := NewLockedPlaces(manifest, lock)
	if err != nil {
		return "", err
	}
	check := lockCheck{lock: lock, places: places, seen: map[string]bool{}}
	return check.project(manifest, filepath.Dir(manifest.Path), lock.Dependencies, true)
}

// MissingPackages lists the locked packages that are not on this machine.
func MissingPackages(manifest *driver.Manifest, lock *driver.Lockfile) ([]*driver.LockedPackage, error) {
	if lock == nil {
		return nil, nil
	}
	places, err := NewLockedPlaces(manifest, lock)
	if err != nil {
		return nil, err
	}
	var missing []*driver.LockedPackage
	for _, pkg := range lock.Packages {
		dir, err := places.Directory(pkg)
		if err != nil {
			return nil, err
		}
		if _, err := os.Stat(dir); err != nil {
			missing = append(missing, pkg)
		}
	}
	return missing, nil
}

type lockCheck struct {
	lock   *driver.Lockfile
	places *LockedPlaces
	seen   map[string]bool
}

// Requirement is a dependency that is looked up in the lockfile.
type Requirement struct {
	Key  string
	Spec *driver.DependencySpec
	Dev  bool
}

// Requirements lists the dependencies of a project in the order of their
// keys; the tests' own ones only for the project at hand, whose tests can run.
// The standard library and the kernel are left out unless the project names a
// place for them: they are not locked.
func Requirements(manifest *driver.Manifest, project bool) []Requirement {
	byKey := map[string]Requirement{}
	add := func(specs map[string]*driver.DependencySpec, dev bool) {
		for written, spec := range specs {
			key := sanitizeName(written)
			if _, known := byKey[key]; known || spec == nil || spec.Optional && !project {
				continue
			}
			if (key == "able" || key == "kernel") && (!project || spec.Path == "" && spec.Git == "") {
				continue
			}
			byKey[key] = Requirement{Key: key, Spec: spec, Dev: dev}
		}
	}
	add(manifest.Dependencies, false)
	if project {
		add(manifest.DevDependencies, true)
	}
	requirements := make([]Requirement, 0, len(byKey))
	for _, key := range slices.Sorted(maps.Keys(byKey)) {
		requirements = append(requirements, byKey[key])
	}
	return requirements
}

func (c *lockCheck) project(manifest *driver.Manifest, dir string, edges []driver.LockedDependency, root bool) (string, error) {
	whose := "package.yml"
	if !root {
		whose = "the package.yml of " + manifest.Name
	}
	locked := map[string]driver.LockedDependency{}
	for _, edge := range edges {
		locked[edge.Key] = edge
	}
	for _, want := range Requirements(manifest, root) {
		edge, ok := locked[want.Key]
		delete(locked, want.Key)
		pkg := c.lock.Package(edge.Name)
		if !ok || pkg == nil {
			return fmt.Sprintf("%s has the new dependency %s", whose, want.Key), nil
		}
		if edge.Dev != want.Dev {
			return fmt.Sprintf("%s lists %s in another place now", whose, want.Key), nil
		}
		found, err := c.places.Directory(pkg)
		if err != nil {
			return fmt.Sprintf("the source of %s is not known here", want.Key), nil
		}
		if problem := wantedPlace(want.Spec, dir, found); problem != "" {
			return fmt.Sprintf("%s asks for %s %s", whose, want.Key, problem), nil
		}
		if problem := Mismatch(want.Spec, pkg, root); problem != "" {
			return fmt.Sprintf("%s asks for %s %s", whose, want.Key, problem), nil
		}
		// What is published does not change; a directory at hand does.
		if c.seen[pkg.Name] || !strings.HasPrefix(pkg.Source, sourcePath) && !strings.HasPrefix(pkg.Source, sourceOverride) && !c.places.Overridden(pkg) {
			continue
		}
		c.seen[pkg.Name] = true
		child, err := driver.LoadManifest(filepath.Join(found, "package.yml"))
		if err != nil {
			return "", fmt.Errorf("dependency %s: %w", want.Key, err)
		}
		if problem, err := c.project(child, found, pkg.Dependencies, false); problem != "" || err != nil {
			return problem, err
		}
	}
	for _, key := range slices.Sorted(maps.Keys(locked)) {
		return fmt.Sprintf("%s no longer has the dependency %s", whose, key), nil
	}
	return "", nil
}

// wantedPlace says where a requirement by path asks for the package when that
// is not where it was found.
func wantedPlace(spec *driver.DependencySpec, dir, found string) string {
	if spec.Path == "" {
		return ""
	}
	wanted := filepath.FromSlash(spec.Path)
	if !filepath.IsAbs(wanted) {
		wanted = filepath.Join(dir, wanted)
	}
	if filepath.Clean(wanted) != filepath.Clean(found) {
		return "in " + spec.Path
	}
	return ""
}

// Mismatch says what a requirement by version or repository asks for that the
// locked package is not. The project at hand also chooses the tag, branch or
// commit; its dependencies have to take the same one.
func Mismatch(spec *driver.DependencySpec, pkg *driver.LockedPackage, project bool) string {
	if spec.Path != "" {
		return ""
	}
	if spec.Git != "" {
		return gitMismatch(spec, pkg, project)
	}
	registry := spec.Registry
	if registry == "" {
		registry = "default"
	}
	if !strings.HasPrefix(pkg.Source, sourceRegistry+registry+"/") {
		return "from registry " + registry
	}
	if !driver.VersionSatisfies(spec.Version, pkg.Version) {
		return spec.Version + ", and " + pkg.Version + " was locked"
	}
	return ""
}

func gitMismatch(spec *driver.DependencySpec, pkg *driver.LockedPackage, project bool) string {
	url, _, ok := GitSource(pkg)
	if !ok {
		overridden, isOverride := strings.CutPrefix(pkg.Source, sourceOverride)
		if isOverride && NormalizeGitURL(overridden) == NormalizeGitURL(spec.Git) {
			return ""
		}
	}
	if NormalizeGitURL(url) != NormalizeGitURL(spec.Git) {
		return "from " + spec.Git
	}
	locked := LockedDescriptor(pkg)
	if spec.Rev+spec.Tag+spec.Branch == "" {
		if !driver.VersionSatisfies(spec.Version, locked) {
			return spec.Version + ", and " + locked + " was locked"
		}
		return ""
	}
	if !project {
		return ""
	}
	for _, wanted := range []struct{ kind, name string }{{"commit ", spec.Rev}, {"tag ", spec.Tag}, {"branch ", spec.Branch}} {
		if wanted.name = strings.TrimSpace(wanted.name); wanted.name != "" {
			if wanted.name != locked {
				return "at " + wanted.kind + wanted.name + ", and " + locked + " was locked"
			}
			return ""
		}
	}
	return ""
}

// LockedDescriptor is the tag, branch or commit that a package from a git
// repository was asked for by.
func LockedDescriptor(pkg *driver.LockedPackage) string {
	_, commit, _ := GitSource(pkg)
	return strings.TrimSuffix(pkg.Version, "@"+commit)
}
