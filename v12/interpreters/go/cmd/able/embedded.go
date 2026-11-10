package main

import "able/interpreter-go/internal/moduleenv"

func embeddedKernelVersion() string         { return moduleenv.EmbeddedKernelVersion() }
func ensureEmbeddedKernel() (string, error) { return moduleenv.EnsureEmbeddedKernel() }
func embeddedKernelCacheCurrent(src, dir string) bool {
	return moduleenv.EmbeddedKernelCacheCurrent(src, dir)
}
