package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Programs built for the JVM run on a trimmed Java runtime made with jlink
// from the JDK they were built with (decision 2026-11-13): one shared copy
// per JDK under ABLE_HOME/runtime, or with --bundle-runtime a private copy
// next to the program. The runtime keeps the JDK's Graal JIT modules so a
// built program is compiled exactly as it was during development.

// runtimeModules are the modules every Graal-built program needs. The JIT
// modules are added when the build JDK has them, and those of the program.
var runtimeModules = []string{"java.base", "java.compiler"}

var jitModulePattern = regexp.MustCompile(`^(jdk\.internal\.vm\.ci|jdk\.graal\.compiler|com\.oracle\.graal\.[a-z_.]+)@?`)

// javaHome is the installation directory of the java the launcher would use.
// It may be a runtime image without jlink or javac.
func javaHome() (string, error) {
	resolved, err := exec.LookPath(buildTimeJava())
	if err != nil {
		return "", fmt.Errorf("find java: %w", err)
	}
	if real, err := filepath.EvalSymlinks(resolved); err == nil {
		resolved = real
	}
	return filepath.Dir(filepath.Dir(resolved)), nil
}

// buildJDKHome is the home of the JDK whose java the launcher would use.
func buildJDKHome() (string, error) {
	home, err := javaHome()
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(filepath.Join(home, "bin", "jlink")); err != nil {
		return "", fmt.Errorf("%s has no jlink; a JDK (not a JRE) is needed to make a runtime", home)
	}
	return home, nil
}

// runtimeModulesFor are the modules of the runtime that the program in jar
// runs on.
func runtimeModulesFor(home, jar string) ([]string, error) {
	out, err := exec.Command(filepath.Join(home, "bin", "java"), "--list-modules").Output()
	if err != nil {
		return nil, fmt.Errorf("list JDK modules: %w", err)
	}
	needed, err := programModules(home, jar)
	if err != nil {
		return nil, err
	}
	modules := append(needed, runtimeModules...)
	scanner := bufio.NewScanner(bytes.NewReader(out))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if jitModulePattern.MatchString(line) {
			modules = append(modules, strings.SplitN(line, "@", 2)[0])
		}
	}
	sort.Strings(modules)
	return modules, nil
}

// runtimeID names a runtime by the JDK's version and module set.
func runtimeID(home string, modules []string) string {
	version := "jdk"
	if release, err := os.ReadFile(filepath.Join(home, "release")); err == nil {
		for _, line := range strings.Split(string(release), "\n") {
			if value, ok := strings.CutPrefix(line, "JAVA_RUNTIME_VERSION="); ok {
				version = strings.Trim(value, `"`)
			}
		}
	}
	sum := sha256.Sum256([]byte(home + "\n" + strings.Join(modules, ",")))
	return sanitizePathSegment(version) + "-" + fmt.Sprintf("%x", sum[:4])
}

// sharedRuntime returns the runtime that programs with the modules of this one
// share, making it on first use. The java it returns is <runtime>/bin/java.
func sharedRuntime(jar string) (string, error) {
	home, err := buildJDKHome()
	if err != nil {
		return "", err
	}
	modules, err := runtimeModulesFor(home, jar)
	if err != nil {
		return "", err
	}
	ableHome, err := resolveAbleHome()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(ableHome, "runtime", runtimeID(home, modules))
	if _, err := os.Stat(filepath.Join(dir, "bin", "java")); err == nil {
		return dir, nil
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		return "", err
	}
	staging, err := os.MkdirTemp(filepath.Dir(dir), ".staging-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(staging)
	image := filepath.Join(staging, "image")
	if err := jlinkRuntime(home, modules, image); err != nil {
		return "", err
	}
	if err := os.Rename(image, dir); err != nil {
		// Another build made it meanwhile.
		if _, statErr := os.Stat(filepath.Join(dir, "bin", "java")); statErr == nil {
			return dir, nil
		}
		return "", err
	}
	return dir, nil
}

// communityImplementor is the release-file IMPLEMENTOR of GraalVM Community
// Edition (GPLv2 with the Classpath Exception). Able targets only it
// (decision 2026-11-13): Oracle GraalVM may not be redistributed.
const communityImplementor = "GraalVM Community"

// jdkImplementor reads IMPLEMENTOR from the JDK's release file. A jlink
// runtime image omits it, so fall back to the vendor the JVM reports.
func jdkImplementor(home string) string {
	if release, err := os.ReadFile(filepath.Join(home, "release")); err == nil {
		for _, line := range strings.Split(string(release), "\n") {
			if value, ok := strings.CutPrefix(line, "IMPLEMENTOR="); ok {
				return strings.Trim(strings.TrimSpace(value), `"`)
			}
		}
	}
	output, err := exec.Command(filepath.Join(home, "bin", "java"), "-XshowSettings:properties", "-version").CombinedOutput()
	if err != nil {
		return ""
	}
	return javaVendor(string(output))
}

// javaVendor extracts java.vendor from -XshowSettings:properties output.
func javaVendor(settings string) string {
	for _, line := range strings.Split(settings, "\n") {
		if value, ok := strings.CutPrefix(strings.TrimSpace(line), "java.vendor = "); ok {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

// warnUnlessCommunityJava warns when the launch JVM is not GraalVM CE, which
// is the only JVM Able targets. Like the build's JDK check, this does not stop
// the command.
func warnUnlessCommunityJava(command string) {
	home, err := javaHome()
	if err == nil {
		err = requireCommunityJDK(home)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: warning: %v (Able targets GraalVM CE)\n", command, err)
	}
}

// requireCommunityJDK rejects a JDK other than GraalVM Community Edition.
func requireCommunityJDK(home string) error {
	if implementor := jdkImplementor(home); implementor != communityImplementor {
		if implementor == "" {
			implementor = "an unknown JDK"
		}
		return fmt.Errorf("%s is %s, not GraalVM Community Edition; set ABLE_JAVA or JAVA_HOME to a GraalVM CE JDK", home, implementor)
	}
	return nil
}

// bundleRuntime makes a private runtime at <outputDir>/runtime. It copies
// the JDK into the program, so only GraalVM Community Edition is accepted.
func bundleRuntime(outputDir, jar string) (string, error) {
	home, err := buildJDKHome()
	if err != nil {
		return "", err
	}
	if err := requireCommunityJDK(home); err != nil {
		return "", err
	}
	modules, err := runtimeModulesFor(home, jar)
	if err != nil {
		return "", err
	}
	dir := filepath.Join(outputDir, "runtime")
	if err := os.RemoveAll(dir); err != nil {
		return "", err
	}
	if err := jlinkRuntime(home, modules, dir); err != nil {
		return "", err
	}
	return dir, nil
}

func jlinkRuntime(home string, modules []string, out string) error {
	cmd := exec.Command(filepath.Join(home, "bin", "jlink"),
		"--add-modules", strings.Join(modules, ","),
		"--strip-debug", "--no-header-files", "--no-man-pages",
		// A base class-data archive lets launchers add their dynamic one.
		"--generate-cds-archive",
		"--output", out)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("jlink: %v\n%s", err, output)
	}
	return nil
}
