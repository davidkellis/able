package programcache

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticabi/programlower"
	"able/interpreter-go/pkg/driver"
)

const SchemaVersion uint16 = 1

var ErrInputsChanged = errors.New("semantic image cache inputs changed after loading")

type KeyInputs struct {
	ToolchainIdentity string
	EntryPath         string
	Profile           string
	SourceRoot        string
	ProgramID         uint64
	IncludeTests      bool
	SearchRoots       []driver.SearchPath
	ResolverOverrides map[string]string
	Loaded            *driver.Program
	LoweringOptions   programlower.Options
	Supported         []semanticabi.ProgramFeatureSupport
}

type Key struct {
	Digest      [32]byte
	SourceFiles int
	SourceBytes int64
}

func (key Key) Hex() string {
	return hex.EncodeToString(key.Digest[:])
}

func BuildKey(inputs KeyInputs) (Key, error) {
	if strings.TrimSpace(inputs.ToolchainIdentity) == "" {
		return Key{}, fmt.Errorf("semantic image cache: empty toolchain identity")
	}
	if inputs.Loaded == nil || inputs.Loaded.Entry == nil || len(inputs.Loaded.Modules) == 0 {
		return Key{}, fmt.Errorf("semantic image cache: empty loaded program")
	}
	if inputs.ProgramID == 0 {
		return Key{}, fmt.Errorf("semantic image cache: program id zero is invalid")
	}
	entry, err := canonicalPath(inputs.EntryPath)
	if err != nil {
		return Key{}, fmt.Errorf("semantic image cache: entry path: %w", err)
	}
	sourceRoot, err := canonicalPath(inputs.SourceRoot)
	if err != nil {
		return Key{}, fmt.Errorf("semantic image cache: source root: %w", err)
	}

	digest := sha256.New()
	writeUint(digest, "cache-schema", uint64(SchemaVersion))
	writeUint(digest, "program-format", uint64(semanticabi.ProgramFormatVersion))
	writeBytes(digest, "semantic-identity", semanticabi.ManifestIdentity[:])
	writeString(digest, "toolchain", inputs.ToolchainIdentity)
	writeString(digest, "entry", filepath.ToSlash(entry))
	writeString(digest, "profile", inputs.Profile)
	writeString(digest, "source-root", filepath.ToSlash(sourceRoot))
	writeUint(digest, "program-id", inputs.ProgramID)
	writeBool(digest, "include-tests", inputs.IncludeTests)

	for index, root := range inputs.SearchRoots {
		path, pathErr := canonicalPath(root.Path)
		if pathErr != nil {
			return Key{}, fmt.Errorf("semantic image cache: search root %q: %w", root.Path, pathErr)
		}
		writeUint(digest, "root-index", uint64(index))
		writeString(digest, "root-path", filepath.ToSlash(path))
		writeUint(digest, "root-kind", uint64(root.Kind))
		writeString(digest, "root-source", root.StdlibSource.String())
	}
	writeSortedMap(digest, "resolver", inputs.ResolverOverrides)
	writeSortedMap(digest, "lowering-host", inputs.LoweringOptions.HostFunctions)

	supported := append([]semanticabi.ProgramFeatureSupport(nil), inputs.Supported...)
	sort.Slice(supported, func(i, j int) bool {
		if supported[i].Kind != supported[j].Kind {
			return supported[i].Kind < supported[j].Kind
		}
		return supported[i].Name < supported[j].Name
	})
	for _, feature := range supported {
		writeUint(digest, "support-kind", uint64(feature.Kind))
		writeString(digest, "support-name", feature.Name)
	}

	snapshots, loadedDirectories, err := loadedSourceSnapshots(inputs.Loaded)
	if err != nil {
		return Key{}, err
	}
	var sourceBytes int64
	for _, snapshot := range snapshots {
		content, readErr := os.ReadFile(snapshot.Path)
		if readErr != nil {
			return Key{}, fmt.Errorf("%w: read loaded source %s: %v", ErrInputsChanged, snapshot.Path, readErr)
		}
		current := sha256.Sum256(content)
		if current != snapshot.SHA256 || int64(len(content)) != snapshot.Bytes {
			return Key{}, fmt.Errorf("%w: loaded source %s", ErrInputsChanged, snapshot.Path)
		}
		sourceBytes += snapshot.Bytes
		writeString(digest, "source-path", filepath.ToSlash(snapshot.Path))
		writeBytes(digest, "source-sha256", snapshot.SHA256[:])
		writeUint(digest, "source-bytes", uint64(snapshot.Bytes))
	}

	for _, directory := range loadedDirectories {
		expected, ok := inputs.Loaded.DirectoryInventories[directory]
		if !ok {
			return Key{}, fmt.Errorf("semantic image cache: no loader inventory for %s", directory)
		}
		current, inventoryErr := currentDirectoryInventory(directory, inputs.IncludeTests)
		if inventoryErr != nil {
			return Key{}, fmt.Errorf("%w: inventory %s: %v", ErrInputsChanged, directory, inventoryErr)
		}
		if !equalPaths(expected, current) {
			return Key{}, fmt.Errorf("%w: directory inventory %s", ErrInputsChanged, directory)
		}
		writeString(digest, "inventory-directory", filepath.ToSlash(directory))
		for _, path := range expected {
			writeString(digest, "inventory-file", filepath.ToSlash(path))
		}
	}

	metadata := collectMetadataPaths(snapshots)
	for _, path := range metadata {
		content, readErr := os.ReadFile(path)
		if readErr != nil {
			return Key{}, fmt.Errorf("semantic image cache: read metadata %s: %w", path, readErr)
		}
		contentDigest := sha256.Sum256(content)
		sourceBytes += int64(len(content))
		writeString(digest, "metadata-path", filepath.ToSlash(path))
		writeBytes(digest, "metadata-sha256", contentDigest[:])
	}

	var result Key
	copy(result.Digest[:], digest.Sum(nil))
	result.SourceFiles = len(snapshots) + len(metadata)
	result.SourceBytes = sourceBytes
	return result, nil
}

