package dtl

// #include "bridge.h"
import "C"

import (
	"context"
	"runtime"
	"runtime/cgo"
)

// A run is one call to Apply, as the functions in callbacks.go see it. They are
// called on the goroutine that called Apply, while it waits.
type run struct {
	*choices
	ctx     context.Context
	host    Host
	options *C.dtl_options
	// What a helper or host returned, to go with the error that it causes.
	cause error
	// What a helper or host panicked with, to panic with again after the run.
	panicked any
}

func (engine *Engine) run(ctx context.Context, input, transform any, options []Option) (*C.dtl_value, error) {
	defer runtime.KeepAlive(engine)
	engine.use()
	chosen, err := choose(engine.options, options)
	if err != nil {
		return nil, err
	}
	if ctx.Err() != nil {
		return nil, stopped(ctx)
	}
	run := &run{choices: chosen, ctx: ctx}
	run.options = C.dtl_options_new(engine.core)
	defer C.dtl_options_free(run.options)
	handle := cgo.NewHandle(run)
	defer handle.Delete()
	run.setOptions(C.uintptr_t(handle))

	transforms, err := encode(transform)
	if err != nil {
		return nil, err
	}
	defer C.dtl_value_free(transforms)
	var data *C.dtl_value
	if host, ok := input.(Host); ok {
		run.host = host
	} else if data, err = encode(input); err != nil {
		return nil, err
	}
	defer C.dtl_value_free(data)
	return run.start(engine, data, transforms, C.uintptr_t(handle))
}

func (run *run) setOptions(handle C.uintptr_t) {
	for _, setting := range run.settings {
		C.dtl_options_set(run.options, setting.number, C.uint64_t(setting.value))
	}
	if zone := run.timezone; zone != "" {
		C.dtl_options_set_timezone(run.options, chars(zone), C.size_t(len(zone)))
	}
	C.bridge_set_data(run.options, handle)
	if run.debug != nil {
		C.bridge_set_debug(run.options, handle)
	}
	if run.warn != nil {
		C.bridge_set_warn(run.options, handle)
	}
	if run.clock != nil {
		C.bridge_set_clock(run.options, handle)
	}
	if run.random != nil {
		C.bridge_set_random(run.options, handle)
	}
}

func (run *run) start(engine *Engine, input, transforms *C.dtl_value, handle C.uintptr_t) (*C.dtl_value, error) {
	var name *C.char
	if run.name != "" {
		name = chars(run.name)
	}
	length := C.size_t(len(run.name))
	var failure *C.dtl_error
	var result *C.dtl_value
	unfollow := run.follow()
	if run.host != nil {
		result = C.bridge_apply_host(engine.core, handle, transforms, name, length, run.options, &failure)
	} else {
		result = C.dtl_apply(engine.core, input, transforms, name, length, run.options, &failure)
	}
	unfollow()
	if run.panicked != nil {
		C.dtl_value_free(result)
		C.dtl_error_free(failure)
		panic(run.panicked)
	}
	if result != nil {
		return result, nil
	}
	err := takeError(failure)
	switch err.Code {
	case ErrStopped:
		return nil, stopped(run.ctx)
	case ErrHelper, ErrHost:
		err.cause = run.cause
	}
	return nil, err
}

// follow stops the run when its context is done. The function it returns must
// be called before the options are freed.
func (run *run) follow() func() {
	finished := make(chan struct{})
	cancel := context.AfterFunc(run.ctx, func() {
		C.dtl_options_stop(run.options)
		close(finished)
	})
	return func() {
		if !cancel() {
			<-finished
		}
	}
}

func stopped(ctx context.Context) *Error {
	cause := context.Cause(ctx)
	return &Error{Code: ErrStopped, Message: "stopped: " + cause.Error(), cause: cause}
}

// guard keeps a panic in the host's code from passing through the core, which is
// not made of Go. The panic goes on when the core has stopped.
func (run *run) guard(body func()) {
	if run.panicked != nil {
		return
	}
	defer func() {
		if problem := recover(); problem != nil {
			run.panicked = problem
			C.dtl_options_stop(run.options)
		}
	}()
	body()
}
