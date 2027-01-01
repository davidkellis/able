package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"able/interpreter-go/pkg/graal"
)

// `able build --native` makes one executable file with GraalVM's native-image:
// the compiler writes a jar for it (pkg/graal/native_image.go) and refuses a
// program that loads code at run time. See v12/design/native-executables.md.

// nativeImageOptions are the options for every executable. Metadata is exact:
// what it lacks is an error at run time, not a different answer.
func nativeImageOptions(config buildConfig, jar string) []string {
	options := []string{
		"--no-fallback", "--exact-reachability-metadata", "--color=never",
		"-H:+UnlockExperimentalVMOptions",
		"-H:-ParseRuntimeOptions", // the arguments are all the program's
		"-H:TrackDynamicAccess=path=" + jar,
		"-H:IncludeLocales=en", // the zones' names, whatever the builder's locale is
		// From its default of 128 MB the heap grows by collections of all that
		// lives. The memory is only taken when the program allocates that much.
		"-R:MinHeapSize=512m",
	}
	options = append(options, graal.NativeImageOptions...)
	switch {
	case config.Quick:
		return append(options, "-Ob")
	case config.Small:
		return append(options, "-Os")
	}
	// Able's functions check more than Java's and are still worth inlining.
	return append(options, "-O3", "-H:MaxNodesInTrivialMethod=80", "-H:MaxInvokesInTrivialMethod=4", "-H:MaxNodesInTrivialLeafMethod=120")
}

// nativeTools finds native-image and checks what it needs.
func nativeTools() (string, error) {
	home, err := javaHome()
	if err != nil {
		return "", fmt.Errorf("%v; install GraalVM Community Edition 25 and set JAVA_HOME to it", err)
	}
	if err := requireCommunityJDK(home); err != nil {
		return "", err
	}
	tool := filepath.Join(home, "bin", "native-image")
	if _, err := os.Stat(tool); err != nil {
		return "", fmt.Errorf("%s has no bin/native-image; set JAVA_HOME to a complete GraalVM Community Edition 25", home)
	}
	if _, err := exec.LookPath("gcc"); err != nil {
		return "", errors.New("--native needs a C compiler and the headers of zlib; install gcc and zlib-devel (Fedora) or build-essential and zlib1g-dev (Debian, Ubuntu)")
	}
	return tool, nil
}

func checkNativeOptions(config buildConfig) error {
	switch {
	case config.Target == "clr" && (config.Native || config.BundleRuntime):
		return errors.New("--native and --bundle-runtime are for the JVM target")
	case !config.Native && config.Small:
		return errors.New("--small needs --native")
	case !config.Native && config.Quick:
		return errors.New("--quick needs --native")
	case config.Small && config.Quick:
		return errors.New("choose --small or --quick")
	case config.Native && config.BundleRuntime:
		return errors.New("--bundle-runtime is for jars; a native executable needs no Java runtime")
	}
	return nil
}

func runNativeBuild(config buildConfig, program executable) int {
	if err := buildNative(config, program); err != nil {
		var stopped interruptedError
		if errors.As(err, &stopped) {
			return int(stopped)
		}
		var reported reportedError
		if !errors.As(err, &reported) {
			fmt.Fprintf(os.Stderr, "able build: %v\n", err)
		}
		return 1
	}
	return 0
}

// reportedError is a failure that the compiler has printed already.
type reportedError struct{}

func (reportedError) Error() string { return "compilation failed" }

// interruptedError is the exit status after a signal such as Ctrl-C.
type interruptedError int

func (interruptedError) Error() string { return "interrupted" }

