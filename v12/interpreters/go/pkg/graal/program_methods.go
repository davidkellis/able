package graal

import "sort"

// programBuild is the program being compiled between the lowering of its
// functions and the writing of its classes.
type programBuild struct {
	*gen
	pool        *constPool
	methods     []methodInfo // of Program
	at          map[string]int
	structOrder []*structLayout
	main        *fnSig
	fields      []fieldInfo

	unions, structMethods, lambdas int // how many of the pending methods are in methods
	awaits                         int // one more than the await fallbacks in methods
	generators                     map[string]bool
	slotDefaults                   map[string]bool
	encodes, decodes               bool
	// closed says that classes are emitted while functions are still lowered,
	// so that what a class needs is not prepared for all of them in advance.
	closed bool
}

// put adds a method of Program or replaces it.
func (b *programBuild) put(methods ...methodInfo) {
	if b.at == nil {
		b.at = map[string]int{}
	}
	for ; len(b.at) < len(b.methods); b.at[b.methods[len(b.at)].name+b.methods[len(b.at)].desc] = len(b.at) {
	}
	for _, method := range methods {
		key := method.name + method.desc
		if index, found := b.at[key]; found {
			b.methods[index] = method
			continue
		}
		b.at[key] = len(b.methods)
		b.methods = append(b.methods, method)
	}
}

func (b *programBuild) lowerQueued() error {
	return emitQueuedImpls(b.file, b.pool, b.fns, b.spawns, b.structs, b.arrays, b.ifaces, b.generics, b.specs, &b.methods)
}

// collect lowers what the lowered functions asked for and gathers the methods
// that this left in several places. It may run again after more functions have
// been lowered.
func (b *programBuild) collect() error {
	for {
		before := len(b.methods)
		if err := b.queueSlotDefaults(); err != nil {
			return err
		}
		if err := b.lowerQueued(); err != nil {
			return err
		}
		if err := specializeCaptureRoutes(b.gen, b.lowerQueued); err != nil {
			return err
		}
		if b.closed {
			if err := b.lowerQueued(); err != nil {
				return err
			}
			if err := b.drainGenericLambdaEntries(&b.methods); err != nil {
				return err
			}
		} else if err := b.drainFormattingEntries(&b.methods); err != nil {
			return err
		}
		b.methods = append(b.methods, unionMethodInfos[b.unions:]...)
		b.methods = append(b.methods, structMethodInfos[b.structMethods:]...)
		b.methods = append(b.methods, lambdaInfos[b.lambdas:]...)
		b.unions, b.structMethods, b.lambdas = len(unionMethodInfos), len(structMethodInfos), len(lambdaInfos)
		if b.generators == nil {
			b.generators = map[string]bool{}
		}
		methods, classes, err := emitGeneratorHelpers(b.pool, b.structs, b.ifaces, b.generators)
		if err != nil {
			return err
		}
		b.methods = append(b.methods, methods...)
		lambdaClasses = append(lambdaClasses, classes...)
		if kernelUTF8EncodeNeeded && !b.encodes {
			b.encodes = true
			method, err := emitKernelUTF8Encode(b.pool)
			if err != nil {
				return err
			}
			b.methods = append(b.methods, method)
		}
		if kernelUTF8DecodeNeeded && !b.decodes {
			b.decodes = true
			method, err := emitKernelUTF8Decode(b.pool)
			if err != nil {
				return err
			}
			b.methods = append(b.methods, method)
		}
		if len(b.methods) == before {
			break
		}
	}
	if len(genericLambdaFamilyOrder) != 0 {
		owner, err := polymorphicOwnerMethod(b.pool)
		if err != nil {
			return err
		}
		b.put(owner)
	}
	if b.awaits == 0 || len(awaitFallbacks) >= b.awaits {
		for _, fallback := range awaitFallbacks {
			b.put(fallback.method)
		}
		fallback, err := emitAwaitFallback(b.pool)
		if err != nil {
			return err
		}
		b.put(fallback)
		b.awaits = 1 + len(awaitFallbacks)
	}
	return b.emitCaptureRouteMethods()
}

// pending reports that something waits for collect.
func (b *programBuild) pending() bool {
	return len(blanketPending) != 0 || len(unionMethodInfos) != b.unions || len(structMethodInfos) != b.structMethods || len(lambdaInfos) != b.lambdas ||
		len(generatorFamilies)+len(iteratorCloseBridges) != len(b.generators)
}

// start adds the methods with which the program starts.
func (b *programBuild) start() error {
	entry, err := emitEntry(b.pool)
	if err != nil {
		return err
	}
	b.put(entry)
	methods, fields, err := emitModuleInitialization(b.pool)
	if err != nil {
		return err
	}
	b.put(methods...)
	b.fields = fields
	return nil
}

func sortedNew[V any](values map[string]V, done map[string]bool) []string {
	var keys []string
	for key := range values {
		if !done[key] {
			keys = append(keys, key)
			done[key] = true
		}
	}
	sort.Strings(keys)
	return keys
}
