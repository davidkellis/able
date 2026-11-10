package moduleenv

import (
	"path/filepath"
	"strings"

	"able/interpreter-go/pkg/driver"
)

func sanitizeName(name string) string { return strings.ReplaceAll(strings.TrimSpace(name), "-", "_") }
func BuildExecutionSearchPaths(manifest *driver.Manifest, lock *driver.Lockfile) ([]driver.SearchPath, error) {
	var extras []driver.SearchPath
	var manifestRoot string
	if manifest != nil {
		manifestRoot = filepath.Dir(manifest.Path)
		extras = append(extras, driver.SearchPath{
			Path:         manifestRoot,
			Kind:         driver.RootUser,
			StdlibSource: driver.StdlibSourceWorkspace,
		})
	}
	if lock == nil || len(lock.Packages) == 0 {
		return extras, nil
	}

	cacheDir, err := ResolveAbleHome()
	if err != nil {
		return nil, err
	}

	for _, pkg := range lock.Packages {
		if pkg == nil {
			continue
		}
		kind := driver.RootUser
		stdlibSource := driver.StdlibSourceUnknown
		name := sanitizeName(pkg.Name)
		if name == "able" || name == "kernel" {
			kind = driver.RootStdlib
			if name == "able" {
				stdlibSource = driver.StdlibSourceLockfile
			}
		}
		if sourceSpec := strings.TrimSpace(pkg.Source); sourceSpec != "" {
			if resolved, ok := ResolvePackageSourcePath(sourceSpec, manifestRoot, cacheDir); ok {
				extras = append(extras, driver.SearchPath{
					Path:         resolved,
					Kind:         kind,
					StdlibSource: stdlibSource,
				})
				continue
			}
		}
		if pkg.Name == "" || pkg.Version == "" {
			continue
		}
		extras = append(extras, driver.SearchPath{
			Path:         filepath.Join(cacheDir, "pkg", "src", pkg.Name, SanitizePathSegment(pkg.Version)),
			Kind:         kind,
			StdlibSource: stdlibSource,
		})
	}
	return extras, nil
}

func ResolvePackageSourcePath(source, manifestRoot, cacheDir string) (string, bool) {
	if strings.HasPrefix(source, "path:") {
		pathSpec := strings.TrimSpace(strings.TrimPrefix(source, "path:"))
		if pathSpec == "" {
			return "", false
		}
		if filepath.IsAbs(pathSpec) {
			return filepath.Clean(pathSpec), true
		}
		base := manifestRoot
		if base == "" {
			base = cacheDir
		}
		return filepath.Join(base, filepath.FromSlash(pathSpec)), true
	}
	if strings.HasPrefix(source, "registry:") {
		pathSpec := strings.TrimSpace(strings.TrimPrefix(source, "registry:"))
		if pathSpec == "" {
			return "", false
		}
		parts := strings.Split(pathSpec, "/")
		if len(parts) >= 2 {
			name := parts[len(parts)-2]
			version := parts[len(parts)-1]
			return filepath.Join(cacheDir, "pkg", "src", filepath.FromSlash(name), filepath.FromSlash(version)), true
		}
		return filepath.Join(cacheDir, "pkg", "src", filepath.FromSlash(pathSpec)), true
	}
	if strings.HasPrefix(source, "git:") {
		pathSpec := strings.TrimSpace(strings.TrimPrefix(source, "git:"))
		if pathSpec == "" {
			return "", false
		}
		return filepath.Join(cacheDir, "pkg", "src", filepath.FromSlash(pathSpec)), true
	}
	return "", false
}