func loadedSourceSnapshots(loaded *driver.Program) ([]driver.SourceFileSnapshot, []string, error) {
	byPath := make(map[string]driver.SourceFileSnapshot)
	directories := make(map[string]struct{})
	for _, module := range loaded.Modules {
		if module == nil {
			continue
		}
		if len(module.SourceFiles) != len(module.Files) {
			return nil, nil, fmt.Errorf("semantic image cache: package %s lacks exact loader source snapshots", module.Package)
		}
		for _, source := range module.SourceFiles {
			path, err := canonicalPath(source.Path)
			if err != nil {
				return nil, nil, err
			}
			source.Path = path
			byPath[path] = source
			directories[filepath.Dir(path)] = struct{}{}
		}
	}
	snapshots := make([]driver.SourceFileSnapshot, 0, len(byPath))
	for _, source := range byPath {
		snapshots = append(snapshots, source)
	}
	sort.Slice(snapshots, func(i, j int) bool { return snapshots[i].Path < snapshots[j].Path })
	orderedDirectories := make([]string, 0, len(directories))
	for directory := range directories {
		orderedDirectories = append(orderedDirectories, directory)
	}
	sort.Strings(orderedDirectories)
	return snapshots, orderedDirectories, nil
}

func currentDirectoryInventory(directory string, includeTests bool) ([]string, error) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, err
	}
	paths := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".able") {
			continue
		}
		if !includeTests && isTestModule(entry.Name()) {
			continue
		}
		paths = append(paths, filepath.Join(directory, entry.Name()))
	}
	sort.Strings(paths)
	return paths, nil
}

func isTestModule(name string) bool {
	return strings.HasSuffix(name, ".test.able") || strings.HasSuffix(name, ".spec.able")
}

func equalPaths(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		leftPath, leftErr := canonicalPath(left[index])
		rightPath, rightErr := canonicalPath(right[index])
		if leftErr != nil || rightErr != nil || leftPath != rightPath {
			return false
		}
	}
	return true
}

func collectMetadataPaths(snapshots []driver.SourceFileSnapshot) []string {
	paths := make(map[string]struct{})
	for _, snapshot := range snapshots {
		for directory := filepath.Dir(snapshot.Path); ; directory = filepath.Dir(directory) {
			for _, name := range []string{"package.yml", "package.lock"} {
				path := filepath.Join(directory, name)
				if info, err := os.Stat(path); err == nil && !info.IsDir() {
					paths[path] = struct{}{}
				}
			}
			parent := filepath.Dir(directory)
			if parent == directory {
				break
			}
		}
	}
	ordered := make([]string, 0, len(paths))
	for path := range paths {
		ordered = append(ordered, path)
	}
	sort.Strings(ordered)
	return ordered
}

func canonicalPath(path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", fmt.Errorf("empty path")
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return filepath.Clean(absolute), nil
}

func writeSortedMap(digest hash.Hash, label string, values map[string]string) {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		writeString(digest, label+"-key", key)
		writeString(digest, label+"-value", values[key])
	}
}

func writeBool(digest hash.Hash, label string, value bool) {
	if value {
		writeUint(digest, label, 1)
		return
	}
	writeUint(digest, label, 0)
}

func writeUint(digest hash.Hash, label string, value uint64) {
	var encoded [8]byte
	binary.BigEndian.PutUint64(encoded[:], value)
	writeBytes(digest, label, encoded[:])
}

func writeString(digest hash.Hash, label, value string) {
	writeBytes(digest, label, []byte(value))
}

func writeBytes(digest hash.Hash, label string, value []byte) {
	var size [8]byte
	binary.BigEndian.PutUint64(size[:], uint64(len(value)))
	digest.Write([]byte(label))
	digest.Write([]byte{0})
	digest.Write(size[:])
	digest.Write(value)
}

func keyEqual(left, right [32]byte) bool {
	return bytes.Equal(left[:], right[:])
}
