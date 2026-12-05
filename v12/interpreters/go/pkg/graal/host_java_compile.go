package graal

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"able/interpreter-go/internal/moduleenv"
	"able/interpreter-go/internal/releaseassets"
	"able/interpreter-go/pkg/ast"
)

func javaHostFunction(external *javaExtern) (string, error) {
	sig := external.sig
	var hostParams, ableParams, arguments []string
	for i, typ := range sig.params {
		var name string
		switch pattern := sig.fn.Params[i].Name.(type) {
		case *ast.Identifier:
			name = pattern.Name
		case *ast.TypedPattern:
			if identifier, ok := pattern.Pattern.(*ast.Identifier); ok {
				name = identifier.Name
			}
		}
		if name == "" {
			return "", fmt.Errorf("Java extern %s needs named parameters", sig.name)
		}
		hostParams = append(hostParams, javaHostType(typ)+" "+name)
		arg := fmt.Sprintf("$a%d", i)
		ableParams = append(ableParams, javaAbleType(typ)+" "+arg)
		arguments = append(arguments, javaIntoHost(typ, arg))
	}
	invocation := "$body_" + sig.jvm + "(" + strings.Join(arguments, ",") + ")"
	success, failure := "", "throw new Raised(HostSupport.error($e));"
	result := sig.ret
	if result.kind == kindResult {
		result = *result.elem
	}
	if sig.ret.kind == kindVoid {
		success = invocation + "; return;"
	} else {
		if sig.ret.kind == kindResult {
			value := javaFromHost(result, invocation)
			if result.kind == kindUnit {
				success = invocation + ";"
				value = "Unit.INSTANCE"
			}
			success += "Outcome $r=new Outcome(); $r.ok=true; $r.value=" + value + "; return $r;"
			failure = "Outcome $r=new Outcome(); $r.error=HostSupport.error($e); return $r;"
		} else {
			success = "return " + javaFromHost(result, invocation) + ";"
		}
	}
	return fmt.Sprintf("private static %s $body_%s(%s) throws Exception {%s\n}\npublic static %s $invoke_%s(%s) {try {%s} catch(Exception $e) {%s}}\n", javaHostType(sig.ret), sig.jvm, strings.Join(hostParams, ","), external.body, javaAbleType(sig.ret), sig.jvm, strings.Join(ableParams, ","), success, failure), nil
}

func javaHostClass(owner string, externs []*javaExtern) (string, error) {
	var out strings.Builder
	out.WriteString("package able.prog;\n")
	for _, prelude := range externs[0].preludes {
		out.WriteString(prelude + "\n")
	}
	out.WriteString("public final class " + strings.TrimPrefix(owner, "able/prog/") + " {\n")
	out.WriteString("private static RuntimeException host_error(String message) {return new HostSupport.Failure(message);}\n")
	conversions := map[string]valType{}
	var note func(valType)
	note = func(typ valType) {
		if typ.kind == kindResult {
			note(*typ.elem)
			return
		}
		if typ.kind == kindVoid {
			return
		}
		conversions[javaConversionID(typ)] = typ
		if typ.elem != nil {
			note(*typ.elem)
		}
	}
	for _, external := range externs {
		for _, typ := range external.sig.params {
			note(typ)
		}
		note(external.sig.ret)
		method, err := javaHostFunction(external)
		if err != nil {
			return "", err
		}
		out.WriteString(method)
	}
	var keys []string
	for key := range conversions {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		out.WriteString(javaConversionMethods(conversions[key]))
	}
	out.WriteString("}\n")
	return out.String(), nil
}

// javac sees the actual emitted carrier classes (those the adapters can
// observe; see compileHostJava). Generated adapters use direct typed access;
// neither discovery nor conversion requires reflective hot calls.
func addJavaExternClasses(classes map[string][]byte, fns []*fnSig) error {
	groups := map[string][]*javaExtern{}
	for _, sig := range fns {
		if sig.extern != nil {
			groups[sig.extern.owner] = append(groups[sig.extern.owner], sig.extern)
		}
	}
	if len(groups) == 0 {
		return nil
	}
	support, err := dynSources.ReadFile("dynruntime/HostSupport.java")
	if err != nil {
		return err
	}
	sources := map[string][]byte{"HostSupport.java": support}
	for _, owner := range sortedKeys(groups) {
		body, err := javaHostClass(owner, groups[owner])
		if err != nil {
			return err
		}
		sources[strings.TrimPrefix(owner, "able/prog/")+".java"] = []byte(body)
	}
	compiled, err := compileHostJava(classes, sources)
	if err != nil {
		return err
	}
	for _, name := range sortedKeys(compiled) {
		if _, exists := classes[name]; exists {
			return fmt.Errorf("Java host prelude conflicts with emitted class %s", name)
		}
		classes[name] = compiled[name]
	}
	return nil
}

func javaExternCompiler() (string, []string, error) {
	if releaseassets.Available() {
		home, err := moduleenv.ResolveAbleHome()
		if err != nil {
			return "", nil, err
		}
		root, err := releaseassets.Install(home)
		if err != nil {
			return "", nil, err
		}
		return moduleenv.JavaExecutable(), []string{
			"--add-modules", "java.compiler", "-jar", filepath.Join(root, "ecj.jar"),
			"-nowarn", "-source", "21", "-target", "21",
		}, nil
	}
	javac := findJavac()
	if javac == "" {
		return "", nil, fmt.Errorf("Java extern compilation requires javac")
	}
	return javac, []string{"--release", "21"}, nil
}
