package shadow

// kernelTypes are the public types able.kernel puts in scope in every package
// (§6.12.0). TestKernelTypesMatchTheKernel keeps them equal to its source.
var kernelTypes = nameSet(
	"Error", "DivisionByZeroError", "OverflowError", "ShiftOutOfRangeError",
	"RangeError", "Span", "ParseError", "UnwrapError", "MatchError", "IndexError",
	"Failure",
	"IteratorEnd", "Indexed", "Pair", "Partition", "Iterator", "MapEntry",
	"Extend", "Iterable", "ArrayIterator", "HashMapEntries", "MapAdapter",
	"FilterAdapter", "FilterMapAdapter", "TakeAdapter", "DropAdapter",
	"TakeWhileAdapter", "DropWhileAdapter", "ZipAdapter", "EnumerateAdapter",
	"ChainAdapter", "StepByAdapter", "ScanAdapter", "InspectAdapter",
	"I32RangeIterator", "ArrayHandle", "HashMapHandle", "ChannelHandle",
	"MutexHandle", "Array", "HashMap", "Ratio", "Range", "RangeFactory",
	"Channel", "Mutex", "AwaitWaker", "AwaitRegistration", "Less", "Equal",
	"Greater", "Ordering", "Display", "Clone", "Default", "PartialEq", "Eq",
	"PartialOrd", "Ord", "Hasher", "Hash", "KernelHasher", "Awaitable",
	"Add", "Sub", "Mul", "Div", "Rem", "BitAnd", "BitOr", "BitXor", "Shl",
	"Shr", "Neg", "Not", "Numeric",
)

// languageTypes are the other nominal types the compiler knows by name. The
// lowercase names (`i32`, `bool`) are the scalar primitives' own (§4.2).
var languageTypes = nameSet(
	"String", "IoHandle", "ProcHandle", "Grapheme", "Future", "FutureStatus",
	"FutureError", "Pending", "Resolved", "Cancelled", "Failed", "Result",
	"Option", "Map", "DivMod", "NegativeExponentError", "PatternMismatchError",
	"ChannelError", "ChannelClosed", "ChannelNil", "ChannelSendOnClosed",
	"ChannelTimeout", "MutexUnlocked", "MutexPoisoned",
	"Apply", "Index", "IndexMut",
)

func nameSet(names ...string) map[string]bool {
	set := make(map[string]bool, len(names))
	for _, name := range names {
		set[name] = true
	}
	return set
}

func isLanguageName(name string) bool { return kernelTypes[name] || languageTypes[name] }
