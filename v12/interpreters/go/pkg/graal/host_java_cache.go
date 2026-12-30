package graal

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// Java extern adapters are compiled by a JVM compiler in every compiler
// process, including each dynamic compilation request. Their output is a pure
// function of the adapter sources, the compiler and its options, and the
// classpath entries javac can observe. The cache key covers each of those.
//
// The observable classpath is computed, not guessed: every class whose
// top-level name is spelled in the sources (javac resolves simple names by
// lookup, so these may shadow or satisfy a name), every class an included
// class file mentions, and every member and enclosing class of those. javac
// compiles against exactly that subset, so the cached bytes are what javac
// produces from the keyed inputs. If the subset is ever insufficient javac
// fails and the full classpath compile runs uncached, as before.
const hostJavaCacheFormat = "able-graal-host-java-v1"

const hostJavaKeyEntry = "META-INF/able-host-java.key"

type hostJavaCompiler struct {
	command string
	options []string
}

func compileHostJava(classes hostClasspath, sources map[string][]byte) (map[string][]byte, error) {
	command, options, err := javaExternCompiler()
	if err != nil {
		return nil, err
	}
	compiler := hostJavaCompiler{command, options}
	path, key, deps, cacheErr := hostJavaCachePath(compiler, classes, sources)
	if cacheErr == nil {
		if output, err := readHostJavaCache(path, key, sources); err == nil {
			return output, nil
		}
		if output, err := compiler.compile(deps, sources); err == nil {
			// An unavailable cache must not turn a successful compile into failure.
			_ = writeHostJavaCache(path, key, output)
			return output, nil
		}
	}
	all, err := classes.all()
	if err != nil {
		return nil, err
	}
	return compiler.compile(all, sources)
}

func (compiler hostJavaCompiler) compile(classes map[string][]byte, sources map[string][]byte) (map[string][]byte, error) {
	dir, err := os.MkdirTemp("", "able-java-extern")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	input, output := filepath.Join(dir, "input.jar"), filepath.Join(dir, "output")
	// JVM names may exceed the filesystem's per-component limit. The existing
	// class-file backend supports those names inside archives; keep that ABI.
	classpath, err := jarBytes(classes)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(input, classpath, 0o644); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(output, 0o755); err != nil {
		return nil, err
	}
	var paths []string
	for _, name := range sortedKeys(sources) {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, sources[name], 0o644); err != nil {
			return nil, err
		}
		paths = append(paths, path)
	}
	args := append(append([]string(nil), compiler.options...), "-proc:none", "-classpath", input, "-d", output)
	args = append(args, paths...)
	if result, err := toolOutput(exec.Command(compiler.command, args...)); err != nil {
		return nil, fmt.Errorf("Java extern compilation: %w\n%s", err, result)
	}
	compiled := map[string][]byte{}
	err = filepath.WalkDir(output, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() || !strings.HasSuffix(path, ".class") {
			return walkErr
		}
		name, err := filepath.Rel(output, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		compiled[filepath.ToSlash(name)] = data
		return err
	})
	return compiled, err
}

func sortedKeys[V any](values map[string]V) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func hostJavaCachePath(compiler hostJavaCompiler, classes hostClasspath, sources map[string][]byte) (string, string, map[string][]byte, error) {
	deps, err := hostJavaDependencies(classes, sources)
	if err != nil {
		return "", "", nil, err
	}
	digest := sha256.New()
	put := func(value []byte) { _, _ = fmt.Fprintf(digest, "%d:", len(value)); _, _ = digest.Write(value) }
	put([]byte(hostJavaCacheFormat))
	if err := putExecutableIdentity(put, compiler.command); err != nil {
		return "", "", nil, err
	}
	put([]byte(fmt.Sprint(len(compiler.options))))
	for _, option := range compiler.options {
		put([]byte(option))
		// A compiler supplied as a file option (ecj.jar) is part of its identity.
		if info, err := os.Stat(option); err == nil && info.Mode().IsRegular() {
			body, err := os.ReadFile(option)
			if err != nil {
				return "", "", nil, err
			}
			put(body)
		}
	}
	for _, name := range []string{"JAVA_TOOL_OPTIONS", "JDK_JAVA_OPTIONS", "JDK_JAVAC_OPTIONS", "_JAVA_OPTIONS", "CLASSPATH"} {
		put([]byte(name))
		put([]byte(os.Getenv(name)))
	}
	put([]byte(fmt.Sprint(len(sources))))
	for _, name := range sortedKeys(sources) {
		put([]byte(name))
		put(sources[name])
	}
	put([]byte(fmt.Sprint(len(deps))))
	for _, name := range sortedKeys(deps) {
		put([]byte(name))
		put(deps[name])
	}
	key := hex.EncodeToString(digest.Sum(nil))
	return filepath.Join(hostJavaCacheRoot(), key+".jar"), key, deps, nil
}

