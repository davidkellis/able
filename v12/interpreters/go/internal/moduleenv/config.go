package moduleenv

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// LoadGlobalOverrides reads $ABLE_HOME/overrides.yml.
// Returns an empty map if the file doesn't exist.
func LoadGlobalOverrides() map[string]string {
	home, err := ResolveAbleHome()
	if err != nil {
		return nil
	}
	return LoadGlobalOverridesFrom(filepath.Join(home, "overrides.yml"))
}

func LoadGlobalOverridesFrom(path string) map[string]string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	overrides := make(map[string]string)
	if err := yaml.Unmarshal(data, &overrides); err != nil {
		return nil
	}
	// Normalize all keys on load.
	normalized := make(map[string]string, len(overrides))
	for k, v := range overrides {
		normalized[NormalizeGitURL(k)] = v
	}
	return normalized
}

// sshGitPattern matches git@host:user/repo.git style URLs.
var sshGitPattern = regexp.MustCompile(`^git@([^:]+):(.+)$`)

// sshSchemePattern matches ssh://git@host/user/repo.git style URLs.
var sshSchemePattern = regexp.MustCompile(`^ssh://git@([^/]+)/(.+)$`)

// NormalizeGitURL canonicalizes git URLs so that different forms of the
// same repo URL all match. The canonical form is https://host/path.git.
func NormalizeGitURL(url string) string {
	url = strings.TrimSpace(url)
	if url == "" {
		return url
	}

	// git@github.com:user/repo.git → https://github.com/user/repo.git
	if m := sshGitPattern.FindStringSubmatch(url); m != nil {
		url = "https://" + m[1] + "/" + m[2]
	}

	// ssh://git@github.com/user/repo.git → https://github.com/user/repo.git
	if m := sshSchemePattern.FindStringSubmatch(url); m != nil {
		url = "https://" + m[1] + "/" + m[2]
	}

	// Ensure trailing .git
	if !strings.HasSuffix(url, ".git") {
		url += ".git"
	}

	return url
}

// ResolvePackageSrcPath returns dir/src if it exists, otherwise dir.
func ResolvePackageSrcPath(dir string) string {
	src := filepath.Join(dir, "src")
	if info, err := os.Stat(src); err == nil && info.IsDir() {
		return src
	}
	return dir
}

func ResolveAbleHome() (string, error) {
	if home := strings.TrimSpace(os.Getenv("ABLE_HOME")); home != "" {
		if abs, err := filepath.Abs(home); err == nil {
			return abs, nil
		} else {
			return "", fmt.Errorf("resolve ABLE_HOME %q: %w", home, err)
		}
	}
	userHome, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve user home: %w", err)
	}
	return filepath.Join(userHome, ".able"), nil
}
