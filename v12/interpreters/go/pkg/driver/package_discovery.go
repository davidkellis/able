package driver

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

// PackageSource describes a package discovered beneath a source root.
// Files are absolute, sorted Able source paths.
type PackageSource struct {
	Name  string
	Files []string
}

// DiscoverPackages returns all packages visible in the supplied roots without
// parsing or evaluating their source. It uses the same package-name resolution
// as Loader, so callers can safely pass the returned names to LoadOptions.
func DiscoverPackages(searchPaths []SearchPath, includeTests bool) ([]PackageSource, error) {
	return discoverPackages(searchPaths, func(root rootInfo) (map[string][]string, error) {
		packages, _, err := indexSourceFiles(root.rootDir, root.rootName, root.kind, includeTests)
		return packages, err
	})
}

// DiscoverPackagesOf is DiscoverPackages for a caller interested in the given
// files: of a root without a package.yml, which can be any directory, it
// returns only the packages these files belong to.
func DiscoverPackagesOf(files []string, searchPaths []SearchPath, includeTests bool) ([]PackageSource, error) {
	return discoverPackages(searchPaths, func(root rootInfo) (map[string][]string, error) {
		if !isBareRoot(root) {
			packages, _, err := indexSourceFiles(root.rootDir, root.rootName, root.kind, includeTests)
			return packages, err
		}
		bare := &bareRoot{rootInfo: root, includeTests: includeTests}
		packages := map[string][]string{}
		for _, file := range files {
			if !containsPathPrefix(root.rootDir, filepath.Clean(file)) {
				continue
			}
			name, err := sourceFilePackage(root.rootDir, root.rootName, file, root.kind)
			if err != nil {
				return nil, err
			}
			if packages[name], err = bare.files(name); err != nil {
				return nil, err
			}
		}
		return packages, nil
	})
}

func discoverPackages(searchPaths []SearchPath, index func(rootInfo) (map[string][]string, error)) ([]PackageSource, error) {
	byName := make(map[string]PackageSource)
	seenRoots := make(map[string]RootKind)
	for _, searchPath := range searchPaths {
		if searchPath.Path == "" {
			continue
		}
		rootDir, rootName, err := discoverRootForPath(searchPath.Path)
		if err != nil {
			return nil, err
		}
		kind, _ := determineSearchRootMetadata(searchPath, rootDir, rootName)
		// Match loader root selection without publishing aliases for overlapping
		// user directories; repeated source roots do not redeclare packages.
		skip := false
		for previous, previousKind := range seenRoots {
			if previous == rootDir || pathsOverlap(previous, rootDir) && (kind != RootStdlib || previousKind == RootStdlib) {
				skip = true
				break
			}
		}
		if skip {
			continue
		}
		seenRoots[rootDir] = kind
		packages, err := index(rootInfo{rootDir: rootDir, rootName: rootName, kind: kind})
		if err != nil {
			return nil, err
		}
		for name, files := range packages {
			if existing, ok := byName[name]; ok {
				return nil, fmt.Errorf(
					"loader: package %s found in multiple roots (%s, %s)",
					name,
					filepath.Dir(existing.Files[0]),
					rootDir,
				)
			}
			byName[name] = PackageSource{
				Name:  name,
				Files: append([]string(nil), files...),
			}
		}
	}

	packages := make([]PackageSource, 0, len(byName))
	for _, source := range byName {
		packages = append(packages, source)
	}
	sort.Slice(packages, func(i, j int) bool { return packages[i].Name < packages[j].Name })
	return packages, nil
}

// FilePackage names the package of a source file whose header declares the
// given segments (none without a header), as the loader does.
func FilePackage(path string, declared ...string) (string, error) {
	root, name, err := (&Loader{}).discoverRoot(path)
	if err != nil {
		return "", err
	}
	segments, err := buildPackageSegments(root, name, path, declared)
	return strings.Join(segments, "."), err
}

// SourcePackage names the package of a source file, reading its header.
func SourcePackage(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	declared, err := scanPackageDeclaration(abs)
	if err != nil {
		return "", err
	}
	return FilePackage(abs, declared...)
}

// SourceRoot returns the root directory of the package tree a source file
// belongs to: that of the nearest package.yml, else the file's directory.
func SourceRoot(path string) (string, error) {
	root, _, err := (&Loader{}).discoverRoot(path)
	return root, err
}
