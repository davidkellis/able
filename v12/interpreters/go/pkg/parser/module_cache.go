package parser

import (
	"container/list"
	"crypto/sha256"
	"sync"

	"able/interpreter-go/pkg/ast"
)

// moduleCache keeps parsed modules by the hash of their source, which alone
// determines them. It hands out copies: the compiler changes syntax trees.
type moduleCache struct {
	sync.Mutex
	limit, size int // in bytes of source
	entries     map[[sha256.Size]byte]*list.Element
	recent      list.List // of *cachedModule, last used first
}

type cachedModule struct {
	key    [sha256.Size]byte
	size   int
	module *ast.Module
	tree   bool
}

var modules moduleCache

// KeepModules makes every ModuleParser of this process reuse the modules it
// parsed before, for at most limit bytes of source; 0 keeps none.
func KeepModules(limit int) {
	modules.Lock()
	defer modules.Unlock()
	modules.limit, modules.size = limit, 0
	modules.entries = map[[sha256.Size]byte]*list.Element{}
	modules.recent.Init()
}

func (c *moduleCache) enabled() bool {
	c.Lock()
	defer c.Unlock()
	return c.limit > 0
}

func (c *moduleCache) find(key [sha256.Size]byte) *ast.Module {
	c.Lock()
	element := c.entries[key]
	if element != nil {
		c.recent.MoveToFront(element)
	}
	c.Unlock()
	if element == nil {
		return nil
	}
	return element.Value.(*cachedModule).copy()
}

func (m *cachedModule) copy() *ast.Module {
	if m.tree {
		return ast.CopyTree(m.module)
	}
	return ast.Copy(m.module)
}

// moduleBaseSize is added to the length of a source. The tree of a short one is
// many times as large, and a program can evaluate thousands of them.
const moduleBaseSize = 4 << 10

// keep stores module and returns a copy for the caller to use instead.
func (c *moduleCache) keep(key [sha256.Size]byte, size int, module *ast.Module) *ast.Module {
	size += moduleBaseSize
	if size > c.limit {
		return module
	}
	kept := &cachedModule{key: key, size: size, module: module, tree: ast.IsTree(module)}
	copied := kept.copy()
	c.Lock()
	defer c.Unlock()
	if c.entries[key] != nil {
		return copied // another parser was faster
	}
	c.entries[key] = c.recent.PushFront(kept)
	for c.size += size; c.size > c.limit; {
		oldest := c.recent.Back()
		c.recent.Remove(oldest)
		dropped := oldest.Value.(*cachedModule)
		delete(c.entries, dropped.key)
		c.size -= dropped.size
	}
	return copied
}

// ParseModule parses Able source into the canonical AST module.
func (p *ModuleParser) ParseModule(source []byte) (*ast.Module, error) {
	if p == nil || p.phaseObserver != nil || !modules.enabled() {
		return p.parseModule(source)
	}
	key := sha256.Sum256(source)
	if module := modules.find(key); module != nil {
		return module, nil
	}
	module, err := p.parseModule(source)
	if err != nil {
		return nil, err
	}
	return modules.keep(key, len(source), module), nil
}
