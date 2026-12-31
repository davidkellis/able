package graal

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// A dynamic definition is compiled as one unit with the package's earlier
// definitions, so the compiler's positions mean nothing to the program that
// supplied the text. unitPositions translates them: "line N" of that text, or
// no position for an earlier definition.
var unitPositions = regexp.MustCompile(`(?m)^(?:typechecker: )?\S*able[-_]dynamic[-_]unit\S*?:(\d+)(?::\d+(?:: ?| )|: ?)`)

// unitName is the name of the unit where a message names the package.
var unitName = regexp.MustCompile(`\bable_dynamic_unit_\d+: (?:typechecker: )?`)

func suppliedTextError(err error, unit, supplied string) error {
	lines := strings.Split(unit, "\n")
	text := unitPositions.ReplaceAllStringFunc(err.Error(), func(found string) string {
		line, _ := strconv.Atoi(unitPositions.FindStringSubmatch(found)[1])
		if line < 1 || line > len(lines) {
			return ""
		}
		wanted := lines[line-1]
		if strings.TrimSpace(wanted) == "" || strings.Count(unit, wanted) != 1 {
			return ""
		}
		at := strings.Index(supplied, wanted)
		if at < 0 || strings.Count(supplied, wanted) != 1 {
			return ""
		}
		return fmt.Sprintf("line %d: ", strings.Count(supplied[:at], "\n")+1)
	})
	return &suppliedError{unitName.ReplaceAllString(text, ""), err}
}

type suppliedError struct {
	text  string
	cause error
}

func (e *suppliedError) Error() string { return e.text }
func (e *suppliedError) Unwrap() error { return e.cause }
