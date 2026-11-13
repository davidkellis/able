package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"able/interpreter-go/pkg/driver"
)

type buildConfig struct {
	OutputDir     string
	BinPath       string
	WithTests     bool
	BundleRuntime bool
	SkipTypecheck bool
	ShowHelp      bool
	Target        string // "jvm" (default): the Graal compiler
}

func runBuild(args []string) int {
	config, remaining, err := parseBuildArguments(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "able build: %v\n", err)
		return 1
	}
	if config.ShowHelp {
		printBuildUsage()
		return 0
	}
	if len(remaining) > 1 {
		fmt.Fprintf(os.Stderr, "able build expects at most one target or entry file (received %s)\n", strings.Join(remaining, " "))
		return 1
	}
	switch config.Target {
	case "", "jvm":
	case "go":
		fmt.Fprintln(os.Stderr, "able build: the Go target is archived (v12/archive/go-compiler); use --target jvm")
		return 1
	default:
		fmt.Fprintf(os.Stderr, "able build: unknown target %q (expected jvm)\n", config.Target)
		return 1
	}

	manifest, _, entryPath, targetName, err := resolveBuildEntry(remaining)
	if err != nil {
		fmt.Fprintf(os.Stderr, "able build: %v\n", err)
		return 1
	}
	entryAbs, err := filepath.Abs(entryPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "able build: resolve entry path: %v\n", err)
		return 1
	}
	return runJVMBuild(config, manifest, entryAbs, targetName)
}

func parseBuildArguments(args []string) (buildConfig, []string, error) {
	var config buildConfig
	remaining := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--help" || arg == "-h":
			config.ShowHelp = true
		case arg == "--out" || arg == "-o":
			val, err := expectFlagValue(arg, nextArg(args, &i))
			if err != nil {
				return buildConfig{}, nil, err
			}
			config.OutputDir = val
		case strings.HasPrefix(arg, "--out="):
			config.OutputDir = strings.TrimPrefix(arg, "--out=")
		case arg == "--target":
			val, err := expectFlagValue(arg, nextArg(args, &i))
			if err != nil {
				return buildConfig{}, nil, err
			}
			config.Target = val
		case strings.HasPrefix(arg, "--target="):
			config.Target = strings.TrimPrefix(arg, "--target=")
		case arg == "--with-tests":
			config.WithTests = true
		case arg == "--bundle-runtime":
			config.BundleRuntime = true
		case arg == "--no-typecheck":
			config.SkipTypecheck = true
		case arg == "--bin":
			val, err := expectFlagValue(arg, nextArg(args, &i))
			if err != nil {
				return buildConfig{}, nil, err
			}
			config.BinPath = val
		case strings.HasPrefix(arg, "--bin="):
			config.BinPath = strings.TrimPrefix(arg, "--bin=")
		case arg == "--":
			remaining = append(remaining, args[i+1:]...)
			return config, remaining, nil
		default:
			remaining = append(remaining, arg)
		}
	}
	return config, remaining, nil
}