// putExecutableIdentity keys a JVM tool by its resolved launcher and the JDK
// build behind it, as the runtime class cache does.
func putExecutableIdentity(put func([]byte), command string) error {
	resolved, err := exec.LookPath(command)
	if err != nil {
		return err
	}
	resolved, err = filepath.EvalSymlinks(resolved)
	if err != nil {
		return err
	}
	launcher, err := os.ReadFile(resolved)
	if err != nil {
		return err
	}
	version, err := javacCacheIdentity(resolved)
	if err != nil {
		return err
	}
	put([]byte(resolved))
	put(launcher)
	put(version)
	return nil
}

func hostJavaCacheRoot() string {
	if root := os.Getenv("ABLEGRAAL_HOST_JAVA_CACHE"); root != "" {
		return root
	}
	if root := os.Getenv("ABLEGRAAL_RUNTIME_CACHE"); root != "" {
		return filepath.Join(root, "host-java")
	}
	root, err := os.UserCacheDir()
	if err != nil {
		return filepath.Join(os.TempDir(), "able-graal-host-java-"+fmt.Sprint(os.Getuid()))
	}
	return filepath.Join(root, "able", "graal", "host-java")
}

func readHostJavaCache(path, key string, sources map[string][]byte) (map[string][]byte, error) {
	archive, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer archive.Close()
	classes := map[string][]byte{}
	matched := false
	for _, entry := range archive.File {
		if entry.UncompressedSize64 > 16<<20 {
			return nil, fmt.Errorf("oversized host Java cache entry")
		}
		reader, err := entry.Open()
		if err != nil {
			return nil, err
		}
		body, err := io.ReadAll(io.LimitReader(reader, (16<<20)+1))
		closeErr := reader.Close()
		if err != nil || closeErr != nil || len(body) > 16<<20 {
			return nil, fmt.Errorf("invalid host Java cache data")
		}
		if entry.Name == hostJavaKeyEntry {
			matched = string(body) == key
			continue
		}
		if !strings.HasSuffix(entry.Name, ".class") || !bytes.HasPrefix(body, []byte{0xca, 0xfe, 0xba, 0xbe}) {
			return nil, fmt.Errorf("invalid host Java cache class")
		}
		classes[entry.Name] = body
	}
	if !matched {
		return nil, fmt.Errorf("host Java cache identity mismatch")
	}
	for name := range sources {
		if _, ok := classes["able/prog/"+strings.TrimSuffix(name, ".java")+".class"]; !ok {
			return nil, fmt.Errorf("incomplete host Java cache")
		}
	}
	return classes, nil
}

func writeHostJavaCache(path, key string, classes map[string][]byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".host-java-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	archive := zip.NewWriter(file)
	for _, name := range append(sortedKeys(classes), hostJavaKeyEntry) {
		body := classes[name]
		if name == hostJavaKeyEntry {
			body = []byte(key)
		}
		entry, err := archive.Create(name)
		if err != nil {
			return err
		}
		if _, err := entry.Write(body); err != nil {
			return err
		}
	}
	if err := archive.Close(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
