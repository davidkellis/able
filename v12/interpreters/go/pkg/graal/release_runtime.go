package graal

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"able/interpreter-go/internal/moduleenv"
	"able/interpreter-go/internal/releaseassets"
)

// ExportReleaseRuntime writes the precompiled support classes and native
// runtime used by the release builder.
func ExportReleaseRuntime(path string) error {
	classes, err := ensureDynClasses()
	if err != nil {
		return err
	}
	jar, err := jarBytes(classes)
	if err != nil {
		return err
	}
	return os.WriteFile(path, jar, 0o644)
}

func embeddedRuntimeClasses() (map[string][]byte, error) {
	data, err := releaseassets.Runtime()
	if err != nil {
		return nil, err
	}
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	classes := make(map[string][]byte, len(archive.File))
	for _, member := range archive.File {
		if member.Name == "META-INF/MANIFEST.MF" {
			continue
		}
		reader, err := member.Open()
		if err != nil {
			return nil, err
		}
		body, err := io.ReadAll(reader)
		reader.Close()
		if err != nil {
			return nil, err
		}
		classes[member.Name] = body
	}
	return classes, nil
}

// An embedded program and a later compilation resolve the same bundled
// declarations from different install directories. Preserve their provenance
// using the bundled source path and bytes, leaving user sources path-owned.
var releaseDeclarationPath = func() func(string) string {
	if !releaseassets.Available() {
		return func(path string) string { return path }
	}
	root := sync.OnceValues(moduleenv.ReleaseRoot)
	var paths sync.Map
	return func(path string) string {
		if !filepath.IsAbs(path) {
			return path
		}
		installed, err := root()
		if err != nil {
			return path
		}
		rel, err := filepath.Rel(installed, path)
		if err != nil {
			return path
		}
		rel = filepath.ToSlash(rel)
		if !strings.HasPrefix(rel, "stdlib/src/") && !strings.HasPrefix(rel, "kernel/src/") {
			return path
		}
		if known, ok := paths.Load(path); ok {
			return known.(string)
		}
		digest, err := codeContextFileHash(path)
		if err != nil {
			return path
		}
		identity := "able-release:" + rel + ":" + digest
		paths.Store(path, identity)
		return identity
	}
}()

// sourceDirectory is where a retained program was first compiled; "" means the
// current directory.
var sourceDirectory string

func currentSourceDirectory() string {
	if sourceDirectory != "" {
		return sourceDirectory
	}
	directory, _ := os.Getwd()
	return directory
}

// declarationPath is the path that identifies a declaration's file. It does not
// depend on how the command line spelled the path: a package loaded from source
// at run time declares the same types as the program.
func declarationPath(path string) string {
	if path != "" && !filepath.IsAbs(path) {
		path = filepath.Join(currentSourceDirectory(), path)
	}
	return releaseDeclarationPath(path)
}
