// Package spelling finds the names that a mistaken one may have meant.
package spelling

import "strings"

// Similar reports a longer or shorter form (`len`, `len_bytes`) or a
// likely misspelling.
func Similar(written, member string) bool {
	if written == member {
		return false
	}
	if strings.HasPrefix(member, written+"_") || strings.HasPrefix(written, member+"_") {
		return true
	}
	if strings.EqualFold(strings.ReplaceAll(written, "_", ""), strings.ReplaceAll(member, "_", "")) {
		return true // toUpper, to_upper
	}
	allowed := 0
	switch length := min(len(written), len(member)); {
	case length >= 8:
		allowed = 2
	case length >= 4:
		allowed = 1
	}
	return allowed > 0 && Within(written, member, allowed)
}

// Within reports whether at most limit letters must be inserted,
// removed, replaced or swapped with their neighbour to turn a into b.
func Within(a, b string, limit int) bool {
	if len(a)-len(b) > limit || len(b)-len(a) > limit {
		return false
	}
	before, last := make([]int, len(b)+1), make([]int, len(b)+1)
	for j := range last {
		last[j] = j
	}
	for i := 1; i <= len(a); i++ {
		row := make([]int, len(b)+1)
		row[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			row[j] = min(last[j]+1, row[j-1]+1, last[j-1]+cost)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				row[j] = min(row[j], before[j-2]+1)
			}
		}
		before, last = last, row
	}
	return last[len(b)] <= limit
}
