package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"able/interpreter-go/pkg/graal"
)

// Building an executable takes minutes: v12/graal/test_native.py does that.

func TestNativeBuildOptions(t *testing.T) {
	for _, test := range []struct{ args, want string }{
		{"--native app.able", ""},
		{"--native --small app.able", ""},
		{"--quick app.able", "--quick needs --native"},
		{"--small app.able", "--small needs --native"},
		{"--native --small --quick app.able", "choose --small or --quick"},
		{"--native --bundle-runtime app.able", "--bundle-runtime is for jars"},
	} {
		config, _, err := parseBuildArguments(strings.Fields(test.args))
		if err != nil {
			t.Fatal(err)
		}
		err = checkNativeOptions(config)
		if test.want == "" && err != nil || test.want != "" && (err == nil || !strings.Contains(err.Error(), test.want)) {
			t.Errorf("%s: %v, want %q", test.args, err, test.want)
		}
	}
	options := strings.Join(nativeImageOptions(buildConfig{Native: true}, "a.jar"), " ")
	for _, always := range []string{"--exact-reachability-metadata", "--no-fallback", "-H:-ParseRuntimeOptions", "-O3"} {
		if !strings.Contains(options, always) {
			t.Errorf("options %s lack %s", options, always)
		}
	}
}

func TestNativeBuildNeedsItsTools(t *testing.T) {
	home := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		path := filepath.Join(home, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("ABLE_JAVA_HOME", "")
	t.Setenv("JAVA_HOME", home)
	t.Setenv("PATH", filepath.Join(home, "path"))
	write("bin/java", "#!/bin/sh\n")
	write("release", "IMPLEMENTOR=\"Oracle Corporation\"\nGRAALVM_VERSION=\"25.0.1\"\n")
	expect := func(want string) {
		t.Helper()
		if _, err := nativeTools(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%v, want %q", err, want)
		}
	}
	expect("Community")
	write("release", "IMPLEMENTOR=\"GraalVM Community\"\nJAVA_VERSION=\"25.0.1\"\nGRAALVM_VERSION=\"25.0.1\"\n")
	expect("has no bin/native-image")
	write("bin/native-image", "#!/bin/sh\n")
	expect("needs a C compiler")
	write("path/gcc", "#!/bin/sh\n")
	if tool, err := nativeTools(); err != nil || tool != filepath.Join(home, "bin", "native-image") {
		t.Errorf("%s, %v", tool, err)
	}
}

func TestNativeImageFailure(t *testing.T) {
	for output, want := range map[string]string{
		"x\n/usr/bin/ld: cannot find -lz: No such file\nError: linking": "zlib",
		"java.lang.OutOfMemoryError: Java heap space":                   "--quick needs the least",
		"[1/8] Initializing...\nError: Class initialization failed\n":   "Class initialization failed",
		"": "no reason given",
	} {
		if got := nativeImageFailure(output); !strings.Contains(got, want) {
			t.Errorf("%q: %s, want %s", output, got, want)
		}
	}
}

// Java code that looks something up by a name that native-image cannot work
// out is refused, with its place in Able source.
func TestNativeBuildChecksHostCode(t *testing.T) {
	dir := t.TempDir()
	jar := filepath.Join(dir, "program.jar")
	file, err := os.Create(jar)
	if err != nil {
		t.Fatal(err)
	}
	archive := zip.NewWriter(file)
	entry, err := archive.Create(graal.NativeHostCodePath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entry.Write([]byte("Host_1.java\t*\tapp.able\nHost_1.java\t$body_load\tapp.able:4:1\n")); err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if err := checkHostCode(jar, dir); err != nil {
		t.Fatalf("no calls: %v", err)
	}
	calls := filepath.Join(dir, "dynamic-access", "program.jar", "reflection-calls.json")
	if err := os.MkdirAll(filepath.Dir(calls), 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(text string) {
		t.Helper()
		if err := os.WriteFile(calls, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(`{"java.lang.Class#getMethod(java.lang.String)": ["able.prog.Diagnostics.message(Diagnostics.java:18)"]}`)
	if err := checkHostCode(jar, dir); err != nil {
		t.Fatalf("calls of the runtime: %v", err)
	}
	write(`{"java.lang.Class#forName(java.lang.String)": ["able.prog.Host_1.$body_load(Host_1.java:9)", "able.prog.Tool.make(Host_1.java:3)"]}`)
	err = checkHostCode(jar, dir)
	if err == nil {
		t.Fatal("accepted")
	}
	for _, want := range []string{"app.able:4:1 calls java.lang.Class.forName in Java code", "app.able calls java.lang.Class.forName", "Build without --native."} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("%v lacks %q", err, want)
		}
	}
}

func TestBuildProgressFollowsStages(t *testing.T) {
	p := &buildProgress{}
	for _, text := range []string{"GraalVM\n[1/8] Initial", "izing...   (3s)\n[5/8] Inlining methods... [**"} {
		if _, err := p.Write([]byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	if p.stage != " (5/8 inlining methods)" {
		t.Errorf("stage %q", p.stage)
	}
}
