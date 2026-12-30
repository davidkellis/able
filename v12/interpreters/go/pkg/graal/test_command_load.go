package graal

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"able/interpreter-go/internal/moduleenv"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/testcli"
	"able/interpreter-go/pkg/typechecker"
)

func compileTestCommand(config testcli.Config, files []string, dir string) ([]byte, []string, error) {
	seen := map[string]bool{}
	var paths []driver.SearchPath
	for _, file := range files {
		resolved, err := moduleenv.EntrySearchPaths(file)
		if err != nil {
			return nil, nil, err
		}
		for _, path := range resolved {
			key := filepath.Clean(path.Path)
			if !seen[key] {
				seen[key] = true
				paths = append(paths, path)
			}
		}
	}
	packages, err := driver.DiscoverPackagesOf(files, paths, true)
	if err != nil {
		return nil, nil, err
	}
	selected := map[string]bool{}
	for _, file := range files {
		selected[filepath.Clean(file)] = true
	}
	found := map[string]bool{}
	reported := map[string]string{}
	narrowed := false
	audited := map[string]string{}
	var include []string
	names := map[string]bool{}
	for _, pkg := range packages {
		names[pkg.Name] = true
		for _, file := range pkg.Files {
			if selected[filepath.Clean(file)] {
				include = append(include, pkg.Name)
				audited[pkg.Name] = testAuditFiles(pkg.Files, selected)
				for _, member := range pkg.Files {
					if !testcli.IsTestFile(member) {
						continue
					}
					member = filepath.Clean(member)
					reported[member] = testcli.DisplayPath(member)
					if selected[member] {
						found[member] = true
					} else {
						narrowed = true
					}
				}
				break
			}
		}
	}
	for _, file := range files {
		if !found[filepath.Clean(file)] {
			return nil, nil, fmt.Errorf("test target was not discovered: %s", file)
		}
	}
	if len(include) == 0 {
		return nil, nil, fmt.Errorf("test target packages were not discovered")
	}
	sort.Strings(include)
	if narrowed {
		// These packages also hold test files that were not selected.
		config.Filters.IncludePaths = nil
		for _, file := range files {
			config.Filters.IncludePaths = append(config.Filters.IncludePaths, testcli.DisplayPath(file))
		}
	}
	root := "able_graal_tests_" + strings.ReplaceAll(filepath.Base(dir), "-", "_")
	for names[root] {
		root += "_"
	}
	if err = os.WriteFile(filepath.Join(dir, "package.yml"), []byte("name: "+root+"\n"), 0600); err != nil {
		return nil, nil, err
	}
	entry := filepath.Join(dir, "runner.able")
	if err = os.WriteFile(entry, []byte(testCommandSource(config)), 0600); err != nil {
		return nil, nil, err
	}
	paths = append(paths, driver.SearchPath{Path: dir, Kind: driver.RootUser})
	options := compilerLoadOptions()
	options.IncludePackages = include
	load := func() (*driver.Program, error) {
		loader, e := driver.NewLoader(paths)
		if e != nil {
			return nil, e
		}
		defer loader.Close()
		return loader.LoadWithOptions(entry, options)
	}
	checked, err := load()
	if err != nil {
		return nil, nil, err
	}
	result, err := typechecker.CheckWithLibraryHints(jvmProgramChecker, checked, func() (*driver.Program, error) {
		options.IncludeLibrary = true
		defer func() { options.IncludeLibrary = false }()
		return load()
	})
	if err != nil {
		return nil, nil, err
	}
	for _, diagnostic := range result.Diagnostics {
		fmt.Fprintln(os.Stderr, typechecker.DescribeModuleDiagnostic(diagnostic))
	}
	if typechecker.HasErrors(result.Diagnostics) {
		return nil, nil, fmt.Errorf("test source checking failed with %d diagnostic(s)", len(result.Diagnostics))
	}
	defer useCheckedLaterUse(result)()
	defer useTestAudit(root, audited, reported)()
	jar, err := withDeadCodeFallback(func() ([]byte, error) {
		// Lower a separate AST: checker inference must not mutate emitted source.
		program, err := load()
		if err != nil {
			return nil, err
		}
		resetCompileState()
		return compileLoadedProgram(entry, program)
	})
	if err != nil {
		return nil, nil, err
	}
	if !closedJar {
		if jar, err = withSourceContext(jar, files[0]); err != nil {
			return nil, nil, err
		}
	}
	search := make([]string, 0, len(paths))
	for _, p := range paths {
		search = append(search, p.Path)
	}
	return jar, search, nil
}
