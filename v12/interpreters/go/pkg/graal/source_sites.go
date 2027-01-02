package graal

import (
	"bytes"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"

	"able/interpreter-go/pkg/ast"
)

const sourceSitesPath = "META-INF/able-source-sites"

type sourcePosition struct{ pc, site int }

var sourceSites []string
var sourceSiteIDs map[string]int
var sourceOrigins map[ast.Node]string

// libraryOrigins has the files of the nodes of packages that were lowered
// before a unit of loaded code (kept_library.go); sourceOrigins then has those
// of the unit alone. libraryOriginFiles lists its files.
var libraryOrigins map[ast.Node]string
var libraryOriginFiles []string

func originOf(node ast.Node) string {
	if path := sourceOrigins[node]; path != "" {
		return path
	}
	return libraryOrigins[node]
}

var inlineSourceOrigins map[ast.Node][]ast.Node

func sourceFile(node ast.Node, fallback string) string {
	if path := originOf(node); path != "" {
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
	previous := g.a.sourceSite
	g.a.setSource(g.sourceSite(node))
	return func() { g.a.setSource(previous) }
}

// sourceSite is the number of the position of node, which has one.
func (g *gen) sourceSite(node ast.Node) int {
	span := node.Span()
	location := writtenPosition(sourceFile(node, g.file), span.Start.Line, span.Start.Column)
	for _, caller := range inlineSourceOrigins[node] {
		span := caller.Span()
		location += "\n" + writtenPosition(sourceFile(caller, g.file), span.Start.Line, span.Start.Column)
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
	return id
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

// lineNumbers is the LineNumberTable: the source site of each position as its
// line. Sites past the largest line, 65535, are returned for splitProgramClass
// to number for each class.
func (a *assembler) lineNumbers() (table []byte, far []int) {
	var body bytes.Buffer
	var positions []sourcePosition
	for _, position := range a.sourcePositions {
		if position.pc < len(a.code) {
			positions = append(positions, position)
		}
	}
	if len(positions) == 0 {
		return nil, nil
	}
	writeU2(&body, uint16(len(positions)))
	for _, position := range positions {
		writeU2(&body, uint16(position.pc))
		if position.site > 0xffff {
			far = make([]int, len(positions))
			writeU2(&body, 0) // no site
			continue
		}
		writeU2(&body, uint16(position.site))
	}
	for i := range far {
		far[i] = positions[i].site
	}
	return body.Bytes(), far
}

// partSites are the sites that the lines of Program and its parts stand for,
// in a program with more sites than one class can number.
var partSites map[string][]int

func sourceMetadata() []byte {
	var result strings.Builder
	result.WriteString("ABLE-SOURCE-SITES-1\n")
	write := func(location string) {
		result.WriteString(base64.StdEncoding.EncodeToString([]byte(location)))
		result.WriteByte('\n')
	}
	for _, location := range sourceSites {
		write(location)
	}
	for _, class := range sortedKeys(partSites) {
		result.WriteString("#" + javaClassName(class) + "\n")
		for _, site := range partSites[class] {
			write(sourceSites[site-1])
		}
	}
	return []byte(result.String())
}

func (a *assembler) ldcClass(class string) {
	a.push(vinfo{kind: vtObject, class: "java/lang/Class"})
	a.insnIndex(0x13, a.pool.classIndex(class))
}
