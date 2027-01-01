package graal

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

const dynamicImportsPath = "META-INF/able-jvm-imports"

// Only top-level static imports persist here. Rendering the parsed declarations
// preserves aliases and selectors without treating source text as a lexer.
func dynamicImportMetadata(module *ast.Module) []byte {
	if module == nil || len(module.Imports) == 0 {
		return nil
	}
	var out strings.Builder
	out.WriteString("ABLE-JVM-IMPORTS-1\n")
	for _, declaration := range module.Imports {
		out.WriteString("import ")
		for index, part := range declaration.PackagePath {
			if index != 0 {
				out.WriteByte('.')
			}
			out.WriteString(part.Name)
		}
		switch {
		case declaration.Alias != nil:
			fmt.Fprintf(&out, "::%s", declaration.Alias.Name)
		case declaration.IsWildcard:
			out.WriteString(".*")
		case len(declaration.Selectors) != 0:
			out.WriteString(".{")
			for index, selector := range declaration.Selectors {
				if index != 0 {
					out.WriteByte(',')
				}
				out.WriteString(selector.Name.Name)
				if selector.Alias != nil {
					fmt.Fprintf(&out, "::%s", selector.Alias.Name)
				}
			}
			out.WriteByte('}')
		}
		out.WriteByte('\n')
	}
	return []byte(out.String())
}

func withDynamicImports(body []byte, module *ast.Module) ([]byte, error) {
	metadata := dynamicImportMetadata(module)
	if len(metadata) == 0 {
		return body, nil
	}
	return withJarMetadata(body, dynamicImportsPath, metadata)
}

// withJarMetadata adds an entry to a finished jar. The entries before it stay
// as they are; only the directory at the end is written again.
func withJarMetadata(body []byte, path string, metadata []byte) ([]byte, error) {
	old, err := readJarDirectory(body)
	if err != nil {
		return nil, err
	}
	var entry bytes.Buffer
	writer := zip.NewWriter(&entry)
	writer.SetOffset(int64(old.start)) // the new entry takes the directory's place
	if err := writeJarEntry(writer, path, metadata); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	single := entry.Bytes()
	end := single[len(single)-jarEndSize:]
	size := int(binary.LittleEndian.Uint32(end[12:]))
	split := len(single) - jarEndSize - size // the entry, then its directory record
	result := make([]byte, 0, len(body)+len(single))
	result = append(result, body[:old.start]...)
	result = append(result, single[:split]...)
	start := len(result)
	result = append(result, body[old.start:old.start+old.size]...)
	result = append(result, single[split:split+size]...)
	end = binary.LittleEndian.AppendUint32(append([]byte(nil), end[:8]...), 0)
	binary.LittleEndian.PutUint16(end[8:], uint16(old.entries+1))
	binary.LittleEndian.PutUint16(end[10:], uint16(old.entries+1))
	end = binary.LittleEndian.AppendUint32(end, uint32(old.size+size))
	end = binary.LittleEndian.AppendUint32(end, uint32(start))
	return append(append(result, end...), 0, 0), nil
}

const jarEndSize = 22 // the record at the end of a zip archive without a comment

type jarDirectory struct{ start, size, entries int }

func readJarDirectory(body []byte) (jarDirectory, error) {
	if len(body) < jarEndSize || string(body[len(body)-jarEndSize:][:4]) != "PK\x05\x06" {
		return jarDirectory{}, errors.New("a jar without an end record")
	}
	end := body[len(body)-jarEndSize:]
	directory := jarDirectory{int(binary.LittleEndian.Uint32(end[16:])), int(binary.LittleEndian.Uint32(end[12:])), int(binary.LittleEndian.Uint16(end[10:]))}
	if directory.start+directory.size != len(body)-jarEndSize || directory.entries >= 0xffff-1 {
		return jarDirectory{}, errors.New("a jar with an unexpected directory")
	}
	return directory, nil
}
