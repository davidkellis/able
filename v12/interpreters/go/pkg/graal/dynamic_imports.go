package graal

import (
	"archive/zip"
	"bytes"
	"fmt"
	"strings"
	"time"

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

func withJarMetadata(body []byte, path string, metadata []byte) ([]byte, error) {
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
	header := &zip.FileHeader{Name: path, Method: zip.Deflate}
	header.SetModTime(time.Unix(0, 0))
	entry, err := writer.CreateHeader(header)
	if err != nil {
		return nil, err
	}
	if _, err := entry.Write(metadata); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}
