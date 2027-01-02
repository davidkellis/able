package graal

import (
	"cmp"
	"crypto/sha256"
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
)

type javaExtern struct {
	owner    string
	body     string
	preludes []string
	sig      *fnSig
	at       nodePosition
	node     *ast.ExternFunctionBody
	file     string
}

var javaExternDefinitions map[*ast.FunctionDefinition]*javaExtern

func rejectDynamicModuleExterns(name string, module *ast.Module) error {
	for _, statement := range module.Body {
		switch host := statement.(type) {
		case *ast.ExternFunctionBody:
			return fmt.Errorf("%s:%d: host extern bodies are not permitted in dynamic packages", name, lineOf(host))
		case *ast.PreludeStatement:
			return fmt.Errorf("%s:%d: host preludes are not permitted in dynamic packages", name, lineOf(host))
		}
	}
	return nil
}

func rejectDynamicPackageExterns(program *driver.Program, name string) error {
	for _, module := range program.Modules {
		if module != nil && module.Package == name && module.AST != nil {
			if err := rejectDynamicModuleExterns(name, module.AST); err != nil {
				return err
			}
		}
	}
	return nil
}

// Resolve aliases in the defining package. Parameter names and result types
// cannot distinguish overloads; the latter must agree with an Able fallback.
func hostSignatureKey(fn *ast.FunctionDefinition, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) (string, error) {
	params := make([]string, len(fn.Params))
	for i, param := range fn.Params {
		typ, err := resolveTypeEnv(paramTypeExpr(param), structs, ifaces, nil)
		if err != nil {
			return "", err
		}
		params[i] = typeIdentity(valueType(typ))
	}
	return fn.ID.Name + "(" + strings.Join(params, ",") + ")", nil
}

func selectJavaExterns(filename string, module *ast.Module, prefix string, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) (*ast.Module, error) {
	var preludes []string
	selected := map[string]*ast.ExternFunctionBody{}
	var ordered []*ast.ExternFunctionBody
	for _, statement := range module.Body {
		switch node := statement.(type) {
		case *ast.PreludeStatement:
			if node.Target == ast.HostTargetJava {
				preludes = append(preludes, node.Code)
			}
		case *ast.ExternFunctionBody:
			if node.Target != ast.HostTargetJava {
				continue
			}
			if node.Signature == nil || node.Signature.ID == nil {
				return nil, fmt.Errorf("%s:%d: extern needs a function signature", filename, lineOf(node))
			}
			fn := node.Signature
			if len(fn.GenericParams) != 0 || len(fn.InferredGenericParams) != 0 || len(fn.WhereClause) != 0 {
				return nil, fmt.Errorf("%s:%d: Java extern signatures must use concrete core types", filename, lineOf(node))
			}
			key, err := hostSignatureKey(fn, structs, ifaces)
			if err != nil {
				return nil, fmt.Errorf("%s:%d: Java extern %s: %w", filename, lineOf(node), fn.ID.Name, err)
			}
			if selected[key] != nil {
				return nil, fmt.Errorf("%s:%d: duplicate Java extern for %s", filename, lineOf(node), fn.ID.Name)
			}
			selected[key] = node
			ordered = append(ordered, node)
		}
	}
	if len(ordered) == 0 {
		return module, nil
	}
	copy := *module
	copy.Body = nil
	for _, statement := range module.Body {
		if fn, ok := statement.(*ast.FunctionDefinition); ok && fn.ID != nil {
			key, keyErr := hostSignatureKey(fn, structs, ifaces)
			if keyErr == nil && selected[key] != nil {
				if fn.ReturnType != nil {
					fallback, err := resolveTypeEnv(fn.ReturnType, structs, ifaces, nil)
					if err != nil {
						return nil, err
					}
					host, err := resolveTypeEnv(selected[key].Signature.ReturnType, structs, ifaces, nil)
					if err != nil {
						return nil, err
					}
					if !fallback.same(host) {
						return nil, fmt.Errorf("%s:%d: Java extern result conflicts with Able fallback %s", filename, lineOf(fn), fn.ID.Name)
					}
				}
				continue // The matching Java body overrides the Able fallback.
			}
		}
		copy.Body = append(copy.Body, statement)
	}
	digest := sha256.Sum256([]byte(filename + "\x00" + prefix))
	owner := fmt.Sprintf("able/prog/Host_%x", digest[:10])
	for _, node := range ordered {
		fn := *node.Signature
		fn.Body = ast.Block()
		sourceOrigins[&fn] = sourceFile(node, filename)
		javaExternDefinitions[&fn] = &javaExtern{owner: owner, body: node.Body, preludes: preludes, at: lineOf(node), node: node, file: filename}
		copy.Body = append(copy.Body, &fn)
	}
	return &copy, nil
}

func (external *javaExtern) bind(sig *fnSig) error {
	if err := checkJavaHostType(sig.ret, true); err != nil {
		return fmt.Errorf("Java extern %s result: %w", sig.name, err)
	}
	for _, typ := range sig.params {
		if err := checkJavaHostType(typ, false); err != nil {
			return fmt.Errorf("Java extern %s parameter: %w", sig.name, err)
		}
	}
	external.sig = sig
	return nil
}

func checkJavaHostType(typ valType, result bool) error {
	switch typ.kind {
	case kindLong, kindWide, kindFloat, kindDouble, kindBool, kindString, kindHostHandle, kindNil, kindUnit:
		return nil
	case kindVoid:
		if result {
			return nil
		}
	case kindArray, kindOption:
		return checkJavaHostType(*typ.elem, false)
	case kindResult:
		if result {
			return checkJavaHostType(*typ.elem, false)
		}
	}
	return fmt.Errorf("type %s is outside the strict core host mapping; use an explicit adapter", typ)
}

func emitJavaExternCall(pool *constPool, fn *fnSig) (methodInfo, error) {
	a := newAssembler(pool)
	g := &gen{a: a}
	slot := 0
	for _, typ := range fn.params {
		a.noteLocal(slot, typ.vinfo())
		g.load(slot, typ)
		slot += typ.slots()
	}
	if len(incomingScopedProgram) != 0 {
		a.invokeDynamicIndex(pool.scopedNativeIndex(fn.jvm, fn.name, "call", fn.desc), fn.desc)
	} else {
		a.invoke(0xb8, fn.extern.owner, hostInvokePrefix+fn.jvm, fn.desc, false)
	}
	switch fn.ret.kind {
	case kindVoid:
		a.retV()
	case kindLong:
		a.lreturn()
	case kindBool:
		a.ireturn()
	case kindFloat, kindDouble:
		a.floatReturn(fn.ret.vinfo())
	default:
		a.areturn()
	}
	return a.finish(0x0009, cmp.Or(fn.emittedAs, fn.jvm), fn.desc)
}
