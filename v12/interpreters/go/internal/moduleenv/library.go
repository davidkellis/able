package moduleenv

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"able/interpreter-go/internal/releaseassets"
	"able/interpreter-go/pkg/driver"
)

// libraryConstraint returns the version of the standard library that a
// project asks for, "" when it takes what is there.
func libraryConstraint(manifest *driver.Manifest) string {
	for key, spec := range manifest.Dependencies {
		if sanitizeName(key) == "able" && spec != nil && spec.Path == "" && spec.Git == "" {
			return strings.TrimSpace(spec.Version)
		}
	}
	return ""
}

// projectLibrary returns the installed standard library that a project needs
// when it is another than the one every program uses, else "". The version is
// not locked: which library there is depends on the machine.
func projectLibrary(manifest *driver.Manifest) (string, error) {
	constraint := libraryConstraint(manifest)
	if constraint == "" {
		return "", nil
	}
	given, origin := LoadGlobalOverrides()[NormalizeGitURL(DefaultStdlibGitURL)], "`able override`"
	if given == "" {
		var err error
		if given, err = EnvironmentStdlib(); err != nil {
			return "", err
		}
		origin = "ABLE_MODULE_PATHS, ABLE_PATH or ABLE_STDLIB_ROOT"
	}
	if given != "" {
		manifest, err := LoadManifestFrom(given)
		if err != nil {
			return "", err
		}
		if !driver.VersionSatisfies(constraint, manifest.Version) {
			return "", fmt.Errorf("the standard library %s at %s, named by %s, does not satisfy version %s, which package.yml asks for", manifest.Version, given, origin, constraint)
		}
		return "", nil
	}
	if driver.VersionSatisfies(constraint, DefaultStdlibVersion) {
		return "", nil
	}
	home, err := ResolveAbleHome()
	if err != nil {
		return "", err
	}
	best, versions := InstalledLibraryVersion(home, constraint)
	if best == "" {
		have := "installed: " + strings.Join(versions, ", ")
		if len(versions) == 0 {
			have = "none is installed"
		}
		if releaseassets.Available() {
			have = "this release has " + DefaultStdlibVersion
		}
		return "", fmt.Errorf("package.yml asks for the standard library %s, which is not installed (%s); `able deps install` fetches it", constraint, have)
	}
	return driver.CanonicalizeStdlibCandidateRoot(filepath.Join(home, "pkg", "src", "able", best))
}

// InstalledLibraryVersion returns the best installed version that satisfies a
// constraint ("" for none), and all installed versions.
func InstalledLibraryVersion(home, constraint string) (string, []string) {
	installed := filepath.Join(home, "pkg", "src", "able")
	var versions []string
	if entries, err := os.ReadDir(installed); err == nil {
		for _, entry := range entries {
			if _, err := os.Stat(filepath.Join(installed, entry.Name(), "package.yml")); err == nil {
				versions = append(versions, entry.Name())
			}
		}
	}
	return driver.BestVersion(constraint, versions), versions
}
