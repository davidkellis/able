package graal

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

const dynamicArgumentsPath = "META-INF/able-jvm-arguments"

func (g *gen) emitDynamicArgument(expr ast.Expression) (valType, error) {
	return g.emitDynamicArgumentContext(expr, fieldValueType())
}

func (g *gen) emitDynamicArgumentContext(expr ast.Expression, want valType) (valType, error) {
	carrier, _, err := g.emitDynamicArgumentShape(expr, want)
	return carrier, err
}

func (g *gen) emitDynamicArgumentShape(expr ast.Expression, want valType) (valType, valType, error) {
	if boundaryIntegerLiteral(expr) != nil {
		return fieldValueType(), fieldValueType(), g.emitBoundaryValue(expr)
	}
	got, err := g.emitExpectedRaw(expr, want)
	if err != nil {
		return valType{}, valType{}, err
	}
	semantic := got
	if !dynamicScalarArgument(got) || got.kind == kindFuture {
		err = g.emitSemanticValue(got)
		got = fieldValueType()
	}
	return got, semantic, err
}

// Decoders belong to the declaration, just like result packers. Linking installs
// native argument filters once; hot calls never inspect declaration metadata.
func (g *gen) dynamicArgumentMetadata(functions []*fnSig, entry string) ([]byte, error) {
	var out strings.Builder
	out.WriteString("ABLE-JVM-ARGUMENTS-1\n")
	previous := currentTypes()
	defer previous.activate()
	for _, fn := range functions {
		if fn.generic || fn.fn == nil || (fn.fn.IsPrivate && !dynamicLocalDeclaration(fn)) || fn.home == nil || (!fn.exportedEntry && (!fn.home.dynamicSource || fn.home.full != entry)) {
			continue
		}
		fn.home.types.activate()
		key := fn.jvm + "\n" + fn.desc + "\n"
		for _, parameter := range fn.params {
			key += typeIdentity(parameter) + dictionarySpecKey(parameter) + "\n"
		}
		sum := sha256.Sum256([]byte(key))
		class := fmt.Sprintf("able/prog/DynArgument_%x", sum[:12])
		pool := newConstPool()
		var methods []methodInfo
		for i, parameter := range fn.params {
			a := newAssembler(pool)
			a.noteLocal(0, fieldValueType().vinfo())
			context := g.callableConversionContext(a, 1)
			context.fn, context.subst, context.aliases = fn, fn.subst, aliasesOf(fn)
			context.bindings, context.overlay, context.boxed, context.localVersions = map[string]binding{}, nil, nil, nil
			a.ldcString("")
			a.astore(context.scratchRef, "java/lang/String")
			_, err := context.emitKernelOperation(func() (valType, error) {
				a.aload(0)
				if !dynamicEntryLiteralArgument(fn, i) {
					context.adoptBoundaryInteger(parameter)
				}
				if name := dynamicParameterName(fn, i); name != "" && parameter.kind != kindUnit && !context.assignable(fieldValueType(), parameter) {
					return parameter, context.emitBoundaryConversion(parameter, "Parameter type mismatch for '"+name+"': expected ")
				}
				return parameter, context.coerce(fieldValueType(), parameter, fn.fn)
			})
			if err != nil {
				return nil, err
			}
			returnPartialValue(a, parameter)
			method, err := a.finish(0x0009, fmt.Sprintf("argument$%d", i), methodDesc([]valType{fieldValueType()}, parameter))
			if err != nil {
				return nil, err
			}
			methods = append(methods, method)
		}
		names := make([]string, len(fn.params))
		for i := range fn.params {
			names[i] = dynamicParameterName(fn, i)
		}
		named := newAssembler(pool)
		named.ldcString(strings.Join(names, ","))
		named.areturn()
		namesMethod, err := named.finish(0x0009, "names$", "()Ljava/lang/String;")
		if err != nil {
			return nil, err
		}
		methods = append(methods, namesMethod)
		last := len(fn.params) - 1
		if last >= 0 && nullableParameter(fn.params[last]) {
			method, err := g.dynamicOmittedArgument(pool, fn, last)
			if err != nil {
				return nil, err
			}
			methods = append(methods, method)
		}
		packers, err := g.dynamicScalarArgumentPackers(pool)
		if err != nil {
			return nil, err
		}
		methods = append(methods, packers...)
		partials, err := g.dynamicNamedPartialArguments(pool, fn, class)
		if err != nil {
			return nil, err
		}
		methods = append(methods, partials...)
		prepared, err := g.dynamicNamedSpawnArguments(pool, fn, class)
		if err != nil {
			return nil, err
		}
		methods = append(methods, prepared...)

		body := (&classImage{name: class, super: "java/lang/Object", access: 0x0031, pool: pool, methods: methods}).bytes()
		lambdaClasses = append(lambdaClasses, namedBytes{name: class, body: body})
		out.WriteString(fn.jvm + "\t" + strings.ReplaceAll(class, "/", ".") + "\t" + fn.desc + "\t")
		out.WriteString(base64.RawURLEncoding.EncodeToString([]byte(dynamicFunctionABI(fn))))
		out.WriteByte('\n')
	}
	return []byte(out.String()), nil
}

// A typed primitive can require a semantic parameter (for example String to
// ?String). Keep its native call-site carrier; link the shared packer only when
// that parameter requires a checked semantic projection.
func (g *gen) dynamicScalarArgumentPackers(pool *constPool) ([]methodInfo, error) {
	types := []valType{stringType(), boolType(), floatType(), doubleType(), nilType(), unitType(), charType()}
	for _, width := range []int{8, 16, 32, 64, 128} {
		types = append(types, integerType(width, false), integerType(width, true))
	}
	var methods []methodInfo
	for _, typ := range types {
		a := newAssembler(pool)
		a.noteLocal(0, typ.vinfo())
		context := g.callableConversionContext(a, typ.slots())
		context.load(0, typ)
		if err := context.emitSemanticValue(typ); err != nil {
			return nil, err
		}
		a.areturn()
		method, err := a.finish(0x0009, "scalar$"+dynamicScalarTag(typ), methodDesc([]valType{typ}, fieldValueType()))
		if err != nil {
			return nil, err
		}
		methods = append(methods, method)
	}
	return methods, nil
}

// Only the final nullable parameter is optional. Construct its native nil with
// the declaration's ordinary conversion rules, including named union layouts.
func (g *gen) dynamicOmittedArgument(pool *constPool, fn *fnSig, last int) (methodInfo, error) {
	parameter := fn.params[last]
	a := newAssembler(pool)
	context := g.callableConversionContext(a, 0)
	context.fn, context.subst, context.aliases = fn, fn.subst, aliasesOf(fn)
	context.bindings, context.overlay, context.boxed, context.localVersions = map[string]binding{}, nil, nil, nil
	a.ldcString("")
	a.astore(context.scratchRef, "java/lang/String")
	a.aconstNull()
	a.checkcast("java/lang/Object")
	if err := context.coerce(nilType(), parameter, fn.fn); err != nil {
		return methodInfo{}, err
	}
	returnPartialValue(a, parameter)
	return a.finish(0x0009, fmt.Sprintf("omitted$%d", last), methodDesc(nil, parameter))
}

// dynamicParameterName names a plainly bound parameter for mismatch messages.
func dynamicParameterName(fn *fnSig, index int) string {
	if fn.fn == nil || index >= len(fn.fn.Params) || fn.fn.Params[index] == nil {
		return ""
	}
	if id, ok := fn.fn.Params[index].Name.(*ast.Identifier); ok && id != nil {
		return lexicalSourceName(id.Name)
	}
	return ""
}
