package typechecker

// PromotedInteger is the type two integers of different types are promoted to
// (spec 6.3.2): the wider one of two types of the same signedness, else the
// smallest signed type that holds every value of both. Only the unsigned
// operand needs a bit more than its own width. Without such a type, bits is
// above 128. The checker and the JVM compiler both promote through it.
func PromotedInteger(leftBits int, leftSigned bool, rightBits int, rightSigned bool) (bits int, signed bool) {
	if leftSigned == rightSigned {
		return max(leftBits, rightBits), leftSigned
	}
	if leftSigned {
		rightBits++
	} else {
		leftBits++
	}
	needed := max(leftBits, rightBits)
	for _, width := range []int{8, 16, 32, 64, 128} {
		if width >= needed {
			return width, true
		}
	}
	return needed, true
}
