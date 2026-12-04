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

// A jlink runtime image has no IMPLEMENTOR in its release file, so the vendor
// the JVM reports identifies it.
func TestRuntimeImageVendor(t *testing.T) {
	for vendor, ok := range map[string]bool{"GraalVM Community": true, "Red Hat, Inc.": false} {
		home := t.TempDir()
		if err := os.WriteFile(filepath.Join(home, "release"), []byte("JAVA_VERSION=\"25\"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(filepath.Join(home, "bin"), 0o755); err != nil {
			t.Fatal(err)
		}
		script := "#!/bin/sh\necho 'Property settings:' >&2\necho '    java.vendor = " + vendor + "' >&2\necho '    java.vm.name = OpenJDK 64-Bit Server VM' >&2\n"
		if err := os.WriteFile(filepath.Join(home, "bin", "java"), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
		err := requireCommunityJDK(home)
		if ok != (err == nil) {
			t.Fatalf("%q: %v", vendor, err)
		}
		if err != nil && !strings.Contains(err.Error(), vendor) {
			t.Fatalf("%q: error does not name the vendor: %v", vendor, err)
		}
	}
}
