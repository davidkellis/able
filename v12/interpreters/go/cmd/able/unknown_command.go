package main

import (
	"fmt"
	"os"
	"strings"

	"able/interpreter-go/internal/spelling"
)

var commandWords = []string{"build", "cache", "check", "deps", "override", "repl", "run", "setup", "test", "version"}

// unknownCommand reports a first argument that is no command and names no
// program either: a mistyped command rather than a file that is missing.
func unknownCommand(word string) bool {
	if strings.HasPrefix(word, "-") || looksLikePathCandidate(word) {
		return false
	}
	manifest, err := loadManifestFrom(".")
	if err == nil {
		if _, err := resolveRunEntry(manifest, word); err == nil {
			return false
		}
	} else if existingDirectory(word) != "" || isRegularFile(word) {
		return false
	}
	message := fmt.Sprintf("able: unknown command %q", word)
	if similar := similarCommand(word); similar != "" {
		message += fmt.Sprintf(", did you mean `able %s`?", similar)
	} else {
		message += "; able --help lists the commands"
	}
	fmt.Fprintln(os.Stderr, message)
	return true
}

func similarCommand(word string) string {
	for limit := 1; limit <= 2 && limit < len(word)-1; limit++ {
		for _, command := range commandWords {
			if spelling.Within(strings.ToLower(word), command, limit) {
				return command
			}
		}
	}
	return ""
}
