package moduleenv

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"able/interpreter-go/internal/releaseassets"
	"able/interpreter-go/pkg/driver"
)

const DefaultStdlibVersion = "0.1.0"
const DefaultStdlibGitURL = "https://github.com/davidkellis/able-stdlib.git"

type SearchPathOptions struct {
	SkipStdlibDiscovery bool
	EnsureStdlib        func() (string, error)
}

func (opts SearchPathOptions) ensureStdlib() (string, error) {
	if opts.EnsureStdlib != nil {
		return opts.EnsureStdlib()
	}
	return EnsureCachedStdlib()
}

func CollectSearchPaths(base string, opts SearchPathOptions, extra ...driver.SearchPath) ([]driver.SearchPath, error) {
	seen := make(map[string]int)
	var paths []driver.SearchPath

	addPath := func(given driver.SearchPath) {
		path, kind, source := given.Path, given.Kind, given.StdlibSource
		if path == "" {
			return
		}
		abs, err := filepath.Abs(path)
		if err != nil {
			return
		}
		if kind != driver.RootStdlib && LooksLikeStdlibPath(abs) {
			kind = driver.RootStdlib
		}
		if kind != driver.RootStdlib && LooksLikeKernelPath(abs) {
			kind = driver.RootStdlib
		}
		info, err := os.Stat(abs)
		if err != nil || !info.IsDir() {
			return
		}
		if index, ok := seen[abs]; ok {
			// Working inside the stdlib the environment names: it is still
			// the configured one, so no other needs to be found.
			if source == driver.StdlibSourceEnv && paths[index].StdlibSource == driver.StdlibSourceWorkspace {
				paths[index].StdlibSource = source
			}
			return
		}
		seen[abs] = len(paths)
		given.Path, given.Kind = abs, kind
		paths = append(paths, given)
	}
	add := func(path string, kind driver.RootKind, source driver.StdlibSourceClass) {
		addPath(driver.SearchPath{Path: path, Kind: kind, StdlibSource: source})
	}

	for _, sp := range extra {
		addPath(sp)
	}

	if base != "" {
		add(base, driver.RootUser, driver.StdlibSourceWorkspace)
	}

	if !SourceRootOnlySearchPaths() {
		if cwd, err := os.Getwd(); err == nil {
			add(cwd, driver.RootUser, driver.StdlibSourceWorkspace)
		}
	}

	for _, part := range SplitPathListEnv(os.Getenv("ABLE_PATH")) {
		add(part, driver.RootUser, driver.StdlibSourceEnv)
	}

	for _, part := range SplitPathListEnv(os.Getenv("ABLE_MODULE_PATHS")) {
		add(part, driver.RootUser, driver.StdlibSourceEnv)
	}

	// ABLE_STDLIB_ROOT names one stdlib root (the package or its src
	// directory). It is an environment root like an ABLE_PATH entry, so it
	// collides with a different override or cached stdlib rather than
	// silently shadowing it.
	if root := strings.TrimSpace(os.Getenv("ABLE_STDLIB_ROOT")); root != "" {
		add(ResolvePackageSrcPath(root), driver.RootStdlib, driver.StdlibSourceEnv)
	}

	if !opts.SkipStdlibDiscovery {
		overrides := LoadGlobalOverrides()
		if stdlibPath, ok := overrides[NormalizeGitURL(DefaultStdlibGitURL)]; ok {
			add(ResolvePackageSrcPath(stdlibPath), driver.RootStdlib, driver.StdlibSourceOverride)
		} else if hasEnvironmentStdlib(paths) {
			// An explicit environment root satisfies ad-hoc discovery. Keep an
			// existing cache visible for collision checking, but do not create a
			// new competing install as a side effect of selecting the env root.
			if cached, err := InstalledStdlib(); err == nil {
				add(cached, driver.RootStdlib, driver.StdlibSourceCache)
			}
		} else if cachedPath, err := opts.ensureStdlib(); err != nil {
			return nil, err
		} else {
			add(cachedPath, driver.RootStdlib, driver.StdlibSourceCache)
		}
		// Kernel: always use filesystem walk / embedded (no overrides).
		for _, path := range CollectKernelPaths(base) {
			add(path, driver.RootStdlib, driver.StdlibSourceUnknown)
		}
	} else if !hasKernelRoot(paths) {
		// The kernel is always present (spec 6.12.0). A lockfile that does not
		// list it still gets the bundled kernel, which has no override.
		for _, path := range CollectKernelPaths(base) {
			add(path, driver.RootStdlib, driver.StdlibSourceUnknown)
		}
	}

	return paths, nil
}

