package graal

func hashExposeMethod(field string) string  { return hashHandleCacheField(field) + "$expose" }
func hashAssignMethod(field string) string  { return hashHandleCacheField(field) + "$assign" }
func hashResolveMethod(field string) string { return hashHandleCacheField(field) + "$resolve" }

// All source-level reads must expose owned storage, including reads introduced
// by patterns and functional updates. Kernel operations use their separate
// cached integer/Data snapshot and deliberately do not call this accessor.
func (g *gen) getStructField(class, field string, typ valType) {
	if kernelHashHandleFields[class][field] {
		g.a.invoke(0xb6, class, hashExposeMethod(field), "()J", true)
		return
	}
	g.a.getfield(class, field, typ.descriptor())
}

func (g *gen) putStructField(class, field string, typ valType) {
	if kernelHashHandleFields[class][field] {
		g.a.invoke(0xb6, class, hashAssignMethod(field), "(J)V", true)
		return
	}
	g.a.putfield(class, field, typ.descriptor())
}

func emitHashHandleMembers(pool *constPool, layout *structLayout) ([]methodInfo, error) {
	var methods []methodInfo
	for _, field := range layout.fields {
		if !kernelHashHandleFields[layout.className][field.name] {
			continue
		}
		self := vinfo{kind: vtObject, class: layout.className}
		a := newAssembler(pool)
		a.noteLocal(0, self)
		a.aload(0)
		a.getfield(layout.className, field.name, "J")
		a.lstore(1)
		a.lload(1)
		a.lconst(0)
		a.lcmp()
		a.ifBranch(0x9a, "exposed")
		a.lload(1)
		a.aload(0)
		a.getfield(layout.className, hashHandleCacheField(field.name), hashDataDesc)
		a.invoke(0xb8, hashStorageClass, "expose", "(J"+hashDataDesc+")J", false)
		a.lstore(1)
		a.aload(0)
		a.lload(1)
		a.putfield(layout.className, field.name, "J")
		a.label("exposed")
		a.lload(1)
		a.lreturn()
		getter, err := a.finish(0x1001, hashExposeMethod(field.name), "()J")
		if err != nil {
			return nil, err
		}
		a = newAssembler(pool)
		a.noteLocal(0, self)
		a.noteLocal(1, field.typ.vinfo())
		a.aload(0)
		a.aconstNull()
		a.checkcast(hashDataClass)
		a.putfield(layout.className, hashHandleCacheField(field.name), hashDataDesc)
		a.aload(0)
		a.lload(1)
		a.putfield(layout.className, field.name, "J")
		a.retV()
		setter, err := a.finish(0x1001, hashAssignMethod(field.name), "(J)V")
		if err != nil {
			return nil, err
		}
		methods = append(methods, getter, setter)
		a = newAssembler(pool)
		a.noteLocal(0, self)
		a.noteLocal(1, field.typ.vinfo())
		a.noteLocal(3, vinfo{kind: vtObject, class: hashDataClass})
		a.lload(1)
		a.aload(3)
		a.invoke(0xb8, hashStorageClass, "resolveCache", "(J"+hashDataDesc+")"+hashDataDesc, false)
		a.astore(4, hashDataClass)
		a.aload(3)
		a.aload(4)
		a.pop(vtObject)
		a.pop(vtObject)
		a.branch(0xa5, "resolved") // if_acmpeq
		a.aload(0)
		a.aload(4)
		a.putfield(layout.className, hashHandleCacheField(field.name), hashDataDesc)
		a.label("resolved")
		a.aload(4)
		a.areturn()
		resolver, err := a.finish(0x1001, hashResolveMethod(field.name), "(J"+hashDataDesc+")"+hashDataDesc)
		if err != nil {
			return nil, err
		}
		methods = append(methods, resolver)
	}
	return methods, nil
}
