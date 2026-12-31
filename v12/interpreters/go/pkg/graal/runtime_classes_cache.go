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

const runtimeCacheFormat = "able-graal-runtime-v4:-source=21:-target=21:-proc:none"

func compileDynClasses(image bool) (map[string][]byte, error) {
	javac := findJavac()
	if javac == "" {
		return nil, fmt.Errorf("javac is required to build the dynamic runtime")
	}
	nativeABI, err := nativeOSDigest(javac)
	if err != nil {
		return nil, err
	}
	variant := []string{nativeABI}
	if image {
		variant = append(variant, "native executable")
	}
	path, key, cacheErr := runtimeClassesCachePath(javac, variant...)
	if cacheErr == nil {
		if classes, err := readRuntimeClassesCache(path, key); err == nil {
			return classes, nil
		}
	}
	classes, err := compileDynClassesUncached(javac, image)
	if err != nil {
		return nil, err
	}
	if cacheErr == nil {
		// An unavailable cache must not turn a successful compile into failure.
		_ = writeRuntimeClassesCache(path, key, classes)
	}
	return classes, nil
}

func runtimeClassesCachePath(javac string, nativeABI ...string) (string, string, error) {
	resolved, err := exec.LookPath(javac)
	if err != nil {
		return "", "", err
	}
	resolved, err = filepath.EvalSymlinks(resolved)
	if err != nil {
		return "", "", err
	}
	launcher, err := os.ReadFile(resolved)
	if err != nil {
		return "", "", err
	}
	version, err := javacCacheIdentity(resolved)
	if err != nil {
		return "", "", err
	}
	hash := sha256.New()
	put := func(value []byte) { _, _ = fmt.Fprintf(hash, "%d:", len(value)); _, _ = hash.Write(value) }
	put([]byte(runtimeCacheFormat))
	put(nativeOSSource)
	for _, abi := range nativeABI {
		put([]byte(abi))
	}
	put([]byte(resolved))
	put(launcher)
	put(version)
	for _, name := range []string{"JAVA_TOOL_OPTIONS", "JDK_JAVA_OPTIONS", "JDK_JAVAC_OPTIONS", "_JAVA_OPTIONS", "CLASSPATH"} {
		put([]byte(name))
		put([]byte(os.Getenv(name)))
	}
	entries, err := dynSources.ReadDir("dynruntime")
	if err != nil {
		return "", "", err
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".java") {
			continue
		}
		data, err := dynSources.ReadFile("dynruntime/" + entry.Name())
		if err != nil {
			return "", "", err
		}
		put([]byte(entry.Name()))
		put(data)
	}
	key := hex.EncodeToString(hash.Sum(nil))
	root := os.Getenv("ABLEGRAAL_RUNTIME_CACHE")
	if root == "" {
		root, err = os.UserCacheDir()
		if err != nil {
			return "", "", err
		}
		root = filepath.Join(root, "able", "graal", "runtime")
	}
	return filepath.Join(root, key+".jar"), key, nil
}

func javacCacheIdentity(javac string) ([]byte, error) {
	// Installed JDKs identify their build in release and place compiler/runtime
	// modules beside it. Avoid starting a JVM merely to check a cache hit.
	root := filepath.Dir(filepath.Dir(javac))
	release, releaseErr := os.ReadFile(filepath.Join(root, "release"))
	modules, modulesErr := os.Stat(filepath.Join(root, "lib", "modules"))
	if releaseErr == nil && modulesErr == nil {
		identity := fmt.Sprintf("jdk-release:%s\nmodules:%d:%d", release, modules.Size(), modules.ModTime().UnixNano())
		return []byte(identity), nil
	}
	// Custom launchers may select a JDK elsewhere; ask that launcher instead.
	return toolOutput(exec.Command(javac, "-version"))
}

func readRuntimeClassesCache(path, key string) (map[string][]byte, error) {
	archive, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer archive.Close()
	classes := map[string][]byte{}
	matched := false
	var inventory []string
	for _, entry := range archive.File {
		if entry.UncompressedSize64 > 16<<20 {
			return nil, fmt.Errorf("oversized runtime cache entry")
		}
		reader, err := entry.Open()
		if err != nil {
			return nil, err
		}
		body, err := io.ReadAll(io.LimitReader(reader, (16<<20)+1))
		closeErr := reader.Close()
		if err != nil || closeErr != nil || len(body) > 16<<20 {
			return nil, fmt.Errorf("invalid runtime cache data")
		}
		if entry.Name == "META-INF/able-runtime.key" {
			identity, names, _ := strings.Cut(string(body), "\n")
			matched = identity == key
			inventory = strings.Fields(names)
			continue
		}
		if !runtimeJavaClass(entry.Name) || !bytes.HasPrefix(body, []byte{0xca, 0xfe, 0xba, 0xbe}) {
			return nil, fmt.Errorf("invalid runtime cache class")
		}
		classes[entry.Name] = body
	}
	if !matched {
		return nil, fmt.Errorf("runtime cache identity mismatch")
	}
	// The writer lists every class it stored, nested ones included.
	if len(inventory) != len(classes) {
		return nil, fmt.Errorf("incomplete runtime cache")
	}
	for _, name := range inventory {
		if _, ok := classes[name]; !ok {
			return nil, fmt.Errorf("incomplete runtime cache")
		}
	}
	for _, source := range runtimeJavaSources {
		if _, ok := classes["able/prog/"+strings.TrimSuffix(source, ".java")+".class"]; !ok {
			return nil, fmt.Errorf("incomplete runtime cache")
		}
	}
	return classes, nil
}

func writeRuntimeClassesCache(path, key string, classes map[string][]byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".runtime-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	archive := zip.NewWriter(file)
	names := make([]string, 0, len(classes)+1)
	for name := range classes {
		names = append(names, name)
	}
	sort.Strings(names)
	manifest := key + "\n" + strings.Join(names, "\n")
	names = append(names, "META-INF/able-runtime.key")
	for _, name := range names {
		body := classes[name]
		if name == "META-INF/able-runtime.key" {
			body = []byte(manifest)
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

// Cache admission follows the source inventory, including every nested helper.
func runtimeJavaClass(name string) bool {
	if !strings.HasSuffix(name, ".class") {
		return false
	}
	for _, source := range runtimeJavaSources {
		base := "able/prog/" + strings.TrimSuffix(source, ".java")
		if name == base+".class" || strings.HasPrefix(name, base+"$") {
			return true
		}
	}
	return false
}
