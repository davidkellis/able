package programcache

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	maxRetainedEntries = 1024
	maxRetainedBytes   = int64(512 << 20)
	stagingMaxAge      = time.Hour
)

type retainedEntry struct {
	path    string
	size    int64
	modTime time.Time
}

// pruneBestEffort bounds unreachable exact-key records and removes abandoned
// staging files. It runs only after a cold publication, never on warm hits.
func (cache *Cache) pruneBestEffort(protected string) {
	entries, err := os.ReadDir(cache.root)
	if err != nil {
		return
	}
	now := time.Now()
	retained := make([]retainedEntry, 0, len(entries))
	var total int64
	for _, entry := range entries {
		path := filepath.Join(cache.root, entry.Name())
		info, infoErr := entry.Info()
		if infoErr != nil || !info.Mode().IsRegular() {
			continue
		}
		if strings.HasPrefix(entry.Name(), ".image-staging-") {
			if now.Sub(info.ModTime()) > stagingMaxAge {
				_ = os.Remove(path)
			}
			continue
		}
		if !strings.HasSuffix(entry.Name(), ".image") {
			continue
		}
		retained = append(retained, retainedEntry{
			path:    path,
			size:    info.Size(),
			modTime: info.ModTime(),
		})
		total += info.Size()
	}
	sort.Slice(retained, func(i, j int) bool {
		if retained[i].modTime.Equal(retained[j].modTime) {
			return retained[i].path < retained[j].path
		}
		return retained[i].modTime.Before(retained[j].modTime)
	})
	for len(retained) > maxRetainedEntries || total > maxRetainedBytes {
		oldest := retained[0]
		retained = retained[1:]
		if oldest.path == protected {
			retained = append(retained, oldest)
			if len(retained) == 1 {
				break
			}
			continue
		}
		if os.Remove(oldest.path) == nil {
			total -= oldest.size
		}
	}
}
