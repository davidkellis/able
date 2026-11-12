package graal

const semanticErrorViewClass = "able/prog/ErrorValueView"

// Error is a language-owned interface. Its capability code belongs to the
// shared runtime so native storage graphs retain compatible loader ownership.
func semanticErrorReceiver(typ valType) bool {
	return typ.kind == kindInterface && typ.class == errorClass
}

func emitSemanticErrorMembers(pool *constPool, class string) ([]methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	a.noteLocal(1, stringType().vinfo())
	a.aload(1)
	a.invoke(0xb8, "able/prog/ErrorMembers", "hasMember", "(Ljava/lang/String;)Z", false)
	a.ireturn()
	has, err := a.finish(0x0001, "hasMember", "(Ljava/lang/String;)Z")
	if err != nil {
		return nil, err
	}
	a = newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	a.noteLocal(1, fieldValueType().vinfo())
	a.noteLocal(2, stringType().vinfo())
	a.aload(1)
	a.aload(2)
	params := []valType{fieldValueType(), stringType()}
	for _, typ := range []valType{callableShapeType(nil, stringType()), callableShapeType(nil, errorCauseType()), errorType(), nilType(), stringType()} {
		a.ldcString(typeIdentity(typ))
		params = append(params, stringType())
	}
	a.invoke(0xb8, "able/prog/ErrorMembers", "member", methodDesc(params, fieldValueType()), false)
	a.areturn()
	member, err := a.finish(0x0001, "member", methodDesc([]valType{fieldValueType(), stringType()}, fieldValueType()))
	return []methodInfo{has, member}, err
}
