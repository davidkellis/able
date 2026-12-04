// Package reporoot locates the root of the Able source checkout.
package reporoot

import (
	"os"
	"path/filepath"
	"runtime"
	"sync"
)

// maxDepth bounds the upward search from a start directory.
const maxDepth = 16

var (
	once sync.Once
	root string
)

// Path returns the checkout root that contains this source file, or "" when
// the source tree is not available (for example, in a relocated binary).
func Path() string {
	once.Do(func() {
		start := ""
		if _, file, _, ok := runtime.Caller(0); ok {
			start = filepath.Dir(file)
		} else if wd, err := os.Getwd(); err == nil {
			start = wd
		}
		root = From(start)
	})
	return root
}

// From walks up from start and returns the first directory containing a
// .git entry. The entry may be a directory (a normal clone) or a file (a git
// worktree or submodule). It returns "" when no such directory is found.
func From(start string) string {
	if start == "" {
		return ""
	}
	dir := filepath.Clean(start)
	for i := 0; i < maxDepth; i++ {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return ""
}
