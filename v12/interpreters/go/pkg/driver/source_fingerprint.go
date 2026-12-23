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
// under every search path. Two equal fingerprints load the same program.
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
	roots := []string{root}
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
		roots = append(roots, root)
	}
	seen := map[string]bool{}
	for _, root := range roots {
		if seen[root] {
			continue
		}
		seen[root] = true
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() || filepath.Ext(path) != ".able" && entry.Name() != "package.yml" {
				return nil
			}
			body, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			fmt.Fprintf(hash, "file %q %x\n", path, sha256.Sum256(body))
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return hash.Sum(nil), nil
}
