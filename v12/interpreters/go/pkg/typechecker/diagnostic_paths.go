package typechecker

import (
	"path/filepath"
	"strings"

	"able/interpreter-go/internal/reporoot"
)

func normalizeDiagnosticPath(raw string) string {
	if raw == "" {
		return ""
	}
	path := raw
	if !filepath.IsAbs(path) {
		if abs, err := filepath.Abs(path); err == nil {
			path = abs
		}
	}
	root := diagnosticRoot()
	anchors := []string{}
	if root != "" {
		anchors = append(anchors, root)
		anchors = append(anchors, filepath.Join(root, "v12", "interpreters", "go", "cmd", "fixture-exporter"))
		anchors = append(anchors, filepath.Join(root, "v12", "interpreters", "go"))
	}
	for _, anchor := range anchors {
		if anchor == "" {
			continue
		}
		rel, err := filepath.Rel(anchor, path)
		if err != nil {
			continue
		}
		rel = filepath.Clean(rel)
		if rel == "." || rel == "" {
			return ""
		}
		if strings.HasPrefix(rel, ".."+string(filepath.Separator)) || rel == ".." {
			continue
		}
		return filepath.ToSlash(rel)
	}
	return filepath.ToSlash(path)
}

func diagnosticRoot() string {
	return reporoot.Path()
}
