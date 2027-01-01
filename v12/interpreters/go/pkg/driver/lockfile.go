package driver

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Lockfile models the package.lock contents. Everything in it means the same
// on every machine: paths are relative to the file, and it says nothing about
// the standard library or the kernel in use, nor when it was written.
type Lockfile struct {
	Path         string
	Root         string
	Tool         string
	Dependencies []LockedDependency // of the project itself
	Packages     []*LockedPackage
	// Obsolete says that an earlier version of able wrote the file.
	Obsolete bool
}

// LockedPackage captures a single resolved dependency entry.
type LockedPackage struct {
	Name         string
	Version      string
	Source       string
	Checksum     string
	Dependencies []LockedDependency
}

// LockedDependency identifies a dependency edge in the resolved graph.
type LockedDependency struct {
	Key     string // its name in package.yml
	Name    string // the package's name in this file
	Version string
	Dev     bool
}

// Package returns the package with a name, nil when there is none.
func (l *Lockfile) Package(name string) *LockedPackage {
	if l == nil {
		return nil
	}
	for _, pkg := range l.Packages {
		if pkg != nil && pkg.Name == name {
			return pkg
		}
	}
	return nil
}

// NewLockfile constructs a lockfile with metadata seeded for the provided root.
func NewLockfile(root, tool string) *Lockfile {
	return &Lockfile{
		Root:     sanitizeSegment(root),
		Tool:     strings.TrimSpace(tool),
		Packages: []*LockedPackage{},
	}
}

// LoadLockfile parses package.lock from disk.
func LoadLockfile(path string) (*Lockfile, error) {
	if path == "" {
		return nil, fmt.Errorf("lockfile: empty path")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("lockfile: resolve %s: %w", path, err)
	}
	file, err := os.Open(abs)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var raw lockfileDisk
	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)
	if err := decoder.Decode(&raw); err != nil {
		return nil, fmt.Errorf("lockfile: parse %s: %w", abs, err)
	}

	lock := raw.toLockfile()
	lock.Path = abs
	lock.normalize()
	return lock, nil
}

// WriteLockfile serialises the lockfile back to disk. Another process never
// sees half of it.
func WriteLockfile(lock *Lockfile, path string) error {
	if lock == nil {
		return fmt.Errorf("lockfile: nil lockfile")
	}
	if path == "" {
		if lock.Path == "" {
			return fmt.Errorf("lockfile: missing path")
		}
		path = lock.Path
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("lockfile: resolve %s: %w", path, err)
	}

	lock.Path = abs
	lock.normalize()

	data := lock.toDisk()
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(data); err != nil {
		return fmt.Errorf("lockfile: marshal %s: %w", abs, err)
	}
	if err := enc.Close(); err != nil {
		return fmt.Errorf("lockfile: encoder close: %w", err)
	}
	temporary := fmt.Sprintf("%s.%d.tmp", abs, os.Getpid())
	if err := os.WriteFile(temporary, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("lockfile: write %s: %w", abs, err)
	}
	if err := os.Rename(temporary, abs); err != nil {
		_ = os.Remove(temporary)
		return fmt.Errorf("lockfile: write %s: %w", abs, err)
	}
	return nil
}

func (l *Lockfile) normalize() {
	if l == nil {
		return
	}
	l.Root = sanitizeSegment(l.Root)
	l.Tool = strings.TrimSpace(l.Tool)
	sort.SliceStable(l.Packages, func(i, j int) bool {
		return l.Packages[i].Name < l.Packages[j].Name
	})
	for _, pkg := range l.Packages {
		if pkg == nil {
			continue
		}
		pkg.Name = sanitizeSegment(pkg.Name)
		pkg.Version = strings.TrimSpace(pkg.Version)
		pkg.Source = strings.TrimSpace(pkg.Source)
		pkg.Checksum = strings.TrimSpace(pkg.Checksum)
		normalizeEdges(pkg.Dependencies)
	}
	normalizeEdges(l.Dependencies)
}

func normalizeEdges(edges []LockedDependency) {
	for i := range edges {
		edges[i].Name = sanitizeSegment(edges[i].Name)
		edges[i].Key = sanitizeSegment(edges[i].Key)
		edges[i].Version = strings.TrimSpace(edges[i].Version)
		if edges[i].Key == "" {
			edges[i].Key = edges[i].Name
		}
	}
	sort.SliceStable(edges, func(i, j int) bool {
		if edges[i].Key == edges[j].Key {
			return edges[i].Version < edges[j].Version
		}
		return edges[i].Key < edges[j].Key
	})
}

func edgesToDisk(edges []LockedDependency) []lockfileDependency {
	disk := make([]lockfileDependency, 0, len(edges))
	for _, edge := range edges {
		entry := lockfileDependency{Name: edge.Name, Version: edge.Version, Dev: edge.Dev}
		if edge.Key != edge.Name {
			entry.Key = edge.Key
		}
		disk = append(disk, entry)
	}
	return disk
}

func edgesFromDisk(disk []lockfileDependency) []LockedDependency {
	edges := make([]LockedDependency, 0, len(disk))
	for _, entry := range disk {
		edges = append(edges, LockedDependency{Key: entry.Key, Name: entry.Name, Version: entry.Version, Dev: entry.Dev})
	}
	return edges
}

func (l *Lockfile) toDisk() lockfileDisk {
	pkgs := make([]lockfilePackage, 0, len(l.Packages))
	for _, pkg := range l.Packages {
		if pkg == nil {
			continue
		}
		pkgs = append(pkgs, lockfilePackage{
			Name:         pkg.Name,
			Version:      pkg.Version,
			Source:       pkg.Source,
			Checksum:     pkg.Checksum,
			Dependencies: edgesToDisk(pkg.Dependencies),
		})
	}
	return lockfileDisk{
		Root:         l.Root,
		Tool:         l.Tool,
		Dependencies: edgesToDisk(l.Dependencies),
		Packages:     pkgs,
	}
}

type lockfileDisk struct {
	Root         string               `yaml:"root"`
	Generated    string               `yaml:"generated,omitempty"` // only earlier versions wrote it
	Tool         string               `yaml:"tool"`
	Dependencies []lockfileDependency `yaml:"dependencies"`
	Packages     []lockfilePackage    `yaml:"packages"`
}

type lockfilePackage struct {
	Name         string               `yaml:"name"`
	Version      string               `yaml:"version"`
	Source       string               `yaml:"source"`
	Checksum     string               `yaml:"checksum,omitempty"`
	Dependencies []lockfileDependency `yaml:"dependencies"`
}

type lockfileDependency struct {
	Key     string `yaml:"key,omitempty"`
	Name    string `yaml:"name"`
	Version string `yaml:"version"`
	Dev     bool   `yaml:"dev,omitempty"`
}

func (d lockfileDisk) toLockfile() *Lockfile {
	lock := &Lockfile{
		Root:         sanitizeSegment(d.Root),
		Tool:         strings.TrimSpace(d.Tool),
		Dependencies: edgesFromDisk(d.Dependencies),
		Packages:     make([]*LockedPackage, 0, len(d.Packages)),
		Obsolete:     d.Generated != "",
	}
	for _, pkg := range d.Packages {
		lock.Packages = append(lock.Packages, &LockedPackage{
			Name:         sanitizeSegment(pkg.Name),
			Version:      strings.TrimSpace(pkg.Version),
			Source:       strings.TrimSpace(pkg.Source),
			Checksum:     strings.TrimSpace(pkg.Checksum),
			Dependencies: edgesFromDisk(pkg.Dependencies),
		})
	}
	lock.normalize()
	return lock
}
