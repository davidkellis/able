package graal

import (
	"sort"
	"strconv"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// implementationGuards lists the recursion guards held by the resolutions in
// progress. A nested pass reads them besides the evidence, so its outcome is
// known when the same request met the same guards before without any new
// evidence since. Without this, blanket implementations with a common bound
// (`impl<T: Eq> I for T` and `impl<T: Eq + Hash> I for T`) re-enter each
// other in every order for every type.
var implementationGuards = map[implementationGuard]int{}

// implementationGuard has the template's identity and what it is guarded for.
type implementationGuard struct{ template, key string }

// guardedImplementationPasses maps each such request that added nothing at
// guardedGeneration to whether a guard rejected something in it.
var guardedImplementationPasses = map[string]bool{}
var guardedGeneration uint64

func resetImplementationGuards() {
	implementationGuards = map[implementationGuard]int{}
	guardedImplementationPasses = map[string]bool{}
	currentImplementationGoal = nil
	applyingImplementations, unscannedImplementations = 0, false
}

func guardedPassDone(key string) bool {
	if key == "" || implementationMemo == "verify" || guardedGeneration != implementationGeneration {
		return false
	}
	transient, done := guardedImplementationPasses[key]
	if transient {
		implementationTransients++
	}
	return done
}

func noteGuardedPass(key string, generation uint64, transient bool) {
	if key == "" || generation != implementationGeneration {
		return
	}
	if guardedGeneration != generation {
		guardedGeneration, guardedImplementationPasses = generation, map[string]bool{}
	}
	guardedImplementationPasses[key] = transient
}

// guard blocks re-entry of template for key until the returned call.
func (template *interfaceImplTemplate) guard(key string) func() {
	name := implementationGuard{template.identity(), key}
	template.resolving[key] = true
	implementationGuards[name]++
	return func() {
		delete(template.resolving, key)
		if implementationGuards[name]--; implementationGuards[name] <= 0 {
			delete(implementationGuards, name)
		}
	}
}

func (template *interfaceImplTemplate) identity() string {
	if template.name == "" {
		template.name = template.filename + ":" + strconv.Itoa(template.index) + ":"
	}
	return template.name
}

// guardedPassKey names a nested pass by its request and the guards it meets;
// it is empty outside every resolution, where saturation applies instead.
func guardedPassKey(key string) string {
	if len(implementationGuards) == 0 || len(aliasResolving) != 0 || implementationMemo == "off" {
		return ""
	}
	names := make([]string, 0, len(implementationGuards))
	for name := range implementationGuards {
		names = append(names, name.template+name.key)
	}
	sort.Strings(names)
	return key + "\n" + strings.Join(names, "\n")
}

// contractFree reports whether binding the target binds every parameter, so
// a requested interface adds no evidence to the implementation.
func (template *interfaceImplTemplate) contractFree() bool {
	if template.contract == 0 {
		template.contract = 1
		for _, name := range implParameterNames(template.definition) {
			if !typeMentions(template.definition.TargetType, name) {
				template.contract = 2
			}
		}
	}
	return template.contract == 1
}

func typeMentions(expr ast.TypeExpression, name string) bool {
	found := false
	ast.Walk(expr, func(node ast.Node) bool {
		if simple, ok := node.(*ast.SimpleTypeExpression); ok && simple != nil && simple.Name != nil {
			found = found || simple.Name.Name == name
		}
		return !found
	})
	return found
}
