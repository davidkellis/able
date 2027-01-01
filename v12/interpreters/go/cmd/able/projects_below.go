package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"able/interpreter-go/internal/moduleenv"
	"able/interpreter-go/pkg/testcli"
)

// `able check DIR` and `able test DIR` on a directory that belongs to no
// project take each project below it, on its own. Inside a project, one in a
// directory of it is another project, which a command leaves out.

// outsideProjects reports a directory that belongs to no project.
func outsideProjects(dir string) bool {
	_, err := moduleenv.FindManifest(dir)
	return errors.Is(err, errManifestNotFound)
}

// projectLabel names a project below the directory of a command.
func projectLabel(dir string) (string, error) {
	manifest, err := loadManifestFrom(dir)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s (%s)", manifest.Name, testcli.DisplayPath(filepath.Dir(manifest.Path))), nil
}

// testRun is a part of `able test` that runs by itself.
type testRun struct {
	project string // its label, or "" for files of no project below
	targets []string
}

// testRuns splits the targets: each project below a directory outside of any
// project is a run of its own. It is nil if there is none with tests.
func testRuns(targets []string) ([]testRun, error) {
	own := testRun{}
	var runs []testRun
	seen := map[string]bool{}
	for _, target := range targets {
		seen[target] = true
	}
	for _, target := range targets {
		files, projects, err := testcli.CollectFiles([]string{target})
		if err != nil {
			return nil, err
		}
		if len(projects) == 0 || !outsideProjects(target) {
			own.targets = append(own.targets, target)
			continue
		}
		own.targets = append(own.targets, files...)
		for _, project := range projects {
			if files, _, err := testcli.CollectFiles([]string{project}); err != nil {
				return nil, err
			} else if len(files) == 0 || seen[project] {
				continue
			}
			seen[project] = true
			label, err := projectLabel(project)
			if err != nil {
				return nil, err
			}
			runs = append(runs, testRun{label, []string{project}})
		}
	}
	if len(runs) != 0 && len(own.targets) != 0 {
		runs = append([]testRun{own}, runs...)
	}
	return runs, nil
}

// runTestsByProject runs each part and returns the worst result: a part that
// cannot run comes before a failed test, and parts without tests count only if
// all are such.
func runTestsByProject(runs []testRun, options []string, execMode interpreterMode) int {
	worst := testcli.ExitNoTests
	rank := map[int]int{testcli.ExitNoTests: 0, 0: 1, 1: 2, 2: 3}
	for _, run := range runs {
		if run.project != "" {
			fmt.Fprintf(os.Stderr, "able test: %s\n", run.project)
		}
		if status := runTest(append(append([]string{}, options...), run.targets...), execMode); rank[status] > rank[worst] {
			worst = status
		}
	}
	return worst
}
