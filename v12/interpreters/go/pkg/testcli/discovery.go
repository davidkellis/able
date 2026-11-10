package testcli

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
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

func CollectFiles(targets []string) ([]string, error) {
	found := make(map[string]struct{})
	for _, target := range targets {
		info, err := os.Stat(target)
		if err != nil {
			return nil, err
		}
		if info.IsDir() {
			if err := walkTestFiles(target, found); err != nil {
				return nil, err
			}
			continue
		}
		if IsTestFile(target) {
			found[filepath.Clean(target)] = struct{}{}
		}
	}
	files := make([]string, 0, len(found))
	for file := range found {
		files = append(files, file)
	}
	sort.Strings(files)
	return files, nil
}

func walkTestFiles(root string, found map[string]struct{}) error {
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case "quarantine", "node_modules", ".git":
				return fs.SkipDir
			default:
				return nil
			}
		}
		if d.Type().IsRegular() && IsTestFile(d.Name()) {
			found[filepath.Clean(path)] = struct{}{}
		}
		return nil
	})
}

func IsTestFile(path string) bool {
	return strings.HasSuffix(path, ".test.able") || strings.HasSuffix(path, ".spec.able")
}
