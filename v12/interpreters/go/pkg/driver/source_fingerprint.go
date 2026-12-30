package driver

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// SourceFingerprint identifies everything a load of entry can read: the path
// and content of each source file and package.yml under the entry's root and
// under every search path; in a root without a package.yml, of those in the
// directories whose packages the sources name. Two equal fingerprints load
// the same program.
func SourceFingerprint(entry string, searchPaths []SearchPath) ([]byte, error) {
	entry, err := filepath.Abs(entry)
	if err != nil {
		return nil, err
	}
	hash := sha256.New()
	fmt.Fprintf(hash, "entry %q\n", entry)
	root, name, err := (&Loader{}).discoverRoot(entry)
	if err != nil {
		return nil, err
	}
	entryKind, _ := determineEntryRootMetadata(root, name, searchPaths)
	roots := []rootInfo{{rootDir: root, rootName: name, kind: entryKind}}
	fmt.Fprintf(hash, "root %q %q\n", root, name)
	for _, path := range searchPaths {
		if path.Path == "" {
			continue
		}
		root, name, err := discoverRootForPath(path.Path)
		if err != nil {
			return nil, err
		}
		fmt.Fprintf(hash, "path %q %v %v root %q %q\n", path.Path, path.Kind, path.StdlibSource, root, name)
		kind, _ := determineSearchRootMetadata(path, root, name)
		roots = append(roots, rootInfo{rootDir: root, rootName: name, kind: kind})
	}
	read := func(path string) ([]byte, error) {
		body, err := os.ReadFile(path)
		if err == nil {
			fmt.Fprintf(hash, "file %q %x\n", path, sha256.Sum256(body))
		}
		return body, err
	}
	seen := map[string]bool{}
	var bare []rootInfo
	var sources [][]byte // of the user's packages, which can import from any root
	for _, root := range roots {
		if seen[root.rootDir] {
			continue
		}
		seen[root.rootDir] = true
		if isBareRoot(root) {
			bare = append(bare, root)
			continue
		}
		err := filepath.WalkDir(root.rootDir, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() || !isLoadedFile(entry.Name()) {
				return nil
			}
			body, err := read(path)
			if root.kind != RootStdlib {
				sources = append(sources, body)
			}
			return err
		})
		if err != nil {
			return nil, err
		}
	}
	for _, root := range bare {
		fmt.Fprintf(hash, "bare %q\n", root.rootDir)
	}
	if err := walkBareSources(bare, sources, read); err != nil {
		return nil, err
	}
	return hash.Sum(nil), nil
}
