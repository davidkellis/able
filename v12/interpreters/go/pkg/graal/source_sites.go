package graal

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"able/interpreter-go/pkg/ast"
)

type sourcePosition struct{ pc, site int }

var sourceSites []string
var sourceSiteIDs map[string]int
var sourceOrigins map[ast.Node]string
var inlineSourceOrigins map[ast.Node][]ast.Node

func sourceFile(node ast.Node, fallback string) string {
	if path := sourceOrigins[node]; path != "" {
		fallback = path
	}
	written, known := writtenSourceFiles[fallback]
	if !known {
		written = writtenSourceFile(fallback)
		writtenSourceFiles[fallback] = written
	}
	return written
}

// writtenSourceFiles has the paths as positions name them.
var writtenSourceFiles = map[string]string{}

func writtenSourceFile(path string) string {
	if filepath.IsAbs(path) {
		if cwd, err := os.Getwd(); err == nil {
			if rel, err := filepath.Rel(cwd, path); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				path = rel
			}
		}
	}
	return filepath.ToSlash(path)
}

func (g *gen) source(node ast.Node) func() {
	if g.a == nil || node == nil || node.Span().Start.Line == 0 {
		return func() {}
	}
	span := node.Span()
	location := fmt.Sprintf("%s:%d:%d", sourceFile(node, g.file), span.Start.Line, span.Start.Column)
	for _, caller := range inlineSourceOrigins[node] {
		span := caller.Span()
		location += fmt.Sprintf("\n%s:%d:%d", sourceFile(caller, g.file), span.Start.Line, span.Start.Column)
	}
	if g.expansion != nil {
		location += g.expansion.callers
	}
	id := sourceSiteIDs[location]
	if id == 0 {
		sourceSites = append(sourceSites, location)
		g.noteSiteNode(node)
		id = len(sourceSites)
		sourceSiteIDs[location] = id
	}
	previous := g.a.sourceSite
	g.a.setSource(id)
	return func() { g.a.setSource(previous) }
}

func (a *assembler) setSource(site int) {
	if site == a.sourceSite {
		return
	}
	a.sourceSite = site
	position := sourcePosition{pc: len(a.code), site: site}
	if n := len(a.sourcePositions); n > 0 && a.sourcePositions[n-1].pc == position.pc {
		a.sourcePositions[n-1] = position
	} else {
		a.sourcePositions = append(a.sourcePositions, position)
	}
}

func (a *assembler) lineNumbers() []byte {
	var body bytes.Buffer
	var positions []sourcePosition
	for _, position := range a.sourcePositions {
		if position.pc < len(a.code) {
			positions = append(positions, position)
		}
	}
	if len(positions) == 0 {
		return nil
	}
	writeU2(&body, uint16(len(positions)))
	for _, position := range positions {
		writeU2(&body, uint16(position.pc))
		writeU2(&body, uint16(position.site))
	}
	return body.Bytes()
}

func sourceMetadata() []byte {
	var result strings.Builder
	result.WriteString("ABLE-SOURCE-SITES-1\n")
	for _, location := range sourceSites {
		result.WriteString(base64.StdEncoding.EncodeToString([]byte(location)))
		result.WriteByte('\n')
	}
	return []byte(result.String())
}

func (a *assembler) ldcClass(class string) {
	a.push(vinfo{kind: vtObject, class: "java/lang/Class"})
	a.insnIndex(0x13, a.pool.classIndex(class))
}
