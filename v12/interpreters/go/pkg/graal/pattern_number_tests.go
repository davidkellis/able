package graal

// A typed pattern that tests for a type converts nothing (spec 5.2.7): an i32
// does not match `case n: i64`.

// numberHeld reports whether such a pattern can take the numbers among the
// alternatives of subject as they are. Alternatives of other types pass here;
// the ordinary rules decide about them.
func numberHeld(subject, annotation valType) bool {
	for _, held := range patternAlternatives(subject) {
		if held.numeric() && !numberAmong(held, annotation) {
			return false
		}
	}
	return true
}

func numberAmong(number, annotation valType) bool {
	for _, member := range patternAlternatives(annotation) {
		if member.same(number) || member.kind == kindInterface || member.kind == kindFieldValue {
			return true
		}
	}
	return false
}
