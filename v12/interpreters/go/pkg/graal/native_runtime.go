package graal

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

//go:embed dynruntime/native_os.c
var nativeOSSource []byte

const nativeOSResource = "META-INF/able-native/libableos.so"

var nativeOSOnce sync.Once
var nativeOSBinary []byte
var nativeOSError error

func nativeOSLibrary(javac string) ([]byte, error) {
	nativeOSOnce.Do(func() { nativeOSBinary, nativeOSError = buildNativeOSLibrary(javac) })
	return nativeOSBinary, nativeOSError
}

func buildNativeOSLibrary(javac string) ([]byte, error) {
	if runtime.GOOS != "linux" {
		return nil, nil
	}
	compiler := os.Getenv("ABLEGRAAL_CC")
	if compiler == "" {
		compiler = "cc"
	}
	compiler, err := exec.LookPath(compiler)
	if err != nil {
		return nil, fmt.Errorf("POSIX runtime requires a C compiler: %w", err)
	}
	compiler, err = filepath.EvalSymlinks(compiler)
	if err != nil {
		return nil, err
	}
	launcher, err := os.ReadFile(compiler)
	if err != nil {
		return nil, err
	}
	resolved, err := exec.LookPath(javac)
	if err != nil {
		return nil, err
	}
	resolved, err = filepath.EvalSymlinks(resolved)
	if err != nil {
		return nil, err
	}
	include := filepath.Join(filepath.Dir(filepath.Dir(resolved)), "include")
	if configured := os.Getenv("ABLEGRAAL_JNI_HOME"); configured != "" {
		include = filepath.Join(configured, "include")
	}
	if _, err := os.Stat(filepath.Join(include, "jni.h")); err != nil {
		// A configured javac may be a launcher wrapper. Ask its VM for the
		// actual home rather than guessing a different installed JDK.
		properties, queryErr := toolOutput(exec.Command(javac, "-version", "-J-XshowSettings:properties"))
		if queryErr != nil {
			return nil, fmt.Errorf("resolve JNI headers: %w\n%s", queryErr, properties)
		}
		for _, line := range strings.Split(string(properties), "\n") {
			key, value, found := strings.Cut(strings.TrimSpace(line), "=")
			if found && strings.TrimSpace(key) == "java.home" {
				include = filepath.Join(strings.TrimSpace(value), "include")
			}
		}
	}
	flags := []string{"-std=c11", "-D_GNU_SOURCE", "-I", include, "-I", filepath.Join(include, "linux")}
	// Hash and compile the exact preprocessed input. This captures transitive
	// system/JNI headers and avoids a header-change race between the two steps.
	args := append(append([]string{}, flags...), "-E", "-P", "-x", "c", "-")
	preprocess := exec.Command(compiler, args...)
	preprocess.Stdin = bytes.NewReader(nativeOSSource)
	var preprocessed, diagnostics bytes.Buffer
	preprocess.Stdout, preprocess.Stderr = &preprocessed, &diagnostics
	err = runTool(preprocess)
	input := preprocessed.Bytes()
	if err != nil {
		return nil, fmt.Errorf("preprocess POSIX runtime: %w\n%s", err, diagnostics.String())
	}
	version, err := toolOutput(exec.Command(compiler, "--version"))
	if err != nil {
		return nil, fmt.Errorf("C compiler identity: %w", err)
	}
	hash := sha256.New()
	hash.Write([]byte("able-posix-v1:-O2:-fPIC:-shared"))
	hash.Write(launcher)
	hash.Write(version)
	hash.Write(input)
	for _, name := range []string{"LIBRARY_PATH", "COMPILER_PATH", "GCC_EXEC_PREFIX", "LD_RUN_PATH", "SOURCE_DATE_EPOCH"} {
		hash.Write([]byte(name + "=" + os.Getenv(name) + "\n"))
	}
	key := hex.EncodeToString(hash.Sum(nil))
	cache := os.Getenv("ABLEGRAAL_RUNTIME_CACHE")
	if cache == "" {
		if root, e := os.UserCacheDir(); e == nil {
			cache = filepath.Join(root, "able", "graal", "runtime")
		}
	}
	var cacheFile string
	if cache != "" {
		cacheFile = filepath.Join(cache, "native", key+".so")
		if data, e := os.ReadFile(cacheFile); e == nil {
			var metadata struct {
				SHA256 string `json:"sha256"`
			}
			body, e := os.ReadFile(cacheFile + ".json")
			digest := sha256.Sum256(data)
			if e == nil && json.Unmarshal(body, &metadata) == nil && metadata.SHA256 == hex.EncodeToString(digest[:]) && bytes.HasPrefix(data, []byte{0x7f, 'E', 'L', 'F'}) {
				return data, nil
			}
		}
	}
	directory, err := os.MkdirTemp("", "able-native-runtime-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(directory)
	path := filepath.Join(directory, "kernel.i")
	if err := os.WriteFile(path, input, 0600); err != nil {
		return nil, err
	}
	output := filepath.Join(directory, "libableos.so")
	command := exec.Command(compiler, "-std=c11", "-O2", "-fPIC", "-shared", "-Werror=implicit-function-declaration", path, "-o", output)
	if data, err := toolOutput(command); err != nil {
		return nil, fmt.Errorf("compile POSIX runtime: %w\n%s", err, data)
	}
	data, err := os.ReadFile(output)
	if err != nil {
		return nil, err
	}
	if cacheFile != "" && os.MkdirAll(filepath.Dir(cacheFile), 0700) == nil {
		digest := sha256.Sum256(data)
		metadata, _ := json.Marshal(map[string]string{"sha256": hex.EncodeToString(digest[:]), "input_key": key, "compiler": compiler, "compiler_version": strings.TrimSpace(string(version))})
		_ = writeNativeCacheFile(cacheFile, data)
		_ = writeNativeCacheFile(cacheFile+".json", metadata)
	}
	return data, nil
}

func writeNativeCacheFile(path string, data []byte) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".native-*")
	if err != nil {
		return err
	}
	name := file.Name()
	defer os.Remove(name)
	if _, err = file.Write(data); err != nil {
		file.Close()
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}

func nativeOSDigest(javac string) (string, error) {
	data, err := nativeOSLibrary(javac)
	if err != nil || len(data) == 0 {
		return "", err
	}
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:]), nil
}