func buildNative(config buildConfig, program executable) error {
	tool, err := nativeTools()
	if err != nil {
		return err
	}
	target := config.BinPath
	if target == "" {
		outputDir := config.OutputDir
		if outputDir == "" {
			outputDir = defaultBuildOutputDir(program, config)
		}
		target = filepath.Join(outputDir, sanitizePathSegment(program.pkg))
	}
	if target, err = filepath.Abs(target); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	// Beside the target, so that the finished file is only renamed.
	dir, err := os.MkdirTemp(filepath.Dir(target), ".able-native-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	jar, image := filepath.Join(dir, "program.jar"), filepath.Join(dir, "program")
	check := "strict"
	if config.SkipTypecheck {
		check = "off"
	}
	args := []string{"-quiet", "-native", "-typecheck", check, "-o", jar}
	if config.WithTests {
		args = append(args, "-with-tests")
	}
	if code := graal.Run(append(args, program.file)); code != 0 {
		return reportedError{}
	}
	started := time.Now()
	command := exec.Command(tool, append(nativeImageOptions(config, jar), "-jar", jar, "-o", image)...)
	command.Dir = dir
	log := target + ".native-image.log"
	if err := runNativeImage(command, log, filepath.Base(target)); err != nil {
		return err
	}
	if err := checkHostCode(jar, dir); err != nil {
		return err
	}
	if err := os.Rename(image, target); err != nil {
		return err
	}
	size := int64(0)
	if info, err := os.Stat(target); err == nil {
		size = info.Size()
	}
	fmt.Fprintf(os.Stdout, "built %s (%.1f MB, %.0f s)\n", target, float64(size)/1e6, time.Since(started).Seconds())
	return nil
}

// runNativeImage runs the image builder and shows its progress in one line.
// What it prints is kept in log only when it fails.
func runNativeImage(command *exec.Cmd, log, name string) error {
	var output bytes.Buffer
	progress := newBuildProgress(os.Stderr, "able build: making "+name)
	command.Stdout = io.MultiWriter(&output, progress)
	command.Stderr = command.Stdout
	code, err := runForwardingSignals(command)
	progress.done()
	if err != nil {
		return err
	}
	switch code {
	case 0:
		return nil
	case 128 + int(syscall.SIGHUP), 128 + int(syscall.SIGINT), 128 + int(syscall.SIGTERM):
		return interruptedError(code)
	}
	if err := os.WriteFile(log, output.Bytes(), 0o644); err != nil {
		return fmt.Errorf("native-image failed: %s", nativeImageFailure(output.String()))
	}
	return fmt.Errorf("native-image failed: %s\nIts output is in %s", nativeImageFailure(output.String()), log)
}

// nativeImageFailure finds the reason in the output of native-image.
func nativeImageFailure(output string) string {
	if strings.Contains(output, "cannot find -lz") {
		return "the linker does not find zlib; install zlib-devel (Fedora) or zlib1g-dev (Debian, Ubuntu)"
	}
	if strings.Contains(output, "OutOfMemoryError") || strings.Contains(output, "GC overhead") {
		return "not enough memory; it needs 1 to 5 GB. --quick needs the least"
	}
	lines := strings.Split(output, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if line := strings.TrimSpace(lines[i]); strings.HasPrefix(line, "> ") || strings.HasPrefix(line, "Error: ") || strings.HasPrefix(line, "Fatal error: ") {
			return strings.TrimPrefix(strings.TrimPrefix(line, "> "), "Error: ")
		}
	}
	return "no reason given"
}

// buildProgress reads the stages that native-image prints.
type buildProgress struct {
	mu       sync.Mutex
	out      *os.File
	what     string
	stage    string
	rest     []byte
	started  time.Time
	stop     chan struct{}
	stopped  sync.WaitGroup
	terminal bool
}

var buildStage = regexp.MustCompile(`^\[(\d+/\d+)\] ([A-Z][a-z ]+)\.\.\.`)

func newBuildProgress(out *os.File, what string) *buildProgress {
	p := &buildProgress{out: out, what: what, started: time.Now(), stop: make(chan struct{})}
	if info, err := out.Stat(); err == nil {
		p.terminal = info.Mode()&os.ModeCharDevice != 0
	}
	if !p.terminal {
		fmt.Fprintln(out, what+"; this takes 20 seconds to 3 minutes")
		return p
	}
	p.stopped.Add(1)
	go func() {
		defer p.stopped.Done()
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			p.show()
			select {
			case <-ticker.C:
			case <-p.stop:
				return
			}
		}
	}()
	return p
}

