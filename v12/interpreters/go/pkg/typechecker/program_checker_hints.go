package typechecker

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
)

// NoteHint is a note of a diagnostic with its place.
type NoteHint struct {
	Message string
	Source  SourceHint
}

func (pc *ProgramChecker) noteHints(mod *driver.Module, notes []DiagnosticNote) []NoteHint {
	var hints []NoteHint
	for _, note := range notes {
		hint := NoteHint{Message: note.Message, Source: pc.hintForNode(mod, note.Node)}
		if note.Path != "" {
			hint.Source.Path = note.Path
		}
		hints = append(hints, hint)
	}
	return hints
}

func (pc *ProgramChecker) hintForNode(mod *driver.Module, node ast.Node) SourceHint {
	if mod == nil {
		return SourceHint{}
	}
	hint := SourceHint{}
	if node != nil {
		span := node.Span()
		if span.Start.Line > 0 && span.Start.Column > 0 {
			hint.Line = span.Start.Line
			hint.Column = span.Start.Column
		}
		if span.End.Line > 0 && span.End.Column > 0 {
			hint.EndLine = span.End.Line
			hint.EndColumn = span.End.Column
		}
	}
	if node != nil && mod.NodeOrigins != nil {
		if path, ok := mod.NodeOrigins[node]; ok && path != "" {
			hint.Path = path
			return hint
		}
	}
	if node != nil && hint.Line == 0 && hint.Column == 0 && hint.EndLine == 0 && hint.EndColumn == 0 {
		return hint
	}
	if len(mod.Files) > 0 {
		hint.Path = mod.Files[0]
	}
	return hint
}
