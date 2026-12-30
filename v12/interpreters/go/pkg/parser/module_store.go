package parser

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"able/interpreter-go/pkg/ast"
)

const (
	keptStores    = 4    // directories of other compilers
	storedModules = 4000 // files; a store with more starts anew
)

// moduleStore keeps parsed library modules on disk, by the hash of their
// source, in a directory of this compiler.
var moduleStore struct {
	directory func() string
	clean     sync.Once
}

// StoreModules makes ParseLibraryModule keep modules in the directory that
// directory names, for one build of the parser; none for an empty name. Its
// parent directory holds such directories only.
func StoreModules(directory func() string) {
	moduleStore.directory = sync.OnceValue(directory)
}

// ParseLibraryModule is ParseModule for source that many programs share.
func (p *ModuleParser) ParseLibraryModule(source []byte) (*ast.Module, error) {
	if moduleStore.directory == nil || p == nil || p.phaseObserver != nil {
		return p.ParseModule(source)
	}
	key := sha256.Sum256(source)
	kept := modules.enabled()
	if kept {
		if module := modules.find(key); module != nil {
			return module, nil
		}
	}
	module, err := p.storedModule(key, source)
	if err != nil || !kept {
		return module, err
	}
	return modules.keep(key, len(source), module), nil
}

func (p *ModuleParser) storedModule(key [sha256.Size]byte, source []byte) (*ast.Module, error) {
	directory := moduleStore.directory()
	if directory == "" {
		return p.parseModule(source)
	}
	path := filepath.Join(directory, fmt.Sprintf("%x.ast", key))
	if data, err := os.ReadFile(path); err == nil {
		if root, err := ast.Decode(data); err == nil {
			if module, ok := root.(*ast.Module); ok {
				return module, nil
			}
		}
	}
	module, err := p.parseModule(source)
	if err == nil {
		writeModule(path, module)
	}
	return module, err
}

// writeModule stores a module; a failure only costs a later parse.
func writeModule(path string, module *ast.Module) {
	directory := filepath.Dir(path)
	if os.MkdirAll(directory, 0o700) != nil {
		return
	}
	moduleStore.clean.Do(func() { cleanStores(directory) })
	file, err := os.CreateTemp(directory, ".module-*.tmp")
	if err != nil {
		return
	}
	defer os.Remove(file.Name())
	_, err = file.Write(ast.Encode(module))
	if closeErr := file.Close(); err == nil && closeErr == nil {
		_ = os.Rename(file.Name(), path)
	}
}

// cleanStores removes the stores that were not written to for the longest
// time, and the modules of one that has grown too large.
func cleanStores(current string) {
	if modules, _ := filepath.Glob(filepath.Join(current, "*.ast")); len(modules) > storedModules {
		for _, module := range modules {
			_ = os.Remove(module)
		}
	}
	type store struct {
		path    string
		written time.Time
	}
	var stores []store
	entries, _ := os.ReadDir(filepath.Dir(current))
	for _, entry := range entries {
		if info, err := entry.Info(); err == nil && entry.IsDir() && entry.Name() != filepath.Base(current) {
			stores = append(stores, store{filepath.Join(filepath.Dir(current), entry.Name()), info.ModTime()})
		}
	}
	slices.SortFunc(stores, func(a, b store) int { return b.written.Compare(a.written) })
	for _, old := range stores[min(keptStores, len(stores)):] {
		_ = os.RemoveAll(old.path)
	}
}