func (p *buildProgress) show() {
	p.mu.Lock()
	defer p.mu.Unlock()
	fmt.Fprintf(p.out, "\r\x1b[K%s, %d s%s", p.what, int(time.Since(p.started).Seconds()), p.stage)
}

func (p *buildProgress) Write(text []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.rest = append(p.rest, text...)
	for {
		line, rest, found := bytes.Cut(p.rest, []byte("\n"))
		if match := buildStage.FindSubmatch(line); match != nil {
			p.stage = fmt.Sprintf(" (%s %s)", match[1], strings.ToLower(string(match[2])))
		}
		if !found {
			return len(text), nil
		}
		p.rest = rest
	}
}

func (p *buildProgress) done() {
	if p.terminal {
		close(p.stop)
		p.stopped.Wait()
		fmt.Fprint(p.out, "\r\x1b[K")
	}
}

// checkHostCode refuses Java code of the program that finds classes, methods,
// fields or resources by names which native-image could not work out. The
// executable would fail there.
func checkHostCode(jar, dir string) error {
	places, err := hostCodePlaces(jar)
	if err != nil || len(places) == 0 {
		return err
	}
	calls, err := dynamicCalls(filepath.Join(dir, "dynamic-access"))
	if err != nil {
		return err
	}
	var found []string
	for _, call := range calls {
		at := places[call.file+"\t"+call.method]
		if at == "" {
			at = places[call.file+"\t*"]
		}
		if at != "" {
			found = append(found, fmt.Sprintf("%s calls %s in Java code with a name that is known only at run time.", at, call.target))
		}
	}
	if len(found) == 0 {
		return nil
	}
	slices.Sort(found)
	return errors.New(strings.Join(slices.Compact(found), "\n") +
		"\nA native executable must list such names (see README, Native executables). Build without --native.")
}

// hostCodePlaces reads where the program's Java code comes from.
func hostCodePlaces(jar string) (map[string]string, error) {
	archive, err := zip.OpenReader(jar)
	if err != nil {
		return nil, err
	}
	defer archive.Close()
	file, err := archive.Open(graal.NativeHostCodePath)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	defer file.Close()
	places := map[string]string{}
	for lines := bufio.NewScanner(file); lines.Scan(); {
		if row := strings.Split(lines.Text(), "\t"); len(row) == 3 {
			places[row[0]+"\t"+row[1]] = row[2]
		}
	}
	return places, nil
}

type dynamicCall struct{ target, method, file string }

// javaFrame is a stack frame as native-image writes it.
var javaFrame = regexp.MustCompile(`^(?:.*/)?([\w.$]+)\.([\w$<>]+)\(([\w$]+\.java):\d+\)$`)

// dynamicCalls reads the calls that native-image found to depend on names it
// does not know: JSON objects from the method called to its callers.
func dynamicCalls(dir string) ([]dynamicCall, error) {
	var calls []dynamicCall
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) {
			return nil // it found none
		}
		if err != nil || entry.IsDir() || filepath.Ext(path) != ".json" {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var callers map[string][]string
		if err := json.Unmarshal(body, &callers); err != nil {
			return fmt.Errorf("%s: %w", filepath.Base(path), err)
		}
		for target, frames := range callers {
			target, _, _ = strings.Cut(target, "(")
			for _, frame := range frames {
				if at := javaFrame.FindStringSubmatch(frame); at != nil {
					calls = append(calls, dynamicCall{strings.ReplaceAll(target, "#", "."), at[2], at[3]})
				}
			}
		}
		return nil
	})
	return calls, err
}
