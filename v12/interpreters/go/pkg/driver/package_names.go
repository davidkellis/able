package driver

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// reservedWords cannot name a package segment (spec 2, 13.1).
var reservedWords = func() map[string]bool {
	words := map[string]bool{}
	for _, word := range strings.Fields(`fn struct union interface impl derive methods type package import dynimport
		using extern prelude private Self do return if elsif else or while for in match case as breakpoint break
		raise rescue ensure rethrow spawn nil void true false _`) {
		words[word] = true
	}
	return words
}()

var identifierPattern = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

// packageSegmentIssue says why a manifest or directory name cannot be a
// package segment ("" when it can). Hyphens stand for underscores (§13.1).
func packageSegmentIssue(name string) string {
	segment := sanitizeSegment(name)
	switch {
	case reservedWords[segment]:
		return fmt.Sprintf("%q is a reserved word and cannot name a package", name)
	case !identifierPattern.MatchString(segment):
		return fmt.Sprintf("%q cannot name a package: use letters, digits, '_' and '-', not starting with a digit", name)
	}
	return ""
}

// projectNameIssue says why a manifest's name or the key of a dependency cannot
// name a project: that name is one plain name, the first part of the names of
// the project's packages (spec 13.3).
func projectNameIssue(name string) string {
	if strings.Contains(name, ".") {
		plain := strings.Trim(regexp.MustCompile(`\.+`).ReplaceAllString(name, "_"), "_")
		return fmt.Sprintf("%q has a dot: a project name is one plain name of letters, digits, '_' and '-', such as %s", name, plain)
	}
	return packageSegmentIssue(name)
}

func isPackageRoot(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, "package.yml"))
	return err == nil && !info.IsDir()
}

// NestedProject reports a directory below root that is a project of its own.
// What a command does to root does not reach into it, as a module in another
// one's directory is left out in Go.
func NestedProject(root, dir string) bool {
	return dir != root && isPackageRoot(dir)
}

// sourceDirectory beside a package.yml holds the project's sources: package
// names start in it, as they do beside the manifest (spec 13.1).
const sourceDirectory = "src"

func isSourceDirectory(rootDir string) bool {
	return isPackageRoot(rootDir) && !isPackageRoot(filepath.Join(rootDir, sourceDirectory))
}

// isSourceDirectoryOf reports whether dir is the source directory of the
// package in root: both hold the same packages.
func isSourceDirectoryOf(root, dir string) bool {
	return dir == filepath.Join(root, sourceDirectory) && isSourceDirectory(root)
}

// checkSourceDirectory rejects a package with files both in the project's
// source directory and outside it (`src/store` and `store`).
func checkSourceDirectory(rootDir, name string, files []string) error {
	source := filepath.Join(rootDir, sourceDirectory)
	var inside, outside string
	for _, file := range files {
		if containsPathPrefix(source, file) {
			inside = file
		} else {
			outside = file
		}
	}
	if inside == "" || outside == "" {
		return nil
	}
	return fmt.Errorf("loader: package %s has files inside and outside of %s/, where package names start: %s and %s; keep it in one place", name, sourceDirectory, inside, outside)
}

// checkDirectorySegments checks the directories between a project's root and
// a source file in it. Hidden directories hold no importable packages, and a
// nested project's names are its own.
func checkDirectorySegments(rootDir, path string) error {
	rel, err := filepath.Rel(rootDir, filepath.Dir(path))
	if err != nil || rel == "." {
		return nil
	}
	dir := rootDir
	var bad error
	for _, name := range strings.Split(filepath.ToSlash(rel), "/") {
		dir = filepath.Join(dir, name)
		if strings.HasPrefix(name, ".") || isPackageRoot(dir) {
			return nil
		}
		if issue := packageSegmentIssue(name); issue != "" && bad == nil {
			bad = fmt.Errorf("loader: directory %s: %s", dir, issue)
		}
	}
	return bad
}

func indexSourceFiles(rootDir, rootPackage string, kind RootKind, includeTests bool) (map[string][]string, map[string]string, error) {
	packages := make(map[string][]string)
	fileToPackage := make(map[string]string)
	project := kind != RootStdlib && isPackageRoot(rootDir)
	hasSource := isSourceDirectory(rootDir)
	err := filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == quarantineDirectory {
				return fs.SkipDir
			}
			if project && path != rootDir && isPackageRoot(path) {
				return fs.SkipDir // another project: its packages have its name
			}
			return nil
		}
		if !isSourceFile(path, includeTests) {
			return nil
		}
		if project {
			if err := checkDirectorySegments(rootDir, path); err != nil {
				return err
			}
		}
		pkgName, err := sourceFilePackage(rootDir, rootPackage, path, kind)
		if err != nil {
			return err
		}
		packages[pkgName] = append(packages[pkgName], path)
		fileToPackage[path] = pkgName
		return nil
	})
	if err != nil {
		if located := (*os.PathError)(nil); !errors.As(err, &located) {
			return nil, nil, err // it names its file
		}
		return nil, nil, fmt.Errorf("loader: traverse %s: %w", rootDir, err)
	}
	for pkg, files := range packages {
		sort.Strings(files)
		packages[pkg] = files
		if hasSource {
			if err := checkSourceDirectory(rootDir, pkg, files); err != nil {
				return nil, nil, err
			}
		}
	}
	return packages, fileToPackage, nil
}

