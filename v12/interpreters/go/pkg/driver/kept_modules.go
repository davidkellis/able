package driver

import (
	"crypto/sha256"
	"os"
	"reflect"
	"slices"
)

// packagePlace is what a module follows from besides the text of its files:
// where its root is, what the imports in it mean and which are allowed.
type packagePlace struct {
	rootDir, rootName string
	kind              RootKind
	names             *importNames
	listed            *listedImports
}

func placeOf(loc *packageLocation) *packagePlace {
	return &packagePlace{loc.rootDir, loc.rootName, loc.kind, loc.names, loc.listed}
}

// keptModules are the modules of LoadOptions.Kept that one load can take.
type keptModules struct {
	byName map[string]*Module
	found  map[string]*Module // the answers so far: every file is read once
}

func newKeptModules(modules []*Module) *keptModules {
	k := &keptModules{byName: map[string]*Module{}, found: map[string]*Module{}}
	for _, module := range modules {
		if module.place != nil {
			k.byName[module.Package] = module
		}
	}
	return k
}

// find returns the kept module of a package if its files are the same as then.
func (k *keptModules) find(name string, loc *packageLocation) *Module {
	module := k.byName[name]
	if module == nil {
		return nil
	}
	found, asked := k.found[name]
	if !asked {
		if module.unchanged(loc) {
			found = module
		}
		k.found[name] = found
	}
	return found
}

func (m *Module) unchanged(loc *packageLocation) bool {
	if len(loc.files) != len(m.read) || !reflect.DeepEqual(placeOf(loc), m.place) {
		return false
	}
	for _, path := range loc.files {
		at := slices.IndexFunc(m.read, func(file SourceFileSnapshot) bool { return file.Path == path })
		if at < 0 {
			return false
		}
		source, err := os.ReadFile(path)
		if err != nil || int64(len(source)) != m.read[at].Bytes || sha256.Sum256(source) != m.read[at].SHA256 {
			return false
		}
	}
	return true
}
