package dtl

// #include "bridge.h"
import "C"

import (
	"context"
	"runtime"
	"runtime/cgo"
)

// A Helper is a function of yours that transforms can call. It gets the types
// that Apply returns, at least one, which is Undefined if there are none. It can return anything that Apply takes. An error stops
// the transform; return Undefined if there is just no answer. Many goroutines can
// call it at once.
type Helper func(call *Call, args []any) (any, error)

// Register adds a helper for one kind of first argument, or for KindAny. Use the
// same name again to add another kind. This replaces a built-in helper of the
// same name and kind. KindNull is never used, as null counts as undefined here.
//
// It must come before the first use of the engine, and fails after that.
func (engine *Engine) Register(name string, kind Kind, helper Helper) error {
	defer runtime.KeepAlive(engine)
	engine.setup.Lock()
	defer engine.setup.Unlock()
	if engine.inUse.Load() {
		return &Error{Code: ErrArgument, Message: "register " + name + "() before the engine is used"}
	}
	handle := cgo.NewHandle(helper)
	number := C.uintptr_t(handle)
	if helper == nil || !bool(C.bridge_register(engine.core, chars(name), C.size_t(len(name)), C.dtl_kind(kind), number)) {
		handle.Delete()
		return &Error{Code: ErrArgument, Message: "helper " + name + "() needs a name, a kind and a function"}
	}
	return nil
}

// A Call is one use of a [Helper]. It is not valid after the helper returns.
type Call struct {
	run    *run
	core   *C.dtl_call
	failed bool
}

// Context is what was given to Apply. It carries values and cancellation to the
// helper.
func (call *Call) Context() context.Context { return call.run.ctx }

// Transform runs a transform that was given to the helper, as map() does. It is
// expression text, or the name of another transform. If it fails, the whole run
// stops with its error, whatever the helper returns.
func (call *Call) Transform(input, transform any) (any, error) {
	if call.core == nil {
		return nil, &Error{Code: ErrArgument, Message: "the call of the helper is over"}
	}
	data, err := encode(input)
	if err != nil {
		return nil, err
	}
	defer C.dtl_value_free(data)
	body, err := encode(transform)
	if err != nil {
		return nil, err
	}
	defer C.dtl_value_free(body)
	result := C.dtl_call_transform(call.core, data, body)
	if result == nil {
		call.failed = true
		return nil, &Error{Code: ErrHelper, Message: "the transform given to the helper failed"}
	}
	defer C.dtl_value_free(result)
	return decode(result), nil
}