// quarantineDirectory names directories whose sources are left out.
const quarantineDirectory = "quarantine"

func isSourceFile(path string, includeTests bool) bool {
	return filepath.Ext(path) == ".able" && (includeTests || !isTestModulePath(path))
}

// sourceFilePackage names the package of a file, reading its header.
func sourceFilePackage(rootDir, rootPackage, path string, kind RootKind) (string, error) {
	declared, err := scanPackageDeclaration(path)
	if err != nil {
		return "", err
	}
	segments, err := resolvePackageSegments(rootDir, rootPackage, path, declared, kind)
	return strings.Join(segments, "."), err
}

func isTestModulePath(path string) bool {
	base := filepath.Base(path)
	return strings.HasSuffix(base, ".test.able") || strings.HasSuffix(base, ".spec.able")
}

func scanPackageDeclaration(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("loader: open %s: %w", path, err)
	}
	defer file.Close()

	reader := bufio.NewReader(file)
	lineNumber := 0
	for {
		line, err := reader.ReadString('\n')
		lineNumber++
		if err != nil && err != io.EOF {
			return nil, fmt.Errorf("loader: read %s: %w", path, err)
		}
		if line == "" && err == io.EOF {
			return nil, nil
		}
		trimmed := strings.TrimSpace(line)
		if idx := strings.Index(trimmed, "##"); idx >= 0 {
			trimmed = strings.TrimSpace(trimmed[:idx])
		}
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "private ") {
			trimmed = strings.TrimSpace(strings.TrimPrefix(trimmed, "private"))
		}
		if !strings.HasPrefix(trimmed, "package ") {
			// The package statement comes first; a later one belongs to a
			// `p.def { package Foo; ... }` block or a string.
			return nil, nil
		}
		rest := strings.TrimSpace(strings.TrimPrefix(trimmed, "package"))
		// A semicolon ends the header even when declarations follow on this line.
		rest = strings.SplitN(rest, ";", 2)[0]
		rest = strings.TrimSuffix(rest, ";")
		rest = strings.TrimSpace(rest)
		if rest == "" {
			return nil, nil
		}
		parts := strings.Split(rest, ".")
		if len(parts) > 1 {
			return nil, fmt.Errorf("loader: %s:%d:%d a package declaration names one segment, not '%s'; directories express nesting", path, lineNumber, strings.Index(line, rest)+1, rest)
		}
		segments := make([]string, 0, len(parts))
		for _, part := range parts {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			segments = append(segments, part)
		}
		return segments, nil
	}
}

func buildPackageSegments(rootDir, rootPackage, filePath string, declared []string) ([]string, error) {
	return buildPackageSegmentsWithBase([]string{sanitizeSegment(rootPackage)}, rootDir, filePath, declared)
}

func buildPackageSegmentsWithBase(base []string, rootDir, filePath string, declared []string) ([]string, error) {
	rel, err := filepath.Rel(rootDir, filePath)
	if err != nil {
		return nil, fmt.Errorf("loader: compute relative path for %s: %w", filePath, err)
	}
	rel = filepath.ToSlash(rel)
	relDir := filepath.Dir(rel)

	segments := append([]string{}, base...)
	if relDir != "." && relDir != "/" {
		parts := strings.Split(relDir, "/")
		if parts[0] == sourceDirectory && isSourceDirectory(rootDir) {
			parts = parts[1:]
		}
		for _, part := range parts {
			part = strings.TrimSpace(part)
			if part == "" || part == "." {
				continue
			}
			segments = append(segments, sanitizeSegment(part))
		}
	}
	for _, part := range declared {
		clean := sanitizeSegment(part)
		if clean == "" {
			continue
		}
		segments = append(segments, clean)
	}
	return segments, nil
}

func computePackageSegments(rootDir, rootPackage, filePath string, module *ast.Module, kind RootKind) ([]string, bool, error) {
	var declared []string
	isPrivate := false
	if module.Package != nil {
		isPrivate = module.Package.IsPrivate
		for _, part := range module.Package.NamePath {
			if part == nil || part.Name == "" {
				continue
			}
			declared = append(declared, part.Name)
		}
	}
	segments, err := resolvePackageSegments(rootDir, rootPackage, filePath, declared, kind)
	if err != nil {
		return nil, false, err
	}
	return segments, isPrivate, nil
}

func resolvePackageSegments(rootDir, rootPackage, filePath string, declared []string, kind RootKind) ([]string, error) {
	if isKernelRoot(rootDir, rootPackage) {
		return buildPackageSegmentsWithBase(
			[]string{sanitizeSegment("able"), sanitizeSegment("kernel")},
			rootDir,
			filePath,
			declared,
		)
	}
	return buildPackageSegments(rootDir, rootPackage, filePath, declared)
}
