package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/parser"
)

// executable is a package that defines a public `fn main` (spec 15.1).
type executable struct {
	pkg    string // the name of the program: its package path or its target
	file   string // the file defining main
	target bool   // named by a manifest target
}

// projectSources returns the packages of the source tree at root, without
// those of a project nested in it (a directory with its own package.yml).
func projectSources(root string, withTests bool) ([]driver.PackageSource, error) {
	packages, err := driver.DiscoverPackages([]driver.SearchPath{{Path: root}}, withTests)
	if err != nil {
		return nil, err
	}
	var own []driver.PackageSource
	for _, pkg := range packages {
		var files []string
		for _, file := range pkg.Files {
			if fileRoot, err := driver.SourceRoot(file); err == nil && (fileRoot == root || !underManifest(fileRoot)) {
				files = append(files, file)
			}
		}
		if len(files) > 0 {
			own = append(own, driver.PackageSource{Name: pkg.Name, Files: files})
		}
	}
	return own, nil
}

func underManifest(root string) bool {
	_, err := os.Stat(filepath.Join(root, "package.yml"))
	return err == nil
}

// projectExecutables finds the packages of a project that define a program.
func projectExecutables(manifest *driver.Manifest) ([]executable, error) {
	packages, err := projectSources(filepath.Dir(manifest.Path), false)
	if err != nil {
		return nil, err
	}
	modules, err := parser.NewModuleParser()
	if err != nil {
		return nil, err
	}
	defer modules.Close()
	var found []executable
	for _, pkg := range packages {
		for _, file := range pkg.Files {
			source, err := os.ReadFile(file)
			if err != nil {
				return nil, err
			}
			if !bytes.Contains(source, []byte("main")) {
				continue
			}
			module, err := modules.ParseModule(source)
			if err != nil {
				var parseErr *parser.ParseError
				if errors.As(err, &parseErr) {
					return nil, fmt.Errorf("%s:%d:%d %s", file, parseErr.Location.Line, parseErr.Location.Column, parseErr.Message)
				}
				return nil, fmt.Errorf("%s: %w", file, err)
			}
			if definesPublicMain(module) {
				found = append(found, executable{pkg: pkg.Name, file: file})
				break
			}
		}
	}
	return found, nil
}

func definesPublicMain(module *ast.Module) bool {
	for _, stmt := range module.Body {
		if fn, ok := stmt.(*ast.FunctionDefinition); ok && fn.ID != nil && fn.ID.Name == "main" && !fn.IsPrivate {
			return true
		}
	}
	return false
}

// findExecutables resolves what `able run` or `able build` was asked for when
// no manifest target applies: every program of the project for "", the program
// of a package named by its full path or without the project's name, or the
// one whose main is in a directory. It returns none when candidate names
// nothing in the project.
func findExecutables(manifest *driver.Manifest, candidate string) ([]executable, error) {
	if manifest == nil {
		return nil, nil
	}
	all, err := projectExecutables(manifest)
	if err != nil {
		return nil, err
	}
	if candidate == "" {
		if len(all) == 0 {
			return nil, fmt.Errorf("project %s has no targets in package.yml and no package with a public fn main", manifest.Name)
		}
		return all, nil
	}
	directory := existingDirectory(candidate)
	if directory == filepath.Dir(manifest.Path) {
		return findExecutables(manifest, "")
	}
	for _, program := range all {
		if program.pkg == candidate || program.pkg == manifest.Name+"."+candidate || directory != "" && filepath.Dir(program.file) == directory {
			return []executable{program}, nil
		}
	}
	return nil, nil
}

// singleExecutable is the one program `able run` can mean.
func singleExecutable(programs []executable) (executable, error) {
	if len(programs) == 1 {
		return programs[0], nil
	}
	names := make([]string, 0, len(programs))
	for _, program := range programs {
		names = append(names, program.pkg)
	}
	return executable{}, fmt.Errorf("several packages define fn main; name one of: %s", strings.Join(names, ", "))
}

// existingDirectory returns the absolute path of a directory, "" for anything
// else.
func existingDirectory(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return ""
	}
	if info, err := os.Stat(abs); err != nil || !info.IsDir() {
		return ""
	}
	return abs
}

// checkGroup is one source tree with the packages to check in it.
type checkGroup struct {
	project  string // its label, for one below a directory outside of any
	entry    string
	packages []string
}

// directoryPackages groups the packages that have a source file in dir or
// below it by the project (or ad-hoc source tree) they belong to. It also
// lists the projects below dir, whose packages it leaves out.
func directoryPackages(dir string, withTests bool) ([]checkGroup, []string, error) {
	var files, nested []string
	err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if name := entry.Name(); path != dir && (name == "quarantine" || name == "node_modules" || name == ".git") {
				return filepath.SkipDir
			}
			if driver.NestedProject(dir, path) {
				nested = append(nested, path)
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) == ".able" && (withTests || !isTestSource(path)) {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	// Shallow files first: without a package.yml the topmost source
	// directory is the root of everything below it.
	depth := func(path string) int { return strings.Count(path, string(filepath.Separator)) }
	sort.SliceStable(files, func(i, j int) bool { return depth(files[i]) < depth(files[j]) })
	covered := map[string]bool{}
	var groups []checkGroup
	for _, file := range files {
		if covered[file] {
			continue
		}
		root, err := driver.SourceRoot(file)
		if err != nil {
			return nil, nil, err
		}
		packages, err := projectSources(root, withTests)
		if err != nil {
			return nil, nil, err
		}
		group := checkGroup{entry: file}
		for _, pkg := range packages {
			inside := false
			for _, member := range pkg.Files {
				if withinDirectory(dir, member) {
					inside, covered[member] = true, true
				}
			}
			if inside {
				group.packages = append(group.packages, pkg.Name)
			}
		}
		covered[file] = true
		groups = append(groups, group)
	}
	return groups, nested, nil
}

func isTestSource(path string) bool {
	return strings.HasSuffix(path, ".test.able") || strings.HasSuffix(path, ".spec.able")
}

func withinDirectory(dir, path string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
