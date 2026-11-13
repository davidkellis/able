package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRequireCommunityJDK(t *testing.T) {
	for implementor, ok := range map[string]bool{
		"GraalVM Community":  true,
		"Oracle Corporation": false,
		"":                   false,
	} {
		home := t.TempDir()
		release := "JAVA_VERSION=\"25\"\n"
		if implementor != "" {
			release += "IMPLEMENTOR=\"" + implementor + "\"\n"
		}
		if err := os.WriteFile(filepath.Join(home, "release"), []byte(release), 0o644); err != nil {
			t.Fatal(err)
		}
		err := requireCommunityJDK(home)
		if ok != (err == nil) {
			t.Fatalf("%q: %v", implementor, err)
		}
		if err != nil && !strings.Contains(err.Error(), "GraalVM CE") {
			t.Fatalf("%q: unhelpful error %v", implementor, err)
		}
	}
}
