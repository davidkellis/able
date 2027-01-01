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
	Locked        bool // package.lock must not change
	ShowHelp      bool
	Native        bool   // one executable file, made with native-image
	Small         bool   // optimize it for size
	Quick         bool   // build it fast
	Target        string // "jvm" (default): the Graal compiler; "clr": .NET, a trial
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
	case "", "jvm", "clr":
	case "go":
		fmt.Fprintln(os.Stderr, "able build: the Go target is archived (v12/archive/go-compiler); use --target jvm")
		return 1
	default:
		fmt.Fprintf(os.Stderr, "able build: unknown target %q (expected jvm)\n", config.Target)
		return 1
	}

	if err := checkNativeOptions(config); err != nil {
		fmt.Fprintf(os.Stderr, "able build: %v\n", err)
		return 1
	}

	programs, err := resolveBuildPrograms(remaining)
	if err != nil {
		fmt.Fprintf(os.Stderr, "able build: %v\n", err)
		return 1
	}
	if config.BinPath != "" && len(programs) > 1 {
		_, err := singleExecutable(programs)
		fmt.Fprintf(os.Stderr, "able build: --bin names one program, but %v\n", err)
		return 1
	}
	files := make([]string, len(programs))
	for i, program := range programs {
		files[i] = program.file
	}
	if err := readyProjects(files, config.Locked); err != nil {
		fmt.Fprintf(os.Stderr, "able build: %v\n", err)
		return 1
	}
	for _, program := range programs {
		build := runJVMBuild
		if config.Native {
			build = runNativeBuild
		}
		if config.Target == "clr" {
			build = runNetBuild
		}
		if code := build(config, program); code != 0 {
			return code
		}
	}
	return 0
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
		case arg == "--locked":
			config.Locked = true
		case arg == "--native":
			config.Native = true
		case arg == "--small":
			config.Small = true
		case arg == "--quick":
			config.Quick = true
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

// resolveBuildPrograms finds what to build: a source file, a manifest target,
// the program of a package or, without an argument in a project without
// targets, every program of the project. A program is named after its target,
// else after its package path (spec 15.1), else, outside a project, after its
// file.
func resolveBuildPrograms(args []string) ([]executable, error) {
	candidate := ""
	if len(args) > 0 {
		candidate = strings.TrimSpace(args[0])
	}
	manifest, err := loadManifestFrom(".")
	if err != nil {
		manifest = nil
		if !errors.Is(err, errManifestNotFound) {
			return nil, err
		}
		if !looksLikePathCandidate(candidate) {
			return nil, fmt.Errorf("no package.yml found; specify a target or entry file")
		}
	}
	if manifest != nil {
		if target := manifestTarget(manifest, candidate); target != nil {
			entry, err := resolveTargetMain(manifest, target)
			return []executable{{pkg: target.OriginalName, file: entry, target: true}}, err
		}
	}
	directory := existingDirectory(candidate)
	if directory != "" {
		if manifest, err = loadManifestFrom(directory); err != nil {
			return nil, err
		}
	}
	if candidate == "" || directory != "" || !looksLikePathCandidate(candidate) {
		programs, err := findExecutables(manifest, candidate)
		if err == nil && len(programs) == 0 {
			err = fmt.Errorf("unknown build target %q: not a target of package.yml or a package with a public fn main", candidate)
		}
		return programs, err
	}
	entry, err := filepath.Abs(candidate)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSuffix(filepath.Base(entry), filepath.Ext(entry))
	if _, err := loadManifestFrom(filepath.Dir(entry)); err == nil {
		if name, err = driver.SourcePackage(entry); err != nil {
			return nil, err
		}
	} else if !errors.Is(err, errManifestNotFound) {
		return nil, err
	}
	return []executable{{pkg: name, file: entry}}, nil
}

func defaultBuildOutputDir(program executable, config buildConfig) string {
	base := filepath.Dir(program.file)
	if envRoot := strings.TrimSpace(os.Getenv("ABLE_BUILD_ROOT")); envRoot != "" {
		base = envRoot
	} else if cwd, err := os.Getwd(); err == nil && cwd != "" {
		base = cwd
	}
	kind := "jvm"
	if config.Native {
		kind = "native"
	}
	if config.Target == "clr" {
		kind = "clr"
	}
	subdir := filepath.Join("target", kind)
	if config.WithTests {
		subdir = filepath.Join("target", "test", kind)
	}
	if program.target {
		subdir = filepath.Join(subdir, sanitizePathSegment(program.pkg))
	}
	return filepath.Join(base, subdir)
}

func printBuildUsage() {
	fmt.Fprintln(os.Stderr, "Usage:")
	fmt.Fprintln(os.Stderr, "  able build [options] [target | package | file.able]")
	fmt.Fprintln(os.Stderr, "Without an argument it builds the first target of package.yml or, when there are")
	fmt.Fprintln(os.Stderr, "none, every package that defines a public fn main. <name> is the target's name,")
	fmt.Fprintln(os.Stderr, "else the package path, such as app.tools; outside a project, the file's name.")
	fmt.Fprintln(os.Stderr, "Compiles with the Graal compiler to <out>/<name>.jar plus an executable")
	fmt.Fprintln(os.Stderr, "launcher <out>/<name>. (The legacy Go target is archived.)")
	fmt.Fprintln(os.Stderr, "Options:")
	fmt.Fprintln(os.Stderr, "      --native      write one executable file <out>/<name> that needs no Java and starts")
	fmt.Fprintln(os.Stderr, "                    in milliseconds. Building takes 20 seconds to 3 minutes and up to 5 GB of")
	fmt.Fprintln(os.Stderr, "                    memory, and needs GraalVM CE and gcc. Long computations take up")
	fmt.Fprintln(os.Stderr, "                    to twice as long as in the jar. A program that loads code at run")
	fmt.Fprintln(os.Stderr, "                    time (dyn, dynimport, values of unknown type) is refused.")
	fmt.Fprintln(os.Stderr, "      --small       with --native: a smaller and slower executable")
	fmt.Fprintln(os.Stderr, "      --quick       with --native: build faster, for a slower executable")
	fmt.Fprintln(os.Stderr, "  -o, --out <dir>   output directory (default: ./target/jvm[/<target>], or ./target/native)")
	fmt.Fprintln(os.Stderr, "      --bin <path>  launcher path (default: <out>/<name>); the jar is <path>.jar")
	fmt.Fprintln(os.Stderr, "      --target jvm  the JVM (default). clr is a trial of .NET for a few programs: it needs the")
	fmt.Fprintln(os.Stderr, "                    .NET 11 SDK, and refuses a program that uses what it cannot do yet")
	fmt.Fprintln(os.Stderr, "      --locked      fail when package.lock does not fit package.yml, instead of writing it")
	fmt.Fprintln(os.Stderr, "      --with-tests  include test modules in the build")
	fmt.Fprintln(os.Stderr, "      --bundle-runtime  put a private Java runtime in <out>/runtime (otherwise the")
	fmt.Fprintln(os.Stderr, "                    launcher uses the shared one in $ABLE_HOME/runtime)")
	fmt.Fprintln(os.Stderr, "      --no-typecheck  skip strict type checking")
}
