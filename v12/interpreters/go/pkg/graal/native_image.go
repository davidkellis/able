package graal

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// nativeImage says that the compilation is for GraalVM's native-image, which
// makes one executable file of a closed program. Such a file cannot link code
// or look names up at run time, so generated code refers to everything
// directly, and what the runtime does find by name is listed for the image
// builder (native_metadata.go). See v12/design/native-executables.md.
var nativeImage bool

// The compiler's own package for hints to it, which NativeHint uses.
const graalModule, graalDirectives = "jdk.graal.compiler", "jdk.graal.compiler.api.directives"

// NativeImageOptions are the options of native-image that generated code and
// the runtime rely on.
var NativeImageOptions = []string{
	"--add-exports=" + graalModule + "/" + graalDirectives + "=ALL-UNNAMED",
	"--initialize-at-build-time=able.prog.NativeImage",
	// The builder makes instructions only of the VarHandles that it finds in
	// initialized classes. It would look up the others at run time.
	"--initialize-at-build-time=able.prog.BufferedChannel,able.prog.ChannelState",
}

// runtimeVariant is a source file of the runtime for one kind of program.
func runtimeVariant(name string, source []byte, image bool) []byte {
	text := string(source)
	switch {
	case name == "NativeImage.java" && image:
		text = strings.Replace(text, "IMAGE = false", "IMAGE = true", 1)
	case name == "NativeHint.java" && !image: // other JDKs lack the module
		text = strings.Replace(text, "import "+graalDirectives+".GraalDirectives;", "", 1)
		text = strings.Replace(text, "GraalDirectives.injectBranchProbability(0.0001, condition)", "condition", 1)
		text = strings.Replace(text, "GraalDirectives.positivePi(number)", "number", 1)
	}
	return []byte(text)
}

// siteNodes are the syntax of sourceSites, for messages about them.
var siteNodes []siteNode

type siteNode struct {
	node    ast.Node
	dynamic map[string]dynBinding // the names in scope that dynimport brought
	library bool
}

func (g *gen) noteSiteNode(node ast.Node) {
	if !nativeImage {
		return
	}
	site := siteNode{node: node, dynamic: g.dynNames}
	if g.fn != nil && g.fn.home != nil {
		site.library = libraryPackage(g.fn.home.full)
	}
	siteNodes = append(siteNodes, site)
}

// notNativeError is why a program cannot be a native executable.
type notNativeError struct{ reason string }

func (e *notNativeError) Error() string {
	return e.reason + "\nA native executable cannot load code. Build without --native."
}

func notNative(reason string) error {
	if !nativeImage {
		return nil
	}
	return &notNativeError{reason}
}

// refusal says where the program reaches what makes it open: the place in its
// own source and, when that is in a library, the place there too.
func (r *reachAnalysis) refusal() error {
	inner, outer := -1, -1
	for _, cause := range r.causes(r.everything) {
		if cause.method == nil || cause.class.fromJava {
			continue
		}
		site := cause.method.siteAt(cause.pc) - 1
		if site < 0 || site >= len(siteNodes) {
			continue
		}
		if inner < 0 {
			inner = site
		}
		if !siteNodes[site].library {
			outer = site
			break
		}
	}
	if inner < 0 {
		return notNative("the program needs the compiler at run time (" + r.everything + ").")
	}
	reason := position(inner) + " " + siteNodes[inner].dynamicUse() + "."
	if outer >= 0 && outer != inner {
		reason += "\n" + position(outer) + " reaches it."
	}
	return notNative(reason)
}

func position(site int) string {
	at, _, _ := strings.Cut(sourceSites[site], "\n")
	return at
}

// siteAt is the source site of an instruction, 0 without one.
func (m *reachMethod) siteAt(pc int) int {
	site := 0
	for _, line := range m.lines {
		if line.pc > pc {
			break
		}
		site = line.site
	}
	return site
}

// dynamicUse names what the source at a site does at run time.
func (s siteNode) dynamicUse() string {
	use := ""
	ast.Walk(s.node, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.MemberAccessExpression:
			owner, _ := n.Object.(*ast.Identifier)
			member, _ := n.Member.(*ast.Identifier)
			if owner != nil && member != nil && owner.Name == "dyn" {
				use = fmt.Sprintf("uses dyn.%s, which needs the compiler at run time", member.Name)
			}
		case *ast.Identifier:
			if _, found := s.dynamic[n.Name]; found {
				name, _, _ := strings.Cut(n.Name, "$") // the lowering numbers shadowed names
				use = fmt.Sprintf("uses %s, which dynimport takes from a package that is loaded at run time", name)
			}
		}
		return use == ""
	})
	if use == "" {
		use = "uses a value whose type is known only at run time"
	}
	return use
}

// noTasksClass replaces NativeTasks in a program that never starts a task, so
// that the image builder leaves out the polls in its loops.
func noTasksClass() ([]byte, error) {
	pool := newConstPool()
	a := newAssembler(pool)
	a.iconst(0)
	a.ireturn()
	polling, err := a.finish(0x0009, "polling", "()Z")
	if err != nil {
		return nil, err
	}
	return (&classImage{name: nativeTasksClass, access: 0x0021, super: "java/lang/Object", pool: pool, methods: []methodInfo{polling}}).bytes(), nil
}
