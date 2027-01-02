package graal

import (
	"crypto/sha256"
	"debug/elf"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"sync"
)

const dynamicCodeContextPath = "META-INF/able-jvm-code-context"

var codeCompilerOnce sync.Once
var codeCompilerHash string
var codeCompilerError error

func codeContextFileHash(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}

// compilerHash identifies the running compiler.
func compilerHash() (string, error) {
	codeCompilerOnce.Do(func() {
		path, err := os.Executable()
		if err != nil {
			codeCompilerError = err
			return
		}
		if codeCompilerHash = goBuildID(path); codeCompilerHash == "" {
			codeCompilerHash, codeCompilerError = codeContextFileHash(path)
		}
	})
	return codeCompilerHash, codeCompilerError
}

// goBuildID reads the linker's build ID, whose last part is a hash of the
// binary's content; hashing the binary would take a third of a small compile.
// It is empty for other formats and for a binary linked without one.
func goBuildID(path string) string {
	file, err := elf.Open(path)
	if err != nil {
		return ""
	}
	defer file.Close()
	section := file.Section(".note.go.buildid")
	if section == nil {
		return ""
	}
	note, err := section.Data()
	const header = 16 // sizes, type and the name "Go"
	if err != nil || len(note) < header {
		return ""
	}
	size := int(file.ByteOrder.Uint32(note[4:]))
	if size > len(note)-header {
		return ""
	}
	id := string(note[header : header+size])
	if strings.Count(id, "/") != 3 {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(id)))
}

// Equal source is sufficient only with the same compiler, imported inputs and
// live storage contracts. Generated entry wrappers do not change that graph.
func dynamicCodeContext(state dynamicDeclarationState) ([]byte, error) {
	if _, err := compilerHash(); err != nil {
		return nil, err
	}
	records := mergeDynamicDeclarations(state.declarations, state.templates)
	sort.Slice(records, func(i, j int) bool {
		if records[i].key != records[j].key {
			return records[i].key < records[j].key
		}
		if records[i].origin != records[j].origin {
			return records[i].origin < records[j].origin
		}
		return records[i].source < records[j].source
	})
	var declarations [][3]string
	ignored := map[string]bool{}
	for _, record := range records {
		ignored[record.origin] = true
		if record.key != "function:main" {
			declarations = append(declarations, [3]string{record.key, record.origin, record.source})
		}
	}
	if dynamicDeclarationContext != nil {
		ignored[dynamicDeclarationContext.file] = true
	}
	dependencies := map[string]string{}
	origins := map[string]bool{}
	for _, path := range libraryOriginFiles {
		origins[path] = true
	}
	for _, path := range sourceOrigins {
		origins[path] = true
	}
	for path := range origins {
		if ignored[path] || path == "" {
			continue
		}
		if _, found := dependencies[path]; found {
			continue
		}
		if sources := packageSources[path]; sources != "" {
			dependencies[path] = sources // a generated node names its package
			continue
		}
		hash, err := codeContextFileHash(carried.stored(path))
		if err != nil {
			// Supplied kernel ASTs can carry logical origins such as
			// able.kernel. An unavailable proof disables Program sharing;
			// it must not reject an otherwise valid compilation.
			return nil, nil
		}
		dependencies[path] = hash
	}
	inputs := []any{codeCompilerHash, declarations, state.globals, state.nominals, state.prefixes, dependencies}
	if imports := dynamicTypeImportsMetadata(); len(imports) != 0 {
		inputs = append(inputs, fmt.Sprintf("%x", sha256.Sum256(imports)))
	}
	body, err := json.Marshal(inputs)
	if err != nil {
		return nil, err
	}
	return []byte(fmt.Sprintf("ABLE-JVM-CODE-CONTEXT-1\n%x\n", sha256.Sum256(body))), nil
}

func withDynamicCodeContext(body []byte, state dynamicDeclarationState) ([]byte, error) {
	context, err := dynamicCodeContext(state)
	if err != nil {
		return nil, err
	}
	if len(context) == 0 {
		return body, nil
	}
	return withJarMetadata(body, dynamicCodeContextPath, context)
}
