package graal

import "strings"

// Language-owned runtime classes must keep exactly the same projection ABI when
// emitted from a canonical source declaration or the bootstrap. Producer-owned
// formatting belongs on semantic snapshots, not on those shared class images.
func runtimeNominalCodec(layout *structLayout) bool {
	return layout.runtimeErrorBoundary || layout.ambient || layout.className == globalErrorClass || layout.className == futureErrorClass || strings.HasPrefix(layout.className, "able/prog/FutureStatus_")
}
