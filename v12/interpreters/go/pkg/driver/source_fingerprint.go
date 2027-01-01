package driver

import (
	"crypto/sha256"
	"fmt"
	"io"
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
	hash := sha256.New()
	err := visitSources(entry, searchPaths, hash, func(path string, body []byte) {
		fmt.Fprintf(hash, "file %q %x\n", path, sha256.Sum256(body))
	})
	return hash.Sum(nil), err
}

// SourceFiles lists the source files and manifests that a load of entry can
// read.
func SourceFiles(entry string, searchPaths []SearchPath) ([]string, error) {
	var files []string
	seen := map[string]bool{}
	err := visitSources(entry, searchPaths, io.Discard, func(path string, _ []byte) {
		if !seen[path] {
			seen[path] = true
			files = append(files, path)
		}
	})
	return files, err
}

// visitSources reads every file that a load of entry can read, and writes to
// out how it found them.
func visitSources(entry string, searchPaths []SearchPath, out io.Writer, visit func(string, []byte)) error {
	entry, err := filepath.Abs(entry)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "entry %q\n", entry)
	root, name, err := (&Loader{}).discoverRoot(entry)
	if err != nil {
		return err
	}
	entryKind, _ := determineEntryRootMetadata(root, name, searchPaths)
	roots := []rootInfo{{rootDir: root, rootName: name, kind: entryKind}}
	fmt.Fprintf(out, "root %q %q\n", root, name)
	for _, path := range searchPaths {
		if path.Path == "" {
			continue
		}
		root, err := resolveSearchRoot(path)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "path %q %v %v root %q %q imports %v\n", path.Path, path.Kind, path.StdlibSource, root.rootDir, root.rootName, path.Imports)
		roots = append(roots, root)
	}
	read := func(path string) ([]byte, error) {
		body, err := os.ReadFile(path)
		if err == nil {
			visit(path, body)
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
			return err
		}
	}
	for _, root := range bare {
		fmt.Fprintf(out, "bare %q\n", root.rootDir)
	}
	if err := walkBareSources(bare, sources, read); err != nil {
		return err
	}
	return nil
}