func resolveBuildEntry(args []string) (*driver.Manifest, *driver.Lockfile, string, string, error) {
	var candidate string
	if len(args) > 0 {
		candidate = strings.TrimSpace(args[0])
	}

	if candidate == "" {
		manifest, err := loadManifestFrom(".")
		if err != nil {
			if errors.Is(err, errManifestNotFound) {
				return nil, nil, "", "", fmt.Errorf("no package.yml found; specify a target or entry file")
			}
			return nil, nil, "", "", err
		}
		lock, err := loadLockfileForManifest(manifest)
		if err != nil {
			return nil, nil, "", "", err
		}
		target, err := manifest.DefaultTarget()
		if err != nil {
			return nil, nil, "", "", err
		}
		entry, err := resolveTargetMain(manifest, target)
		if err != nil {
			return nil, nil, "", "", err
		}
		return manifest, lock, entry, target.OriginalName, nil
	}

	manifest, manifestErr := loadManifestFrom(".")
	if manifestErr != nil && !errors.Is(manifestErr, errManifestNotFound) {
		return nil, nil, "", "", manifestErr
	}
	if manifest != nil {
		if target, ok := manifest.FindTarget(candidate); ok && target != nil {
			lock, err := loadLockfileForManifest(manifest)
			if err != nil {
				return nil, nil, "", "", err
			}
			entry, err := resolveTargetMain(manifest, target)
			if err != nil {
				return nil, nil, "", "", err
			}
			return manifest, lock, entry, target.OriginalName, nil
		}
		if !looksLikePathCandidate(candidate) {
			return nil, nil, "", "", fmt.Errorf("unknown build target %q", candidate)
		}
	} else if !looksLikePathCandidate(candidate) {
		return nil, nil, "", "", fmt.Errorf("no package.yml found; specify a target or entry file")
	}

	activeManifest := manifest
	if absCandidate, err := filepath.Abs(candidate); err == nil {
		entryDir := filepath.Dir(absCandidate)
		if manifestPath, findErr := findManifest(entryDir); findErr == nil {
			if activeManifest == nil || filepath.Clean(activeManifest.Path) != filepath.Clean(manifestPath) {
				loaded, loadErr := driver.LoadManifest(manifestPath)
				if loadErr != nil {
					return nil, nil, "", "", loadErr
				}
				activeManifest = loaded
			}
		} else if !errors.Is(findErr, errManifestNotFound) {
			return nil, nil, "", "", findErr
		}
	}

	lock, err := loadLockfileForManifest(activeManifest)
	if err != nil {
		return nil, nil, "", "", err
	}

	return activeManifest, lock, candidate, "", nil
}

func defaultBuildOutputDir(manifest *driver.Manifest, entryPath string, targetName string, withTests bool) string {
	base := ""
	if envRoot := strings.TrimSpace(os.Getenv("ABLE_BUILD_ROOT")); envRoot != "" {
		base = envRoot
	} else if cwd, err := os.Getwd(); err == nil && cwd != "" {
		base = cwd
	} else if manifest != nil && manifest.Path != "" {
		base = filepath.Dir(manifest.Path)
	} else {
		base = filepath.Dir(entryPath)
	}
	subdir := filepath.Join("target", "jvm")
	if withTests {
		subdir = filepath.Join("target", "test", "jvm")
	}
	if targetName != "" {
		subdir = filepath.Join(subdir, sanitizePathSegment(targetName))
	}
	return filepath.Join(base, subdir)
}

func defaultBuildBinaryName(manifest *driver.Manifest, targetName string, entryPath string) string {
	if targetName != "" {
		return sanitizePathSegment(targetName)
	}
	if manifest != nil && manifest.Name != "" {
		return sanitizePathSegment(manifest.Name)
	}
	base := strings.TrimSuffix(filepath.Base(entryPath), filepath.Ext(entryPath))
	if base == "" {
		return "program"
	}
	return sanitizePathSegment(base)
}

func printBuildUsage() {
	fmt.Fprintln(os.Stderr, "Usage:")
	fmt.Fprintln(os.Stderr, "  able build [target]")
	fmt.Fprintln(os.Stderr, "  able build <file.able>")
	fmt.Fprintln(os.Stderr, "Compiles with the Graal compiler to <out>/<name>.jar plus an executable")
	fmt.Fprintln(os.Stderr, "launcher <out>/<name>. (The legacy Go target is archived.)")
	fmt.Fprintln(os.Stderr, "Options:")
	fmt.Fprintln(os.Stderr, "  -o, --out <dir>   output directory (default: ./target/jvm[/<target>])")
	fmt.Fprintln(os.Stderr, "      --bin <path>  launcher path (default: <out>/<name>); the jar is <path>.jar")
	fmt.Fprintln(os.Stderr, "      --target jvm  the only target (default)")
	fmt.Fprintln(os.Stderr, "      --with-tests  include test modules in the build")
	fmt.Fprintln(os.Stderr, "      --bundle-runtime  put a private Java runtime in <out>/runtime (otherwise the")
	fmt.Fprintln(os.Stderr, "                    launcher uses the shared one in $ABLE_HOME/runtime)")
	fmt.Fprintln(os.Stderr, "      --no-typecheck  skip strict type checking")
}
