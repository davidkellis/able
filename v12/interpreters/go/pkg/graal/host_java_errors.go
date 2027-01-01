package graal

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// hostJavaFailure is what the Java compiler says about generated host classes.
type hostJavaFailure struct {
	cause  error
	output string
}

func (e *hostJavaFailure) Error() string {
	return fmt.Sprintf("Java extern compilation: %v\n%s", e.cause, e.output)
}

func (e *hostJavaFailure) Unwrap() error { return e.cause }

// The first error as javac and as the compiler of a release write it: file,
// line, message, source line and the blanks before the mark.
var (
	javacError  = regexp.MustCompile(`(?m)^(.*\.java):(\d+): error: (.*)\n(.*)\n([ \t]*)\^`)
	javacSymbol = regexp.MustCompile(`(?m)^\s+symbol:\s+(.*)$`)
	ecjError    = regexp.MustCompile(`(?m)^\d+\. ERROR in (.*\.java) \(at line (\d+)\)\n(.*)\n([ \t]*)\^+\n(.*)`)
	javaErrors  = regexp.MustCompile(`(?m)^(?:.*\.java:\d+: error: |\d+\. ERROR in )`)
)

// explain places the first error in the Able file that holds the Java code.
// sources are the generated classes, externs the functions in each.
func (e *hostJavaFailure) explain(sources map[string][]byte, externs map[string][]*javaExtern) error {
	var file, number, message, mark string
	if found := javacError.FindStringSubmatch(e.output); found != nil {
		file, number, message, mark = found[1], found[2], found[3], found[5]
		if symbol := javacSymbol.FindStringSubmatch(e.output); symbol != nil && strings.HasSuffix(message, "symbol") {
			message += ": " + symbol[1]
		}
	} else if found := ecjError.FindStringSubmatch(e.output); found != nil {
		file, number, message, mark = found[1], found[2], found[5], found[4]
	} else {
		return e
	}
	file = filepath.Base(file)
	line, _ := strconv.Atoi(number)
	lines := bytes.Split(sources[file], []byte("\n"))
	if line < 1 || line > len(lines) {
		return e
	}
	if others := len(javaErrors.FindAllString(e.output, -1)) - 1; others > 0 {
		message += fmt.Sprintf(" (and %d more)", others)
	}
	at := len(bytes.Join(lines[:line-1], []byte("\n"))) + 1 + len(mark)
	for _, external := range externs["able/prog/"+strings.TrimSuffix(file, ".java")] {
		head := "$body_" + external.sig.jvm + "("
		start := bytes.Index(sources[file], []byte(head))
		if start < 0 {
			continue
		}
		start += bytes.Index(sources[file][start:], []byte("{"+external.body)) + 1
		if at < start || at > start+len(external.body)+1 {
			continue
		}
		path := sourceFile(external.node, external.file)
		if row, column := placeInHostCode(path, external.body, external.at.line, at-start); row > 0 {
			return fmt.Errorf("%s:%d:%d: in the Java of %s: %s", path, row, column, external.sig.name, message)
		}
	}
	for _, external := range externs["able/prog/"+strings.TrimSuffix(file, ".java")] {
		for _, prelude := range external.preludes {
			start := bytes.Index(sources[file], []byte("\n"+prelude+"\n")) + 1
			if start == 0 || at < start || at > start+len(prelude) {
				continue
			}
			if row, column := placeInHostCode(external.file, prelude, 1, at-start); row > 0 {
				return fmt.Errorf("%s:%d:%d: in the Java prelude: %s", external.file, row, column, message)
			}
		}
	}
	return fmt.Errorf("the Java code of this program: %s\n%s", message, lines[line-1])
}

// placeInHostCode is the line and column of an offset of a piece of host code
// that stands in the file at or after a line.
func placeInHostCode(path, code string, from, offset int) (int, int) {
	source, err := os.ReadFile(path)
	if err != nil {
		return 0, 0
	}
	start := 0
	for line := 1; line < from; line++ {
		start += bytes.IndexByte(source[start:], '\n') + 1
	}
	at := bytes.Index(source[start:], []byte(code))
	if at < 0 {
		return 0, 0
	}
	before := source[:min(start+at+offset, len(source))]
	return bytes.Count(before, []byte("\n")) + 1, len(before) - bytes.LastIndexByte(before, '\n')
}
