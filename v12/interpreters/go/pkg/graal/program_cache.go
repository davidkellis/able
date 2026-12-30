package graal

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"able/interpreter-go/internal/moduleenv"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/parser"
)

const (
	programCacheFormat = "able-graal-program-v1"
	programCacheSize   = 40
)

// CompileProgram compiles entry for `able run` and returns the jar to run and
// an exit code. A program compiled before from the same sources by the same
// compiler is taken from the user's cache; ABLE_RUN_CACHE=off disables that.
// dir receives the jar of a program that is not cached.
func CompileProgram(entry, dir string, options []string) (string, int) {
	cached := programCachePath(entry, options)
	if cached != "" {
		if _, err := os.Stat(cached); err == nil {
			now := time.Now()
			_ = os.Chtimes(cached, now, now) // eviction removes the least recently used
			return cached, 0
		}
	}
	jar := filepath.Join(dir, "program.jar")
	checkerSpoke = false
	args := append([]string{"-quiet", "-o", jar}, options...)
	if code := Run(append(args, entry)); code != 0 {
		return "", code
	}
	// A cached program would not repeat the checker's warnings. The sources
	// may also have changed while they were being compiled.
	if cached != "" && !checkerSpoke && programCachePath(entry, options) == cached {
		storeProgram(jar, cached)
	}
	return jar, 0
}

// checkerSpoke records that the source checker printed a diagnostic.
var checkerSpoke bool

// programCachePath names the jar by everything that determines it, or returns
// "" when that cannot be established.
func programCachePath(entry string, options []string) string {
	if strings.EqualFold(os.Getenv("ABLE_RUN_CACHE"), "off") {
		return ""
	}
	paths, err := moduleenv.EntrySearchPaths(entry)
	if err != nil {
		return ""
	}
	sources, err := driver.SourceFingerprint(entry, paths)
	if err != nil {
		return ""
	}
	compiler, err := os.Executable()
	if err != nil {
		return ""
	}
	info, err := os.Stat(compiler)
	if err != nil {
		return ""
	}
	hash := sha256.New()
	fmt.Fprintf(hash, "%s\n%x\n%q %d %d\n%q\n", programCacheFormat, sources, compiler, info.Size(), info.ModTime().UnixNano(), options)
	if javac := findJavac(); javac != "" {
		identity, err := javacCacheIdentity(javac)
		if err != nil {
			return ""
		}
		fmt.Fprintf(hash, "%q %q\n", javac, identity)
	}
	environment := os.Environ()
	sort.Strings(environment)
	for _, variable := range environment {
		if name, _, _ := strings.Cut(variable, "="); strings.HasPrefix(name, "ABLE") || strings.HasPrefix(name, "JAVA") || strings.HasPrefix(name, "JDK_") || name == "_JAVA_OPTIONS" || name == "CLASSPATH" {
			fmt.Fprintf(hash, "%q\n", variable)
		}
	}
	root := cacheRoot()
	if root == "" {
		return ""
	}
	return filepath.Join(root, "programs", hex.EncodeToString(hash.Sum(nil))+".jar")
}

// cacheRoot is the directory of the compiler's caches, "" without one.
func cacheRoot() string {
	if root := os.Getenv("ABLEGRAAL_RUNTIME_CACHE"); root != "" {
		return root
	}
	root, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(root, "able", "graal")
}

// StoreParsedLibraries keeps the syntax trees of library files between
// compilations. A tree depends on the source and on the compiler only.
func StoreParsedLibraries() {
	parser.StoreModules(func() string {
		root := cacheRoot()
		compiler, err := compilerHash()
		if root == "" || err != nil || strings.EqualFold(os.Getenv("ABLE_PARSE_CACHE"), "off") {
			return ""
		}
		return filepath.Join(root, "parsed", compiler)
	})
}

// storeProgram copies a jar into the cache; a failure only costs a later
// compilation.
func storeProgram(jar, cached string) {
	body, err := os.ReadFile(jar)
	if err != nil || os.MkdirAll(filepath.Dir(cached), 0o700) != nil {
		return
	}
	file, err := os.CreateTemp(filepath.Dir(cached), ".program-*.tmp")
	if err != nil {
		return
	}
	defer os.Remove(file.Name())
	_, err = file.Write(body)
	if closeErr := file.Close(); err != nil || closeErr != nil || os.Rename(file.Name(), cached) != nil {
		return
	}
	evictPrograms(filepath.Dir(cached))
}

func evictPrograms(dir string) {
	jars, err := filepath.Glob(filepath.Join(dir, "*.jar"))
	if err != nil || len(jars) <= programCacheSize {
		return
	}
	used := map[string]time.Time{}
	for _, jar := range jars {
		if info, err := os.Stat(jar); err == nil {
			used[jar] = info.ModTime()
		}
	}
	sort.Slice(jars, func(i, j int) bool { return used[jars[i]].After(used[jars[j]]) })
	for _, jar := range jars[programCacheSize:] {
		_ = os.Remove(jar)
	}
}
