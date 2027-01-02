package testcli

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"able/interpreter-go/pkg/driver"
)

func ResolveTargets(targets []string) ([]string, error) {
	rawTargets := targets
	if len(rawTargets) == 0 {
		rawTargets = []string{"."}
	}
	seen := make(map[string]struct{})
	var resolved []string
	for _, target := range rawTargets {
		abs, err := filepath.Abs(target)
		if err != nil {
			return nil, fmt.Errorf("unable to resolve %s: %w", target, err)
		}
		info, err := os.Stat(abs)
		if err != nil {
			return nil, fmt.Errorf("unable to access %s: %w", abs, err)
		}
		if info.IsDir() {
			if _, ok := seen[abs]; !ok {
				seen[abs] = struct{}{}
				resolved = append(resolved, abs)
			}
			continue
		}
		if info.Mode().IsRegular() {
			if IsTestFile(abs) {
				if _, ok := seen[abs]; !ok {
					seen[abs] = struct{}{}
					resolved = append(resolved, abs)
				}
			} else {
				dir := filepath.Dir(abs)
				if _, ok := seen[dir]; !ok {
					seen[dir] = struct{}{}
					resolved = append(resolved, dir)
				}
			}
			continue
		}
		return nil, fmt.Errorf("unsupported test target: %s", abs)
	}
	return resolved, nil
}

// CollectFiles returns the test files of the targets, and the projects below
// a target directory, whose tests it leaves out.
func CollectFiles(targets []string) (files, projects []string, err error) {
	found := make(map[string]struct{})
	for _, target := range targets {
		info, err := os.Stat(target)
		if err != nil {
			return nil, nil, err
		}
		if info.IsDir() {
			below, err := walkTestFiles(target, found)
			if err != nil {
				return nil, nil, err
			}
			projects = append(projects, below...)
			continue
		}
		if IsTestFile(target) {
			found[filepath.Clean(target)] = struct{}{}
		}
	}
	files = make([]string, 0, len(found))
	for file := range found {
		files = append(files, file)
	}
	sort.Strings(files)
	return files, projects, nil
}

func walkTestFiles(root string, found map[string]struct{}) (projects []string, err error) {
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case "quarantine", "node_modules", ".git":
				return fs.SkipDir
			}
			if driver.NestedProject(root, path) {
				projects = append(projects, path)
				return fs.SkipDir
			}
			return nil
		}
		if d.Type().IsRegular() && IsTestFile(d.Name()) {
			found[filepath.Clean(path)] = struct{}{}
		}
		return nil
	})
	return projects, err
}

// OtherProjects says why a directory seems to have nothing in it.
func OtherProjects(projects []string) string {
	if len(projects) == 0 {
		return ""
	}
	names := make([]string, len(projects))
	for i, project := range projects {
		names[i] = DisplayPath(project)
	}
	if len(names) == 1 {
		return fmt.Sprintf("; %s is a project of its own, name it instead", names[0])
	}
	return fmt.Sprintf("; %s are projects of their own, name one instead", strings.Join(names, ", "))
}

func IsTestFile(path string) bool {
	return strings.HasSuffix(path, ".test.able") || strings.HasSuffix(path, ".spec.able")
}
