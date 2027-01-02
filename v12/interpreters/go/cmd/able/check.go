package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"able/interpreter-go/internal/moduleenv"
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/testcli"
	"able/interpreter-go/pkg/typechecker"
)

// runCheck type-checks a file's package, a package named as `able run` names
// it, a manifest target, or every package in a directory. Without an argument
// it checks the first target, or the whole project when it declares none.
func runCheck(args []string, _ interpreterMode) int {
	options, remaining, err := parseEntryRunOptions(args, modeCheck)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if len(remaining) > 1 {
		fmt.Fprintf(os.Stderr, "unexpected arguments: %s\n", strings.Join(remaining[1:], " "))
		return 1
	}
	groups, err := checkSelection(remaining, options.withTests)
	if err != nil {
		fmt.Fprintf(os.Stderr, "able check: %v\n", err)
		return 1
	}
	failed, labelled := false, false
	for _, group := range groups {
		err := readyProjects([]string{group.entry}, options.locked)
		if err != nil {
			fmt.Fprintf(os.Stderr, "able check: %v\n", err)
		}
		ok := err == nil && checkPackages(group, options)
		failed = failed || !ok
		switch {
		case group.project == "":
		case ok:
			fmt.Fprintf(os.Stdout, "%s: typecheck: ok\n", group.project)
		default:
			fmt.Fprintf(os.Stderr, "%s: typecheck failed\n", group.project)
		}
		labelled = labelled || group.project != ""
	}
	if failed {
		return 1
	}
	if !labelled {
		fmt.Fprintln(os.Stdout, "typecheck: ok")
	}
	return 0
}

func checkSelection(args []string, withTests bool) ([]checkGroup, error) {
	candidate := ""
	if len(args) == 1 {
		candidate = strings.TrimSpace(args[0])
	}
	manifest, err := loadManifestFrom(".")
	if err != nil {
		manifest = nil
		if !errors.Is(err, errManifestNotFound) {
			if candidate == "" || !looksLikePathCandidate(candidate) {
				return nil, fmt.Errorf("failed to load manifest: %w", err)
			}
			fmt.Fprintf(os.Stderr, "warning: unable to load manifest (%v)\n", err)
		}
	}
	if candidate == "" {
		if manifest == nil {
			return nil, errors.New("requires a manifest target, source file or directory (package.yml not found)")
		}
		target, err := manifest.DefaultTarget()
		if err == nil {
			return targetGroup(manifest, target)
		}
		return checkDirectory(filepath.Dir(manifest.Path), withTests)
	}
	if manifest != nil {
		if target, ok := manifest.FindTarget(candidate); ok {
			return targetGroup(manifest, target)
		}
	}
	if dir := existingDirectory(candidate); dir != "" {
		return checkDirectory(dir, withTests)
	}
	if manifest != nil && !looksLikePathCandidate(candidate) {
		packages, err := projectSources(filepath.Dir(manifest.Path), withTests)
		if err != nil {
			return nil, err
		}
		for _, pkg := range packages {
			if pkg.Name == candidate || pkg.Name == manifest.Name+"."+candidate {
				return []checkGroup{{entry: pkg.Files[0], packages: []string{pkg.Name}}}, nil
			}
		}
	}
	abs, err := filepath.Abs(candidate)
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(abs); err != nil && manifest != nil && !looksLikePathCandidate(candidate) {
		return nil, fmt.Errorf("%q is not a target, package, file or directory of project %s", candidate, manifest.Name)
	}
	return []checkGroup{{entry: abs}}, nil
}

func targetGroup(manifest *driver.Manifest, target *driver.TargetSpec) ([]checkGroup, error) {
	entry, err := resolveTargetMain(manifest, target)
	return []checkGroup{{entry: entry}}, err
}

func checkDirectory(dir string, withTests bool) ([]checkGroup, error) {
	groups, nested, err := directoryPackages(dir, withTests)
	if err == nil && len(nested) != 0 && outsideProjects(dir) {
		for _, project := range nested {
			label, err := projectLabel(project)
			if err != nil {
				return nil, err
			}
			own, _, err := directoryPackages(project, withTests)
			if err != nil {
				return nil, err
			}
			for _, group := range own {
				group.project = label
				groups = append(groups, group)
			}
		}
		nested = nil
	}
	if err == nil && len(groups) == 0 {
		return nil, fmt.Errorf("no Able source files in %s%s", dir, testcli.OtherProjects(nested))
	}
	return groups, err
}

// checkPackages reports the diagnostics of one source tree's packages.
func checkPackages(group checkGroup, options entryRunOptions) bool {
	paths, err := moduleenv.EntrySearchPaths(group.entry)
	if err != nil {
		fmt.Fprintf(os.Stderr, "able check: %v\n", err)
		return false
	}
	loader, err := driver.NewLoader(paths)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to initialize loader: %v\n", err)
		return false
	}
	defer loader.Close()
	loadOptions := driver.LoadOptions{IncludeTests: options.withTests, IncludePackages: group.packages}
	program, err := loader.LoadWithOptions(group.entry, loadOptions)
	if err != nil {
		reportLoadError(err)
		return false
	}
	newChecker := func() *typechecker.ProgramChecker {
		checker := typechecker.NewProgramChecker()
		checker.HostTarget = ast.HostTargetJava
		checker.LibraryEntry = len(group.packages) != 0
		return checker
	}
	result, err := typechecker.CheckWithLibraryHints(newChecker, program, func() (*driver.Program, error) {
		loadOptions.IncludeLibrary = true
		return loader.LoadWithOptions(group.entry, loadOptions)
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "typecheck error: %v\n", err)
		return false
	}
	failed := reportTypecheckDiagnostics(result)
	if options.showExports {
		printPackageSummaries(os.Stdout, result.Packages)
	}
	return !failed
}

func reportLoadError(err error) {
	var parseErr *driver.ParserDiagnosticError
	if errors.As(err, &parseErr) {
		fmt.Fprintln(os.Stderr, driver.DescribeParserDiagnostic(parseErr.Diagnostic))
		return
	}
	if strings.HasPrefix(err.Error(), "typechecker: ") { // a derive that cannot be expanded
		fmt.Fprintln(os.Stderr, err)
		return
	}
	fmt.Fprintf(os.Stderr, "failed to load program: %v\n", err)
}
