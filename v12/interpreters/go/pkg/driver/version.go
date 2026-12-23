package driver

import (
	"regexp"
	"strconv"
	"strings"
)

var versionPattern = regexp.MustCompile(`^v?([0-9]+)(?:\.([0-9]+))?(?:\.([0-9]+))?(?:-([0-9A-Za-z.-]+))?(?:\+[0-9A-Za-z.-]+)?$`)

type semanticVersion struct {
	numbers    [3]int
	parts      int // how many of the numbers were written
	prerelease string
}

func parseVersion(text string) (semanticVersion, bool) {
	match := versionPattern.FindStringSubmatch(strings.TrimSpace(text))
	if match == nil {
		return semanticVersion{}, false
	}
	var version semanticVersion
	for i := range version.numbers {
		if match[i+1] == "" {
			break
		}
		number, err := strconv.Atoi(match[i+1])
		if err != nil {
			return semanticVersion{}, false
		}
		version.numbers[i] = number
		version.parts++
	}
	version.prerelease = match[4]
	return version, true
}

func (v semanticVersion) compare(other semanticVersion) int {
	for i := range v.numbers {
		if v.numbers[i] != other.numbers[i] {
			return compareInts(v.numbers[i], other.numbers[i])
		}
	}
	return comparePrerelease(v.prerelease, other.prerelease)
}

func compareInts(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// comparePrerelease orders the parts after `-` as semver does: none is
// greatest, and numeric identifiers compare as numbers below the others.
func comparePrerelease(a, b string) int {
	switch {
	case a == b:
		return 0
	case a == "":
		return 1
	case b == "":
		return -1
	}
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(as) && i < len(bs); i++ {
		if as[i] == bs[i] {
			continue
		}
		x, xErr := strconv.Atoi(as[i])
		y, yErr := strconv.Atoi(bs[i])
		switch {
		case xErr == nil && yErr == nil:
			return compareInts(x, y)
		case xErr == nil:
			return -1
		case yErr == nil:
			return 1
		}
		return strings.Compare(as[i], bs[i])
	}
	return compareInts(len(as), len(bs))
}

// VersionSatisfies reports whether version, with or without a leading v, meets
// a package.yml constraint: comma-separated terms that must all hold, each a
// version preceded by nothing or =, >, >=, <, <=, ~> or ^. `~>1.2.3` allows
// 1.2.x from 1.2.3 on and `~>1.2` allows 1.x from 1.2 on; `^` allows changes
// that keep the leftmost nonzero number. A prerelease version meets only a
// constraint that itself names a prerelease of the same version.
func VersionSatisfies(constraint, version string) bool {
	found, ok := parseVersion(version)
	if !ok {
		return strings.TrimSpace(constraint) == strings.TrimSpace(version)
	}
	prereleaseNamed := false
	for _, term := range strings.Split(constraint, ",") {
		term = strings.TrimSpace(term)
		if term == "" || term == "*" {
			continue
		}
		operator := strings.TrimRight(term[:len(term)-len(strings.TrimLeft(term, "~>=<^"))], " ")
		wanted, ok := parseVersion(term[len(operator):])
		if !ok {
			return false
		}
		if wanted.prerelease != "" && wanted.numbers == found.numbers {
			prereleaseNamed = true
		}
		order := found.compare(wanted)
		switch operator {
		case "", "=":
			ok = order == 0
		case ">":
			ok = order > 0
		case ">=":
			ok = order >= 0
		case "<":
			ok = order < 0
		case "<=":
			ok = order <= 0
		case "~>":
			ok = order >= 0 && sameNumbers(found, wanted, max(wanted.parts-1, 1))
		case "^":
			ok = order >= 0 && sameNumbers(found, wanted, caretNumbers(wanted))
		default:
			ok = false
		}
		if !ok {
			return false
		}
	}
	return found.prerelease == "" || prereleaseNamed
}

func sameNumbers(a, b semanticVersion, count int) bool {
	for i := 0; i < count; i++ {
		if a.numbers[i] != b.numbers[i] {
			return false
		}
	}
	return true
}

// caretNumbers counts the numbers `^` keeps: up to the leftmost nonzero one.
func caretNumbers(wanted semanticVersion) int {
	for i := 0; i < wanted.parts; i++ {
		if wanted.numbers[i] != 0 {
			return i + 1
		}
	}
	return wanted.parts
}

// BestVersion returns the highest of the versions that satisfies constraint,
// or "" when none does. Texts that are not versions are ignored.
func BestVersion(constraint string, versions []string) string {
	best := ""
	var bestVersion semanticVersion
	for _, text := range versions {
		version, ok := parseVersion(text)
		if !ok || !VersionSatisfies(constraint, text) {
			continue
		}
		if best == "" || version.compare(bestVersion) > 0 {
			best, bestVersion = text, version
		}
	}
	return best
}
