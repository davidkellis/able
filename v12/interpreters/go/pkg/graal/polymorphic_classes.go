package graal

import "fmt"

func polymorphicClosureMethods(pool *constPool, plan *genericLambdaPlan) ([]methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: plan.storage})
	a.invoke(0xb8, programClass, "$polymorphic_owner", "()Ljava/lang/invoke/MethodHandles$Lookup;", false)
	a.areturn()
	owner, err := a.finish(0x0001, "$owner", "()Ljava/lang/invoke/MethodHandles$Lookup;")
	if err != nil {
		return nil, err
	}
	a = newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: plan.storage})
	a.noteLocal(1, vinfo{kind: vtInt})
	for index, capture := range plan.captures {
		next := fmt.Sprintf("capture_%d", index)
		a.iload(1)
		a.iconst(index)
		a.ifIcmp(0xa0, next)
		a.aload(0)
		a.getfield(plan.storage, fmt.Sprintf("c%d", index), "L"+cellClass(capture.typ)+";")
		a.areturn()
		a.label(next)
	}
	emitStateThrow(a, "polymorphic capture index is invalid")
	read, err := a.finish(0x0001, "$capture", "(I)Ljava/lang/Object;")
	return []methodInfo{owner, read}, err
}

func polymorphicOwnerMethod(pool *constPool) (methodInfo, error) {
	a := newAssembler(pool)
	a.invoke(0xb8, "java/lang/invoke/MethodHandles", "lookup", "()Ljava/lang/invoke/MethodHandles$Lookup;", false)
	a.areturn()
	return a.finish(0x0009, "$polymorphic_owner", "()Ljava/lang/invoke/MethodHandles$Lookup;")
}
