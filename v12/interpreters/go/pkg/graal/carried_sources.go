package graal

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"able/interpreter-go/internal/moduleenv"
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
)

// A built program carries the sources that code loaded at run time can import:
// those of its project, its dependencies and its library. It may run where the
// sources are gone, or beside others. They lie in the jar under their absolute
// paths. The running program writes them to a directory (DynSource.carried) and
// names that directory to the compiler, which reads the files there and still
// knows them by their own paths, so their types are the program's types.
const (
	carriedSourcesPath = "META-INF/able-jvm-sources/"
	carriedIndexName   = "index.json"
	carriedFilesName   = "files"
)

// carrySources asks for a jar with its sources.
var carrySources bool

type carriedProgram struct {
	Paths []driver.SearchPath `json:"paths"`
	// Identities are the declaration paths that are not simply the file's path.
	Identities map[string]string `json:"identities,omitempty"`

	files string // the directory that stands for the root of the file system
}

// carried is the program that the current compilation extends, if it has its
// sources with it.
var carried *carriedProgram

func withCarriedSources(body []byte, entry string) ([]byte, error) {
	entry, err := filepath.Abs(entry)
	if err != nil {
		return nil, err
	}
	paths, err := moduleenv.EntrySearchPaths(entry)
	if err != nil {
		return nil, err
	}
	index := carriedProgram{Paths: carriedPaths(entry, paths), Identities: map[string]string{}}
	files, err := driver.SourceFiles(entry, index.Paths)
	if err != nil {
		return nil, err
	}
	for _, path := range append([]driver.SearchPath{{Path: entry}}, index.Paths...) {
		// The manifest above a root's directory names the packages in it.
		if manifest, err := moduleenv.FindManifest(path.Path); err == nil && !slices.Contains(files, manifest) {
			files = append(files, manifest)
		}
	}
	archive, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return nil, err
	}
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for _, file := range archive.File {
		if err := writer.Copy(file); err != nil {
			return nil, err
		}
	}
	for _, file := range files {
		if compilerTestModule(file) && !compilerIncludeTests {
			continue
		}
		source, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		if identity := declarationPath(file); identity != file {
			index.Identities[file] = identity
		}
		if err := writeJarEntry(writer, carriedSourcesPath+carriedFilesName+filepath.ToSlash(file), source); err != nil {
			return nil, err
		}
	}
	metadata, err := json.Marshal(index)
	if err != nil {
		return nil, err
	}
	if err := writeJarEntry(writer, carriedSourcesPath+carriedIndexName, metadata); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

// carriedPaths leaves out the directory the build ran in, unless the program
// has packages from there: it can be anything.
func carriedPaths(entry string, paths []driver.SearchPath) []driver.SearchPath {
	own, err := driver.SourceRoot(entry)
	if err != nil {
		own = filepath.Dir(entry)
	}
	within := func(dir, file string) bool {
		return strings.HasPrefix(file, strings.TrimSuffix(dir, string(filepath.Separator))+string(filepath.Separator))
	}
	return slices.DeleteFunc(slices.Clone(paths), func(path driver.SearchPath) bool {
		if path.Kind == driver.RootStdlib || path.Project || path.StdlibSource != driver.StdlibSourceWorkspace ||
			path.Path == own || within(own, path.Path) {
			return false
		}
		if scopedProgram != nil {
			for _, module := range scopedProgram.Modules {
				for _, file := range module.Files {
					if within(path.Path, file.Path) && !within(own, file.Path) {
						return false
					}
				}
			}
		}
		return true
	})
}

// readCarriedProgram opens the directory that the running program wrote.
func readCarriedProgram(dir string) (*carriedProgram, error) {
	if dir == "" {
		return nil, nil
	}
	body, err := os.ReadFile(filepath.Join(dir, carriedIndexName))
	if err != nil {
		return nil, err
	}
	program := &carriedProgram{files: filepath.Join(dir, carriedFilesName)}
	return program, json.Unmarshal(body, program)
}

// stored is where the file with the given path is now.
func (c *carriedProgram) stored(path string) string {
	if c == nil || !filepath.IsAbs(path) {
		return path
	}
	candidate := filepath.Join(c.files, path)
	if _, err := os.Stat(candidate); err == nil {
		return candidate
	}
	return path
}

// original is the path that the program knows a file by.
func (c *carriedProgram) original(path string) string {
	if c != nil {
		if rest, ok := strings.CutPrefix(path, c.files); ok && strings.HasPrefix(rest, string(filepath.Separator)) {
			return rest
		}
	}
	return path
}

func (c *carriedProgram) hideStorage(text string) string {
	if c == nil {
		return text
	}
	return strings.ReplaceAll(text, c.files+string(filepath.Separator), string(filepath.Separator))
}

// searchPaths are the program's own. Only directories that the environment
// names come after them, for packages that the program does not have.
func (c *carriedProgram) searchPaths() []driver.SearchPath {
	paths := slices.Clone(c.Paths)
	known := map[string]bool{"able": true, "kernel": true}
	for i := range paths {
		paths[i].Path = c.stored(paths[i].Path)
		if name, err := driver.RootPackage(paths[i]); err == nil {
			known[name] = true
		}
	}
	for _, variable := range []string{"ABLE_PATH", "ABLE_MODULE_PATHS"} {
		for _, dir := range moduleenv.SplitPathListEnv(os.Getenv(variable)) {
			path := driver.SearchPath{Path: dir, StdlibSource: driver.StdlibSourceEnv}
			if name, err := driver.RootPackage(path); err == nil && !known[name] {
				known[name] = true
				paths = append(paths, path)
			}
		}
	}
	return paths
}

// runtimeSearchPaths are where code loaded at run time finds packages.
func runtimeSearchPaths(entry string) ([]driver.SearchPath, error) {
	if carried != nil {
		return carried.searchPaths(), nil
	}
	return moduleenv.EntrySearchPaths(entry)
}

// loadProgram loads a program whose files go by their own paths.
func loadProgram(loader *driver.Loader, entry string, options driver.LoadOptions) (*driver.Program, error) {
	program, err := loader.LoadWithOptions(entry, options)
	if err != nil || carried == nil {
		return program, err
	}
	for _, module := range program.Modules {
		if slices.Contains(options.Kept, module) {
			continue
		}
		for i := range module.Files {
			module.Files[i] = carried.original(module.Files[i])
		}
		for i := range module.SourceFiles {
			module.SourceFiles[i].Path = carried.original(module.SourceFiles[i].Path)
		}
		origins := make(map[ast.Node]string, len(module.NodeOrigins))
		for node, origin := range module.NodeOrigins {
			origins[node] = carried.original(origin)
		}
		module.NodeOrigins = origins
	}
	return program, nil
}

// readSource reads a source file by the path that the program knows it by.
func readSource(path string) ([]byte, error) { return os.ReadFile(carried.stored(path)) }

// hiddenStorageError is an error whose text has the files' own paths.
type hiddenStorageError struct {
	error
	text string
}

func (e hiddenStorageError) Error() string { return e.text }
func (e hiddenStorageError) Unwrap() error { return e.error }
