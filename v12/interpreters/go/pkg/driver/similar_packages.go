package driver

import (
	"slices"
	"strings"

	"able/interpreter-go/internal/spelling"
)

// similar lists the known packages that name may have meant: those with the
// same last part, in its own library first, or else misspelled ones.
func (f *packageFinder) similar(name string) []string {
	root, _, _ := strings.Cut(name, ".")
	last := name[strings.LastIndexByte(name, '.')+1:]
	var sameRoot, elsewhere, misspelled []string
	for known, location := range f.index {
		if location == nil || len(location.files) == 0 {
			continue
		}
		knownRoot, _, _ := strings.Cut(known, ".")
		switch {
		case known == root || last == root:
		case known[strings.LastIndexByte(known, '.')+1:] == last && knownRoot == root:
			sameRoot = append(sameRoot, known)
		case known[strings.LastIndexByte(known, '.')+1:] == last:
			elsewhere = append(elsewhere, known)
		case knownRoot == root && spelling.Similar(name, known) && !strings.HasPrefix(name, known):
			misspelled = append(misspelled, known)
		}
	}
	for _, names := range [][]string{sameRoot, elsewhere, misspelled} {
		if len(names) != 0 && len(names) <= 3 {
			slices.Sort(names)
			return names
		}
	}
	return nil
}
