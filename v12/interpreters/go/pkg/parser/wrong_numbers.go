package parser

import (
	"fmt"
	"regexp"
	"strings"
)

var numberToken = regexp.MustCompile(`(?:^|[^\w.])(0[xob]\w*|\d[\d_]*(?:\.\d[\d_]*)?(?:[eE][+-]?\d+)?\w*)`)

const numberTypes = `_(?:[iu](?:8|16|32|64|128)|f32|f64)`

var (
	rightNumber   = regexp.MustCompile(`^(?:0x[\da-fA-F_]+?|0o[0-7_]+?|0b[01_]+?|\d[\d_]*?(?:\.\d[\d_]*?)?(?:[eE][+-]?\d+)?)(?:` + numberTypes + `)?$`)
	numberEnding  = regexp.MustCompile(`^(0x[\da-fA-F]*|0o[0-7]*|0b[01]*|\d+(?:\.\d+)?)(_?)([a-zA-Z]\w*)$`)
	writtenSuffix = regexp.MustCompile(`^` + numberTypes + `$`)
)

// wrongNumber explains the first number of a line that is none, and returns its
// offset. It knows nothing of misplaced underscores (foreign_syntax.go).
func wrongNumber(line []byte) (string, int) {
	for _, match := range numberToken.FindAllSubmatchIndex(line, -1) {
		text := string(line[match[2]:match[3]])
		if rightNumber.MatchString(text) || strings.Contains(text, "__") || strings.HasSuffix(text, "_") || len(text) > 2 && text[2] == '_' && strings.ContainsAny(text[1:2], "xob") {
			continue
		}
		problem := ""
		plain := strings.ReplaceAll(text, "_", "")
		if ending := numberEnding.FindStringSubmatch(digitsJoined(text)); ending != nil && len(ending[1]) > 0 && !(len(ending[1]) == 2 && ending[1][0] == '0') {
			switch {
			case ending[2] == "" && writtenSuffix.MatchString("_"+ending[3]):
				problem = fmt.Sprintf("; a type is written after `_`: `%s_%s`", ending[1], ending[3])
			case ending[2] == "_":
				problem = fmt.Sprintf("; there is no number type %s, the types are i8 to i128, u8 to u128, f32 and f64", ending[3])
			}
		}
		if problem == "" {
			switch {
			case strings.HasPrefix(plain, "0x"):
				problem = "; `0x` is followed by the digits 0 to 9 and a to f"
			case strings.HasPrefix(plain, "0o"):
				problem = "; `0o` is followed by the digits 0 to 7"
			case strings.HasPrefix(plain, "0b"):
				problem = "; `0b` is followed by the digits 0 and 1"
			}
		}
		return fmt.Sprintf("`%s` is not a number%s", text, problem), match[2]
	}
	return "", 0
}

var separator = regexp.MustCompile(`(\d)_(\d)`)

// digitsJoined leaves out the underscores between digits.
func digitsJoined(text string) string {
	for separator.MatchString(text) {
		text = separator.ReplaceAllString(text, "$1$2")
	}
	return text
}
