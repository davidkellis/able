package interpreter

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime/debug"
)

// releaseDeepStackMemory returns memory to the OS after a fixture that
// recurses until the stack-overflow abort. Such a run grows a goroutine stack
// to hundreds of MB; the Go runtime frees it only gradually, so several of
// these fixtures in one batch process could push the batch past its memory
// cap. Only those fixtures pay for the forced collection.
func releaseDeepStackMemory(dir string) {
	manifest, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil || !bytes.Contains(manifest, []byte(stackOverflowMessage)) {
		return
	}
	debug.FreeOSMemory()
}
