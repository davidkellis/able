package interpreter

import "able/interpreter-go/pkg/runtime"

// attachImplMethodContext gives each implementation method its impl context.
// Interface defaults get a copy marked defaultBody (spec 10.3.4).
func attachImplMethodContext(methods map[string]runtime.Value, ctx *implMethodContext) {
	if ctx == nil {
		return
	}
	defaultCtx := *ctx
	defaultCtx.defaultBody = true
	for _, method := range methods {
		switch fn := method.(type) {
		case *runtime.FunctionValue:
			if fn == nil {
				continue
			}
			wrapped := runtime.NewEnvironment(fn.Closure)
			if fn.InterfaceDefault {
				wrapped.SetRuntimeData(&defaultCtx)
			} else {
				wrapped.SetRuntimeData(ctx)
			}
			fn.Closure = wrapped
		case *runtime.FunctionOverloadValue:
			if fn == nil {
				continue
			}
			for _, entry := range fn.Overloads {
				if entry == nil {
					continue
				}
				wrapped := runtime.NewEnvironment(entry.Closure)
				wrapped.SetRuntimeData(ctx)
				entry.Closure = wrapped
			}
		}
	}
}
