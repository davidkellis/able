package driver

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// A bare root is a search root without a package.yml: the directory of a
// single file, or the directory a command runs in. It can be anything, a home
// directory for instance, so it is never walked. The name of a package says
// which directories can hold it (spec 13.1): root.a.b is made of the files of
// a/b without a package declaration and those of a that declare `package b`.
type bareRoot struct {
	rootInfo
	includeTests bool
	scanned      map[string]map[string][]string // packages by directory
}

func isBareRoot(root rootInfo) bool {
	return root.kind != RootStdlib && root.rootName != "kernel" && !looksLikeKernelPath(root.rootDir) && !isPackageRoot(root.rootDir)
}

// packages returns the packages the files directly in dir belong to.
func (r *bareRoot) packages(dir string) (map[string][]string, error) {
	if found, ok := r.scanned[dir]; ok {
		return found, nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("loader: read directory %s: %w", dir, err)
	}
	found := map[string][]string{}
	for _, entry := range entries {
		path := filepath.Join(dir, entry.Name())
		if entry.IsDir() || !isSourceFile(path, r.includeTests) {
			continue
		}
		name, err := sourceFilePackage(r.rootDir, r.rootName, path, r.kind)
		if err != nil {
			return nil, err
		}
		found[name] = append(found[name], path)
	}
	if r.scanned == nil {
		r.scanned = map[string]map[string][]string{}
	}
	r.scanned[dir] = found
	return found, nil
}

// files returns the sorted source files of a package.
func (r *bareRoot) files(name string) ([]string, error) {
	var directories []string
	if name == r.rootName {
		directories = []string{r.rootDir}
	} else if rest, ok := strings.CutPrefix(name, r.rootName+"."); ok {
		segments := strings.Split(rest, ".")
		directories = append(packageDirectories(r.rootDir, segments[:len(segments)-1]), packageDirectories(r.rootDir, segments)...)
	}
	var files []string
	for _, dir := range directories {
		packages, err := r.packages(dir)
		if err != nil {
			return nil, err
		}
		files = append(files, packages[name]...)
	}
	slices.Sort(files)
	return files, nil
}

// packageDirectories returns the directories below root whose names give the
// segments; a hyphen in a directory's name stands for an underscore.
func packageDirectories(root string, segments []string) []string {
	directories := []string{root}
	for _, segment := range segments {
		var next []string
		for _, dir := range directories {
			next = append(next, subdirectories(dir, segment)...)
		}
		directories = next
	}
	return directories
}

func subdirectories(dir, segment string) []string {
	if segment == "" || segment == quarantineDirectory {
		return nil
	}
	if !strings.Contains(segment, "_") {
		path := filepath.Join(dir, segment)
		if info, err := os.Lstat(path); err != nil || !info.IsDir() {
			return nil
		}
		return []string{path}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var found []string
	for _, entry := range entries {
		if entry.IsDir() && sanitizeSegment(entry.Name()) == segment {
			found = append(found, filepath.Join(dir, entry.Name()))
		}
	}
	return found
}

// packageFinder finds packages by name: those of projects and libraries in
// an index made in advance, those of bare roots when they are asked for.
type packageFinder struct {
	index   map[string]*packageLocation
	origins map[string]packageOrigin
	bare    []*bareRoot
	asked   map[string]error
}

func newPackageFinder() *packageFinder {
	return &packageFinder{index: map[string]*packageLocation{}, origins: map[string]packageOrigin{}, asked: map[string]error{}}
}

// addEntryRoot adds the root of the entry file and names its package.
func (f *packageFinder) addEntryRoot(root rootInfo, entry string, includeTests bool) (string, error) {
	if isBareRoot(root) {
		// Without a manifest the root is the entry file's own directory.
		bare := &bareRoot{rootInfo: root, includeTests: includeTests}
		f.bare = append(f.bare, bare)
		packages, err := bare.packages(root.rootDir)
		if err != nil {
			return "", err
		}
		for name, files := range packages {
			if slices.Contains(files, entry) {
				return name, nil
			}
		}
		return "", fmt.Errorf("loader: failed to resolve package for entry file %s", entry)
	}
	packages, fileIndex, err := indexSourceFiles(root.rootDir, root.rootName, root.kind, includeTests)
	if err != nil {
		return "", err
	}
	name, ok := fileIndex[entry]
	if !ok {
		return "", fmt.Errorf("loader: failed to resolve package for entry file %s", entry)
	}
	return name, registerPackages(f.index, packages, root, f.origins)
}

// find returns nil for a package that does not exist.
func (f *packageFinder) find(name string) (*packageLocation, error) {
	err, asked := f.asked[name]
	if !asked {
		err = f.findBare(name)
		f.asked[name] = err
	}
	if err != nil {
		return nil, err
	}
	return f.index[name], nil
}

func (f *packageFinder) findBare(name string) error {
	for _, root := range f.bare {
		files, err := root.files(name)
		if err != nil {
			return err
		}
		if err := registerPackages(f.index, map[string][]string{name: files}, root.rootInfo, f.origins); err != nil {
			return err
		}
	}
	return nil
}

// directoryInventories lists the source files of every directory the finder
// took packages from.
func (f *packageFinder) directoryInventories() map[string][]string {
	inventories := snapshotDirectoryInventories(f.index)
	for _, root := range f.bare {
		for dir, packages := range root.scanned {
			files := []string{}
			for _, found := range packages {
				files = append(files, found...)
			}
			slices.Sort(files)
			inventories[dir] = files
		}
	}
	return inventories
}

// namedDirectories returns the directories of a bare root that the packages
// named in source can lie in. It reads names from the text, so it may return
// more directories than the imports need, never fewer.
func namedDirectories(root rootInfo, source []byte) []string {
	if packageSegmentIssue(root.rootName) != "" {
		return nil
	}
	var directories []string
	for _, path := range barePackageNames(root.rootName).FindAllSubmatch(source, -1) {
		segments := strings.Split(string(path[1]), ".")[1:]
		for i := range segments {
			segments[i] = strings.TrimSpace(segments[i])
		}
		for end := 1; end <= len(segments); end++ {
			directories = append(directories, packageDirectories(root.rootDir, segments[:end])...)
		}
	}
	return directories
}

func barePackageNames(root string) *regexp.Regexp {
	return regexp.MustCompile(`\b` + regexp.QuoteMeta(root) + `((?:\s*\.\s*[a-zA-Z_][a-zA-Z0-9_]*)+)`)
}

// walkBareSources calls visit for each source file and manifest that a load
// can read in the bare roots, given the texts of the user's other sources.
func walkBareSources(roots []rootInfo, outside [][]byte, visit func(path string) ([]byte, error)) error {
	seen := map[string]bool{}
	var queue []string
	add := func(directories ...string) {
		for _, dir := range directories {
			if !seen[dir] {
				seen[dir] = true
				queue = append(queue, dir)
			}
		}
	}
	follow := func(source []byte) {
		for _, root := range roots {
			add(namedDirectories(root, source)...)
		}
	}
	for _, root := range roots {
		add(root.rootDir)
	}
	for _, source := range outside {
		follow(source)
	}
	for ; len(queue) > 0; queue = queue[1:] {
		entries, err := os.ReadDir(queue[0])
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if entry.IsDir() || !isLoadedFile(entry.Name()) {
				continue
			}
			source, err := visit(filepath.Join(queue[0], entry.Name()))
			if err != nil {
				return err
			}
			follow(source)
		}
	}
	return nil
}

func isLoadedFile(name string) bool {
	return filepath.Ext(name) == ".able" || name == "package.yml"
}
