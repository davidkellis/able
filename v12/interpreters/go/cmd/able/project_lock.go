package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"able/interpreter-go/internal/moduleenv"
	"able/interpreter-go/pkg/driver"
)

// readyLockfile gives a project the locked dependencies it needs before its
// sources are read (spec 13.3). A lockfile that still satisfies package.yml
// stays as it is. Otherwise the dependencies are resolved again and the file
// is written, which one line on stderr says; with --locked that is an error.
func readyLockfile(manifest *driver.Manifest, locked bool) (*driver.Lockfile, error) {
	if manifest == nil {
		return nil, nil
	}
	lock, err := moduleenv.ReadLockfile(manifest)
	if err != nil {
		return nil, err
	}
	problem, err := moduleenv.LockProblem(manifest, lock)
	if err != nil {
		return nil, err
	}
	lockPath := filepath.Join(filepath.Dir(manifest.Path), "package.lock")
	shown := lockPath
	if cwd, err := os.Getwd(); err == nil {
		if relative, err := filepath.Rel(cwd, lockPath); err == nil && !strings.HasPrefix(relative, "..") {
			shown = relative
		}
	}
	refuse := func(problem string) error {
		return fmt.Errorf("%s does not fit package.yml: %s; run `able deps install`, or leave out --locked", shown, problem)
	}
	if problem != "" && locked {
		return nil, refuse(problem)
	}
	if problem == "" {
		missing, err := moduleenv.MissingPackages(manifest, lock)
		if err != nil || len(missing) == 0 {
			return lock, err
		}
		names := make([]string, len(missing))
		for i, pkg := range missing {
			names[i] = pkg.Name + " " + moduleenv.LockedDescriptor(pkg)
		}
		fmt.Fprintf(os.Stderr, "able: fetching %s, as %s says\n", strings.Join(names, ", "), shown)
	}
	home, err := resolveAbleHome()
	if err != nil {
		return nil, err
	}
	if lock == nil {
		lock = driver.NewLockfile(manifest.Name, cliToolVersion)
	}
	changed, err := newDependencyInstaller(manifest, home).installPackages(lock)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve dependencies: %w", err)
	}
	if !changed {
		return lock, nil
	}
	if problem == "" {
		problem = "a package has changed since it was locked"
		if locked {
			return nil, refuse(problem)
		}
	}
	lock.Tool = cliToolVersion
	if err := driver.WriteLockfile(lock, lockPath); err != nil {
		return nil, err
	}
	fmt.Fprintf(os.Stderr, "able: wrote %s: %s\n", shown, problem)
	return lock, nil
}

// readyProjects does the same for the projects that source files belong to.
func readyProjects(files []string, locked bool) error {
	seen := map[string]bool{}
	for _, file := range files {
		manifest, err := loadManifestFrom(filepath.Dir(file))
		if errors.Is(err, errManifestNotFound) {
			continue
		}
		if err != nil {
			return err
		}
		if seen[manifest.Path] {
			continue
		}
		seen[manifest.Path] = true
		if _, err := readyLockfile(manifest, locked); err != nil {
			return err
		}
	}
	return nil
}

// takeLocked removes --locked from the options in front of other arguments.
func takeLocked(args []string) ([]string, bool) {
	var rest []string
	locked := false
	for i, arg := range args {
		if arg == "--" {
			return append(rest, args[i:]...), locked
		}
		if arg == "--locked" {
			locked = true
			continue
		}
		rest = append(rest, arg)
	}
	return rest, locked
}
