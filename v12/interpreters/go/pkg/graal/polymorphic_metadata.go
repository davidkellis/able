package graal

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
)

const polymorphicMetadataPath = "META-INF/able-jvm-polymorphic-values"
const polymorphicClosureClass = "able/prog/PolyClosure"

type polymorphicCapture struct {
	Name      string            `json:"name"`
	Type      dynamicGlobalType `json:"type"`
	Undefined string            `json:"undefined,omitempty"`
}

type polymorphicImport struct {
	Name, Package, Method string
}

type polymorphicSource struct {
	Proofs               map[string]polymorphicDictionaryNode `json:"proofs,omitempty"`
	restoredDictionaries map[string]bool
	restoredProofs       map[string]*ifaceLayout
	restoringProofs      map[string]bool
	Dictionaries         map[string][]string             `json:"dictionaries,omitempty"`
	Method               string                          `json:"method,omitempty"`
	DeclarationOrdinal   int                             `json:"declaration_ordinal"`
	Declaration          string                          `json:"declaration"`
	Origin               string                          `json:"origin"`
	Ordinal              int                             `json:"ordinal"`
	Node                 ast.NodeType                    `json:"node"`
	Ambient              map[string]dynamicGlobalType    `json:"ambient,omitempty"`
	Self                 *dynamicGlobalType              `json:"self,omitempty"`
	Captures             []polymorphicCapture            `json:"captures,omitempty"`
	Imports              []polymorphicImport             `json:"imports,omitempty"`
	Nominals             map[string]dynamicNominalLayout `json:"nominals,omitempty"`
}

func lexicalSourceName(name string) string { return strings.SplitN(name, "$", 2)[0] }

func polymorphicDeclarationOrigin(scope *pkgScope, root ast.Node) string {
	file := sourceFile(root, scope.full)
	if origin := dynamicNominalOrigin(file, root); origin != "" {
		return origin
	}
	return file
}

func polymorphicNodes(root ast.Node) []ast.Node {
	var nodes []ast.Node
	ast.Walk(root, func(node ast.Node) bool {
		switch node.(type) {
		case *ast.FunctionDefinition, *ast.LambdaExpression:
			nodes = append(nodes, node)
		}
		return true
	})
	return nodes
}

func describePolymorphicSource(plan *genericLambdaPlan) *polymorphicSource {
	if plan == nil || plan.source == nil || plan.method != nil || plan.template.home == nil || plan.template.home.ast == nil {
		return nil
	}
	var record *polymorphicSource
	for _, group := range polymorphicDeclarations(plan.template.home) {
		for ordinal, node := range polymorphicNodes(group.node) {
			if node == plan.source || node.NodeType() == plan.source.NodeType() && node.Span() == plan.source.Span() && node.Span().Start.Line > 0 && sourceFile(node, plan.template.home.full) == sourceFile(plan.source, plan.template.home.full) {
				record = &polymorphicSource{Declaration: group.key, Origin: group.origin, Method: group.method, DeclarationOrdinal: group.ordinal, Ordinal: ordinal, Node: node.NodeType()}
				break
			}
		}
		if record != nil {
			break
		}
	}
	if record == nil {
		return nil
	}
	reachable := map[string]dynamicGlobal{}
	record.Ambient = map[string]dynamicGlobalType{}
	for name, value := range plan.ambient {
		if !recordPolymorphicDictionaries(value, "ambient:"+name, record) {
			return nil
		}
		wire := describeDynamicGlobalType(value)
		record.Ambient[name] = wire
		reachable["ambient:"+name] = dynamicGlobal{Type: wire}
	}
	if plan.template.self.kind != kindVoid {
		if !recordPolymorphicDictionaries(plan.template.self, "self", record) {
			return nil
		}
		wire := describeDynamicGlobalType(plan.template.self)
		record.Self = &wire
		reachable["self"] = dynamicGlobal{Type: wire}
	}
	for index, capture := range plan.captures {
		if !recordPolymorphicDictionaries(capture.typ, fmt.Sprint("capture:", index), record) {
			return nil
		}
		wire := describeDynamicGlobalType(capture.typ)
		record.Captures = append(record.Captures, polymorphicCapture{lexicalSourceName(capture.name), wire, capture.undefined})
		reachable[fmt.Sprint(index)] = dynamicGlobal{Type: wire}
	}
	for name, binding := range plan.template.dynImports {
		record.Imports = append(record.Imports, polymorphicImport{lexicalSourceName(name), binding.pkg, binding.method})
	}
	sort.Slice(record.Imports, func(i, j int) bool { return record.Imports[i].Name < record.Imports[j].Name })
	for id, proof := range record.Proofs {
		reachable["proof:"+id+":target"] = dynamicGlobal{Type: proof.TargetType}
		reachable["proof:"+id+":interface"] = dynamicGlobal{Type: proof.InterfaceType}
	}
	record.Nominals = saveDynamicNominals(reachable)
	return record
}

func polymorphicMetadata(classes map[string][]byte) []byte {
	var text strings.Builder
	text.WriteString("ABLE-JVM-POLYMORPHIC-VALUES-6\n")
	for _, family := range genericLambdaFamilyOrder {
		for _, plan := range family.members {
			if !plan.class {
				continue
			}
			record := describePolymorphicSource(plan)
			if record == nil {
				continue
			}
			bindDynamicNominalImages(record.Nominals, classes)
			body, _ := json.Marshal(record)
			argument, _ := json.Marshal(describeDynamicGlobalType(fieldValueType()))
			scope, _ := json.Marshal(plan.template.home.full)
			var unused []string
			for _, index := range unusedPolymorphicParameters(plan.template.fn) {
				unused = append(unused, fmt.Sprint(index))
			}
			fmt.Fprintf(&text, "%s\t%t\t%s\t%s\t%s\t%s\n", strings.ReplaceAll(plan.storage, "/", "."), plan.template.home.dynamicSource,
				base64.RawStdEncoding.EncodeToString(body), base64.RawStdEncoding.EncodeToString(argument), base64.RawStdEncoding.EncodeToString(scope), strings.Join(unused, ","))
		}
	}
	return []byte(text.String())
}
