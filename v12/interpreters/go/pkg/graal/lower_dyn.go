package graal

import (
	"able/interpreter-go/pkg/ast"
	"embed"
	"strings"
)

//go:embed dynruntime/*.java
var dynSources embed.FS

const (
	dynClass        = "able/prog/Dyn"
	dynPackageClass = "able/prog/DynPackage"
)

type dynBinding struct {
	pkg    string
	method string
}

func dynType() valType { return valType{kind: kindDyn, class: dynPackageClass} }

func dynamicValueType() valType {
	value := fieldValueType()
	value.openValue = true
	return value
}

func (g *gen) bindDynImport(stmt *ast.DynImportStatement) error {
	if stmt == nil || len(stmt.PackagePath) == 0 {
		return g.fail(stmt, "dynimport needs a package")
	}
	if stmt.IsWildcard {
		return g.fail(stmt, "dynimport has no wildcard form; list the names it binds, as in `dynimport pkg.{name}`")
	}
	pkg := joinPath(stmt.PackagePath)
	if len(stmt.Selectors) == 0 {
		local := stmt.PackagePath[len(stmt.PackagePath)-1].Name
		if stmt.Alias != nil {
			local = stmt.Alias.Name
		}
		g.dynNames[local] = dynBinding{pkg: pkg}
		return nil
	}
	for _, sel := range stmt.Selectors {
		if sel == nil || sel.Name == nil {
			return g.fail(stmt, "dynimport selector is missing a name")
		}
		local := sel.Name.Name
		if sel.Alias != nil {
			local = sel.Alias.Name
		}
		g.dynNames[local] = dynBinding{pkg: pkg, method: sel.Name.Name}
	}
	return nil
}

func (g *gen) emitDynFunc(call *ast.FunctionCall) (valType, bool, error) {
	if !g.hinted && g.localDynamicFunction(call.Callee) == nil {
		typ, found, err := g.emitDynScalarCall(call, "value")
		if found {
			typ = dynamicValueType()
		}
		return typ, found, err
	}
	if want, native := g.nativeDynamicResult(call); native {
		got, found, err := g.emitDynScalarCall(call, "value")
		if err == nil && found {
			err = g.coerce(got, want, call)
		}
		return want, found, err
	}
	if g.hinted && (g.hint.kind == kindFieldValue || !dynamicScalarArgument(g.hint) && g.hint.kind != kindVoid) {
		return g.emitDynScalarCall(call, "value")
	}
	// An unhinted open Option/Result result has no scalar call tag: link the
	// encoded value and convert it to the declared result here.
	if want := g.dynamicCallResult(call); !g.hinted && !dynamicScalarArgument(want) && want.kind != kindVoid {
		got, found, err := g.emitDynScalarCall(call, "value")
		if err == nil && found {
			err = g.coerce(got, want, call)
		}
		return want, found, err
	}
	return g.emitDynScalarCall(call, "call")
}

func (g *gen) emitDynScalarCall(call *ast.FunctionCall, mode string) (valType, bool, error) {
	binding, ok := g.dynFunctionBinding(call.Callee)
	if !ok {
		return valType{}, false, nil
	}
	defer g.source(call)()
	desc := "("
	var tags []string
	var semanticArguments []valType
	local := g.localDynamicFunction(call.Callee)
	if len(call.Using) != 0 {
		openCallUsing(call)
		var params []valType
		if local != nil {
			params = local.params
		}
		if err := g.checkCarriedUsing(call, params, call.Arguments); err != nil {
			return valType{}, true, err
		}
	}
	for index, arg := range call.Arguments {
		leave := g.withoutValueContext()
		want := fieldValueType()
		if local != nil && index < len(local.params) {
			parameter := local.params[index]
			_, structure := arg.(*ast.StructLiteral)
			if parameter.kind == kindFunc || structure && parameter.kind == kindStruct || g.typesLiteral(parameter, arg) {
				want = parameter // Construct literals in their declared context; filters still check after all arguments.
			}
		}
		got, semantic, err := g.emitLocalArgument(local, index, call, want)
		leave()
		if err != nil {
			return valType{}, true, err
		}
		semanticArguments = append(semanticArguments, semantic)
		desc += got.descriptor()
		tags = append(tags, dynamicScalarTag(got))
	}
	ret := g.dynamicCallResult(call)
	if mode == "value" {
		ret = fieldValueType()
	} else if mode == "format" {
		ret = stringType()
	} else if mode == "truth" {
		ret = boolType()
	} else if mode == "discard" {
		ret = valType{kind: kindVoid}
	}
	tags = append(tags, dynamicScalarTag(ret))
	request, err := g.dynamicGenericCallRequest(call, binding.method, semanticArguments)
	if err != nil {
		return valType{}, true, err
	}
	g.emitDynamicConsumer(binding, desc+")"+ret.descriptor(), mode+"$"+strings.Join(tags, "$"), request)
	return ret, true, nil
}

