package moduleenv

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// JavaExecutable selects the Java used for launch and bundled Java compilation.
func JavaExecutable() string {
	if java := strings.TrimSpace(os.Getenv("ABLE_JAVA")); java != "" {
		return java
	}
	if home := strings.TrimSpace(os.Getenv("JAVA_HOME")); home != "" {
		return filepath.Join(home, "bin", "java")
	}
	if found, err := exec.LookPath("java"); err == nil {
		if resolved, err := filepath.EvalSymlinks(found); err == nil {
			return resolved
		}
		return found
	}
	return "java"
}
