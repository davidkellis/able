package graal

// kernelRequired records that a single-file compilation without the kernel
// resolved a call whose candidates may include kernel definitions, so the
// result is not final and the program compiles through the loader instead.
var kernelRequired bool