func (g *gen) dynCallType(mem *ast.MemberAccessExpression, args []ast.Expression) (valType, bool, error) {
	obj, _ := mem.Object.(*ast.Identifier)
	member, _ := mem.Member.(*ast.Identifier)
	if obj == nil || member == nil || obj.Name != "dyn" {
		return valType{}, false, nil
	}
	switch member.Name {
	case "as_interface":
		target, err := g.dynamicInterfaceTarget(args, mem)
		return outcomeType(kindOption, target), true, err
	case "def_package", "package":
		return outcomeType(kindResult, dynType()), true, nil
	case "eval":
		return outcomeType(kindResult, dynamicValueType()), true, nil
	default:
		return valType{}, true, g.fail(mem, "dyn.%s is not lowered yet", member.Name)
	}
}

func (g *gen) dynMethodType(name string, at ast.Node) (valType, error) {
	if name == "eval" {
		return outcomeType(kindResult, dynamicValueType()), nil
	}
	if name == "remove" {
		return valType{kind: kindVoid}, nil
	}
	if name != "def" {
		return valType{}, g.fail(at, "dyn package method %s is not lowered yet", name)
	}
	return outcomeType(kindResult, unitType()), nil
}

func (g *gen) emitDynStatic(mem *ast.MemberAccessExpression, name string, args []ast.Expression) (valType, bool, error) {
	obj, _ := mem.Object.(*ast.Identifier)
	if obj == nil || obj.Name != "dyn" {
		return valType{}, false, nil
	}
	switch name {
	case "as_interface":
		typ, err := g.emitDynamicInterface(args, mem)
		return typ, true, err
	case "package":
		return g.emitDynPackageLookup(mem, args)
	case "def_package":
		if len(args) != 1 {
			return valType{}, true, g.fail(mem, "dyn.def_package expects a package name")
		}
		if err := g.emitStringArg(args[0]); err != nil {
			return valType{}, true, err
		}
		g.a.invoke(0xb8, dynClass, "defPackage", "(Ljava/lang/String;)L"+dynPackageClass+";", false)
		g.packSuccess(dynType())
		return outcomeType(kindResult, dynType()), true, nil
	case "eval":
		g.a.ldcString("dyn.eval")
		g.a.invoke(0xb8, dynClass, "defPackage", "(Ljava/lang/String;)L"+dynPackageClass+";", false)
		typ, err := g.emitDynEvaluation(args, mem)
		return typ, true, err
	default:
		return valType{}, true, g.fail(mem, "dyn.%s is not lowered yet", name)
	}
}

func (g *gen) emitDynMethod(name string, args []ast.Expression, at ast.Node) (valType, error) {
	if name == "eval" {
		return g.emitDynEvaluation(args, at)
	}
	if name == "remove" {
		if len(args) != 0 {
			return valType{}, g.fail(at, "remove takes no arguments")
		}
		return g.emitKernelOperation(func() (valType, error) {
			g.a.invoke(0xb8, dynClass, "remove", "(L"+dynPackageClass+";)V", false)
			return valType{kind: kindVoid}, nil
		})
	}
	if name != "def" {
		return valType{}, g.fail(at, "dyn package method %s is not lowered yet", name)
	}
	if len(args) != 1 {
		return valType{}, g.fail(at, "def expects source")
	}
	if err := g.emitStringArg(args[0]); err != nil {
		return valType{}, err
	}
	g.a.ldcClass(programClass)
	g.a.invoke(0xb8, dynClass, "tryDefine", "(L"+dynPackageClass+";Ljava/lang/String;Ljava/lang/Class;)Ljava/lang/Object;", false)
	return g.packDynDefinitionResult(), nil
}

func (g *gen) emitStringArg(expr ast.Expression) error {
	typ, err := g.emitExpr(expr)
	if err != nil {
		return err
	}
	if typ.kind != kindString {
		return g.fail(expr, "expected a String")
	}
	return nil
}