func hasKernelRoot(paths []driver.SearchPath) bool {
	for _, path := range paths {
		if path.Kind == driver.RootStdlib && LooksLikeKernelPath(path.Path) {
			return true
		}
	}
	return false
}

func hasEnvironmentStdlib(paths []driver.SearchPath) bool {
	for _, path := range paths {
		if path.StdlibSource != driver.StdlibSourceEnv {
			continue
		}
		manifestPath, err := FindManifest(path.Path)
		if err != nil {
			continue
		}
		manifest, err := driver.LoadManifest(manifestPath)
		if err == nil && manifest.Name == "able" {
			return true
		}
	}
	return false
}

// sourceRootOnlySearchPaths lets a caller execute an explicit entry while its
// process working directory is purely an input-data directory. It keeps the
// entry root and explicit module paths, but prevents unrelated CWD sources
// from becoming a second user module root.
func SourceRootOnlySearchPaths() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("ABLE_SOURCE_ROOT_ONLY"))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

func FinalizeSearchPaths(searchPaths []driver.SearchPath, manifestBased bool) ([]driver.SearchPath, error) {
	if err := releasePayloadError(); err != nil {
		return nil, err
	}
	return driver.ResolveCanonicalStdlibSearchPaths(searchPaths, manifestBased)
}

