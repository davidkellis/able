package graal

import "slices"

// implementationCandidates are the templates whose target can fit one type.
//
// Every implementation of a program is a template, and nearly all of them
// target another type than the one asked about. That a target does not fit is
// a fact about the two types, unlike an unmet bound, which a later
// implementation may meet. So each template is excluded once for a type, and
// a pass visits only the rest.
//
// ABLE_GRAAL_IMPL_MEMO=off excludes nothing and =verify probes excluded
// templates too, and panics if one applies.
type implementationCandidates struct {
	seen      int // how many of interfaceImplTemplates have been considered
	templates []*interfaceImplTemplate
	excluded  map[*interfaceImplTemplate]bool // only to verify
}

var candidatesByType = map[string]*implementationCandidates{}

// evidenceReads counts the questions asked about implementations. A target
// that did not fit without any asked can never fit.
var evidenceReads uint64

// resetImplementationCandidates forgets what depends on the declarations of a
// package, which are incomplete while it is collected.
func resetImplementationCandidates() {
	candidatesByType = map[string]*implementationCandidates{}
	visibleMethods = map[methodUse]bool{}
	for _, template := range interfaceImplTemplates {
		template.targetName = nil
	}
}

// candidatesFor returns the templates to try for value, in declaration order.
// The caller must not change the list.
func candidatesFor(value valType) *implementationCandidates {
	key := typeKey(value) + dictionarySpecKey(value)
	known := candidatesByType[key]
	if known == nil {
		known = &implementationCandidates{}
		candidatesByType[key] = known
	}
	if known.seen == len(interfaceImplTemplates) {
		return known
	}
	base := allIfaces[value.class]
	if base != nil && base.template != nil {
		base = base.template
	}
	// Passes in progress keep the list they started with.
	known.templates = slices.Clone(known.templates)
	for _, template := range interfaceImplTemplates[known.seen:] {
		// Generic named implementations are materialized by their own name,
		// only for the receiver for which the caller requests them.
		if template.definition.ImplName != nil && len(template.definition.GenericParams) != 0 ||
			template.target != nil && base != template.target ||
			template.concrete && value.kind == kindInterface {
			continue
		}
		if template.staticallyRejects(value) {
			if implementationMemo != "verify" {
				continue
			}
			known.exclude([]*interfaceImplTemplate{template})
		}
		known.templates = append(known.templates, template)
	}
	known.seen = len(interfaceImplTemplates)
	return known
}

// exclude drops the templates that turned out not to fit.
func (c *implementationCandidates) exclude(unfit []*interfaceImplTemplate) {
	if len(unfit) == 0 || implementationMemo == "off" {
		return
	}
	if implementationMemo == "verify" {
		if c.excluded == nil {
			c.excluded = map[*interfaceImplTemplate]bool{}
		}
		for _, template := range unfit {
			c.excluded[template] = true
		}
		return
	}
	kept := make([]*interfaceImplTemplate, 0, len(c.templates))
	for _, template := range c.templates {
		if !slices.Contains(unfit, template) {
			kept = append(kept, template)
		}
	}
	c.templates = kept
}

// targetNeverFits reports whether err, from binding the target of an
// implementation, says that the types differ.
func targetNeverFits(err error, parameters map[string]bool) bool {
	switch err := err.(type) {
	case argumentMismatch, implementationTargetMismatch:
		return true
	case *unresolvedTypeName:
		return parameters[err.name]
	}
	return false
}

type implementationTargetMismatch struct{ value valType }

func (err implementationTargetMismatch) Error() string {
	return "implementation target does not match " + err.value.String()
}
