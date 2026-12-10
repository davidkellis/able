// Walks a directory tree with filepath.WalkDir counting files and directories.
// usage: go run main.go <root>
package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

func main() {
	root := "/tmp/able-bench-tree"
	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	for round := 0; round < 10; round++ {
		start := time.Now()
		files, dirs := 0, 0
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if path == root {
				return nil
			}
			if entry.IsDir() {
				dirs++
			} else if entry.Type().IsRegular() {
				files++
			}
			return nil
		})
		if err != nil {
			panic(err)
		}
		fmt.Printf("iteration %d files %d dirs %d us %d\n", round, files, dirs, time.Since(start).Microseconds())
	}
}
