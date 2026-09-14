package driver

import (
	"path/filepath"
	"sort"
)

// SourceFileSnapshot identifies the exact bytes parsed for one loaded file.
type SourceFileSnapshot struct {
	Path   string
	SHA256 [32]byte
	Bytes  int64
}

func snapshotDirectoryInventories(packages map[string]*packageLocation) map[string][]string {
	seen := make(map[string]map[string]struct{})
	for _, location := range packages {
		if location == nil {
			continue
		}
		for _, path := range location.files {
			directory := filepath.Dir(path)
			if seen[directory] == nil {
				seen[directory] = make(map[string]struct{})
			}
			seen[directory][path] = struct{}{}
		}
	}
	inventories := make(map[string][]string, len(seen))
	for directory, paths := range seen {
		ordered := make([]string, 0, len(paths))
		for path := range paths {
			ordered = append(ordered, path)
		}
		sort.Strings(ordered)
		inventories[directory] = ordered
	}
	return inventories
}
