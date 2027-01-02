package graal

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// A dynamic definition is compiled as one unit with the package's earlier
// definitions, in a file that nobody else knows. Messages and the positions of
// runtime errors name the package instead, and the line and column in the text
// that was given to `def` or `eval`: `plugins.miner:3:5`.

// dynamicUnit describes the unit that is being compiled.
type dynamicUnit struct {
	File    string     `json:"file"`
	Package string     `json:"package"`
	Parts   []unitPart `json:"parts"`
	Private []string   `json:"private,omitempty"` // names that only the package can use

	header string // the package that the text itself names
}

// unitPart says where the unit's text from a line and column on comes from.
type unitPart struct {
	Line   int       `json:"line"`
	Column int       `json:"column"`
	Source textPlace `json:"source"`
}

// textPlace is a position in a supplied text; the zero value is no position.
type textPlace struct{ Line, Column int }

var compilingUnit *dynamicUnit

// dynamicUnitPackage is the package that the request names.
var dynamicUnitPackage string

// unitText writes the text of a unit and notes where it comes from.
type unitText struct {
	strings.Builder
	parts []unitPart
	line  int // of the end
}

func (t *unitText) add(fragment string, places ...fragmentPlace) {
	line := t.line + 1 // a fragment starts on a line of its own
	t.line += strings.Count(fragment, "\n") + 1
	if len(places) == 0 {
		places = []fragmentPlace{{}}
	}
	for _, place := range places {
		before := fragment[:min(place.Offset, len(fragment))]
		t.parts = append(t.parts, unitPart{Line: line + strings.Count(before, "\n"),
			Column: len(before) - strings.LastIndexByte(before, '\n'), Source: place.At})
	}
	t.WriteString(fragment + "\n")
}

// fragmentPlace is where a fragment's text from an offset on comes from.
type fragmentPlace struct {
	Offset int
	At     textPlace
}

func encodePlaces(places []fragmentPlace) string {
	var parts []string
	for _, place := range places {
		parts = append(parts, fmt.Sprintf("%d:%d:%d", place.Offset, place.At.Line, place.At.Column))
	}
	return strings.Join(parts, ",")
}

func decodePlaces(text string) (places []fragmentPlace, err error) {
	for _, part := range strings.Split(text, ",") {
		if part == "" {
			continue
		}
		var place fragmentPlace
		if _, err := fmt.Sscanf(part, "%d:%d:%d", &place.Offset, &place.At.Line, &place.At.Column); err != nil {
			return nil, fmt.Errorf("invalid dynamic declaration position %q", part)
		}
		places = append(places, place)
	}
	return places, nil
}

// named reports whether a path names the unit's file.
func (u *dynamicUnit) named(path string) bool {
	return u != nil && u.Package != "" && (path == u.File || path == writtenSourceFile(u.File))
}

// position writes a position of the unit as its author knows it. What the
// compiler added has the place of the package's first text.
func (u *dynamicUnit) position(line, column int) string {
	place := textPlace{1, 1}
	for _, part := range u.Parts {
		if part.Line > line || part.Line == line && part.Column > column {
			break
		}
		place = part.Source
		if place.Line == 0 {
			place = textPlace{1, 1}
			continue
		}
		if part.Line == line {
			place.Column += column - part.Column
		} else {
			place.Line, place.Column = place.Line+line-part.Line, column
		}
	}
	return fmt.Sprintf("%s:%d:%d", u.Package, place.Line, place.Column)
}

// writtenPosition is a position as messages and stack traces show it.
func writtenPosition(file string, line, column int) string {
	if compilingUnit.named(file) {
		return compilingUnit.position(line, column)
	}
	return fmt.Sprintf("%s:%d:%d", file, line, column)
}

const (
	unitFilePattern = `\S*able-dynamic-unit-\d+[/\\]dyn\.able`
	unitNamePattern = `\bable_dynamic_unit_\d+\b`
)

var (
	unitPositions = regexp.MustCompile(`(^|\n)?(?:loader: |typechecker: |parser: )?` + `(?:` + unitFilePattern + `|` + unitNamePattern + `):(\d+)(?::(\d+))?(?:: ?| )`)
	unitFiles     = regexp.MustCompile(unitFilePattern)
	unitNames     = regexp.MustCompile(unitNamePattern)
	unitPrefixes  = regexp.MustCompile(unitNamePattern + `: (?:typechecker: )?`)
)

// suppliedTextError writes a compiler error for the author of the text.
func suppliedTextError(err error, unit *dynamicUnit, text string) error {
	name := unit.Package
	if name == "" {
		name = "dyn"
	}
	lines := strings.Split(text, "\n")
	message := err.Error()
	if unit.header != "" {
		own := regexp.MustCompile(`(` + unitNamePattern + `)\.` + regexp.QuoteMeta(unit.header) + `\b`)
		message = own.ReplaceAllString(message, "$1")
	}
	message = unitPositions.ReplaceAllStringFunc(message, func(found string) string {
		match := unitPositions.FindStringSubmatch(found)
		line, _ := strconv.Atoi(match[2])
		column, _ := strconv.Atoi(match[3])
		if column == 0 && line >= 1 && line <= len(lines) { // the statement's start
			column = len(lines[line-1]) - len(strings.TrimLeft(lines[line-1], " \t")) + 1
		}
		named := *unit
		named.Package = name
		return match[1] + named.position(line, column) + " "
	})
	message = unitPrefixes.ReplaceAllString(message, "")
	message = unitNames.ReplaceAllLiteralString(unitFiles.ReplaceAllLiteralString(message, name), name)
	return &suppliedError{message, err}
}

type suppliedError struct {
	text  string
	cause error
}

func (e *suppliedError) Error() string { return e.text }
func (e *suppliedError) Unwrap() error { return e.cause }