func SplitPathListEnv(value string) []string {
	if value == "" {
		return nil
	}
	raw := strings.Split(value, string(os.PathListSeparator))
	out := make([]string, 0, len(raw))
	for _, part := range raw {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func LooksLikeStdlibPath(path string) bool {
	clean := filepath.Clean(path)
	parts := strings.Split(clean, string(os.PathSeparator))
	for _, part := range parts {
		lower := strings.ToLower(part)
		if lower == "stdlib" || strings.HasPrefix(lower, "stdlib_") || lower == "able-stdlib" || lower == "able_stdlib" {
			return true
		}
	}
	return false
}

func LooksLikeKernelPath(path string) bool { return driver.LooksLikeKernelPath(path) }

// releasePayloadError reports why a release build cannot install its bundled
// kernel and stdlib. Search path collection cannot return errors, so callers
// that finalize search paths report it instead of a missing package.
var releasePayloadError = func() error {
	if !releaseassets.Available() {
		return nil
	}
	if _, err := ReleaseRoot(); err != nil {
		return fmt.Errorf("install bundled kernel and stdlib: %w", err)
	}
	return nil
}

func CollectKernelPaths(base string) []string { return collectKernelPaths(base, true) }

// ToolKernelPaths finds the kernel as CollectKernelPaths does, without looking
// at the project's or the working directory's ancestors: a lockfile must not
// record an unrelated checkout that happens to be near.
func ToolKernelPaths() []string { return collectKernelPaths("", false) }

func collectKernelPaths(base string, nearby bool) []string {
	if releaseassets.Available() {
		// An install failure is reported by FinalizeSearchPaths.
		if path, err := EnsureEmbeddedKernel(); err == nil {
			return []string{path}
		}
		return nil
	}
	var paths []string

	add := func(candidate string) {
		if candidate == "" {
			return
		}
		abs, err := filepath.Abs(candidate)
		if err != nil {
			return
		}
		for _, existing := range paths {
			if existing == abs {
				return
			}
		}
		paths = append(paths, abs)
	}

	// Discover bundled kernel relative to the entry directory first.
	if base != "" {
		for _, found := range FindKernelRoots(base) {
			add(found)
		}
		if len(paths) > 0 {
			return paths
		}
	}

	for _, entry := range SplitPathListEnv(os.Getenv("ABLE_MODULE_PATHS")) {
		for _, found := range environmentKernelRoots(entry) {
			add(found)
		}
	}
	for _, entry := range SplitPathListEnv(os.Getenv("ABLE_PATH")) {
		for _, found := range environmentKernelRoots(entry) {
			add(found)
		}
	}
	if len(paths) > 0 {
		return paths
	}

	// Discover bundled kernel relative to the working directory.
	if cwd, err := os.Getwd(); nearby && err == nil {
		for _, found := range FindKernelRoots(cwd) {
			add(found)
		}
		if len(paths) > 0 {
			return paths
		}
	}

	// Also probe relative to the executable for installed builds.
	if exe, err := os.Executable(); err == nil {
		for _, found := range FindKernelRoots(filepath.Dir(exe)) {
			add(found)
		}
	}

	// Fall back to embedded kernel extracted to ABLE_HOME cache.
	if len(paths) == 0 {
		if kernelPath, err := EnsureEmbeddedKernel(); err == nil {
			add(kernelPath)
		}
	}

	return paths
}

// Environment paths also contain ordinary user packages. Only an actual kernel
// source can satisfy discovery and suppress the working-directory/cache fallback.
func environmentKernelRoots(entry string) []string {
	abs, err := filepath.Abs(entry)
	if err != nil {
		return nil
	}
	if manifest, err := LoadManifestFrom(abs); err == nil {
		switch strings.TrimSpace(manifest.Name) {
		case "kernel":
			return []string{ResolvePackageSrcPath(filepath.Dir(manifest.Path))}
		}
	}
	return FindKernelRoots(abs)
}

func CollectStdlibPaths(base string) []string {
	var paths []string

	add := func(candidate string) {
		if candidate == "" {
			return
		}
		abs, err := filepath.Abs(candidate)
		if err != nil {
			return
		}
		for _, existing := range paths {
			if existing == abs {
				return
			}
		}
		paths = append(paths, abs)
	}

	// Discover bundled stdlib relative to the entry directory first.
	if base != "" {
		for _, found := range FindStdlibRoots(base) {
			add(found)
		}
		if len(paths) > 0 {
			return paths
		}
	}

	for _, entry := range SplitPathListEnv(os.Getenv("ABLE_MODULE_PATHS")) {
		add(entry)
	}
	for _, entry := range SplitPathListEnv(os.Getenv("ABLE_PATH")) {
		add(entry)
	}
	if len(paths) > 0 {
		return paths
	}

	// Discover bundled stdlib relative to the working directory.
	if cwd, err := os.Getwd(); err == nil {
		for _, found := range FindStdlibRoots(cwd) {
			add(found)
		}
		if len(paths) > 0 {
			return paths
		}
	}

	// Also probe relative to the executable for installed builds.
	if exe, err := os.Executable(); err == nil {
		for _, found := range FindStdlibRoots(filepath.Dir(exe)) {
			add(found)
		}
	}

	return paths
}

func FindKernelRoots(start string) []string {
	var roots []string
	add := func(candidate string) {
		if candidate == "" {
			return
		}
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			roots = append(roots, candidate)
		}
	}

	dir := start
	for {
		for _, candidate := range []string{
			filepath.Join(dir, "kernel", "src"),
			filepath.Join(dir, "v12", "kernel", "src"),
			filepath.Join(dir, "ablekernel", "src"),
			filepath.Join(dir, "able_kernel", "src"),
		} {
			add(candidate)
		}
		if len(roots) > 0 {
			return roots
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return roots
}

func FindStdlibRoots(start string) []string {
	var roots []string
	add := func(candidate string) {
		if candidate == "" {
			return
		}
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			roots = append(roots, candidate)
		}
	}

	dir := start
	for {
		for _, candidate := range []string{
			filepath.Join(dir, "stdlib", "src"),
			filepath.Join(dir, "able-stdlib", "src"),
			filepath.Join(dir, "able_stdlib", "src"),
		} {
			add(candidate)
		}
		if len(roots) > 0 {
			return roots
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return roots
}
