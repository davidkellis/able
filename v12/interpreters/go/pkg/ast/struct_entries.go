package ast

// StructLiteralEntry is one entry of a struct literal: a field or a spread.
type StructLiteralEntry struct {
	Field  *StructFieldInitializer
	Source Expression
}

// Entries lists a literal's fields and spreads in source order, which decides
// both evaluation and overwriting (spec 4.5.2).
func (l *StructLiteral) Entries() []StructLiteralEntry {
	entries := make([]StructLiteralEntry, 0, len(l.Fields)+len(l.FunctionalUpdateSources))
	next := 0
	for i, source := range l.FunctionalUpdateSources {
		if i < len(l.UpdateOffsets) {
			for ; next < l.UpdateOffsets[i] && next < len(l.Fields); next++ {
				entries = append(entries, StructLiteralEntry{Field: l.Fields[next]})
			}
		}
		entries = append(entries, StructLiteralEntry{Source: source})
	}
	for ; next < len(l.Fields); next++ {
		entries = append(entries, StructLiteralEntry{Field: l.Fields[next]})
	}
	return entries
}

// UsePositionalFields rereads `Pair { a, b }`, which parses as shorthand
// fields, as positional values once Pair is known to be positional.
func (l *StructLiteral) UsePositionalFields() {
	for _, field := range l.Fields {
		if field == nil || field.Name != nil && !field.IsShorthand {
			return
		}
	}
	for _, field := range l.Fields {
		if field.Name != nil {
			if field.Value == nil {
				field.Value = field.Name
			}
			field.Name, field.IsShorthand = nil, false
		}
	}
	l.IsPositional = true
}

// FieldTarget is the name a struct pattern field binds directly, looking
// through its type annotation.
func (f *StructPatternField) FieldTarget() *Identifier {
	if f == nil {
		return nil
	}
	pattern := f.Pattern
	if typed, ok := pattern.(*TypedPattern); ok {
		pattern = typed.Pattern
	}
	id, _ := pattern.(*Identifier)
	return id
}
