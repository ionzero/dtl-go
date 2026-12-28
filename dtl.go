// Package dtl runs transforms written in DTL, the Data Transformation Language.
//
//	engine, err := dtl.New()
//	total, err := engine.Apply(ctx, order, "(: $price * $quantity :)")
//
// # Values
//
// Data goes in as encoding/json would write it: maps, slices, structs with json
// tags, and so on. Besides that, []byte is bytes, and [Undefined] is undefined.
//
// Results come out as nil, bool, [json.Number], string, []byte, []any,
// map[string]any or [Undefined]. A number is always a json.Number, because DTL's
// numbers are exact and may not fit any other type. Use [Engine.ApplyTo] to get a
// result as a type of your own.
//
// Go's maps have no order, so their keys are given to DTL sorted. JSON text in a
// [json.RawMessage] keeps its order, both as input and as the target of ApplyTo.
package dtl

// #include "bridge.h"
import "C"

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
)

// The version of dtl.h, to compare with Version.
const headerVersion = C.DTL_VERSION

// Version is the version of DTL that is in the program, such as 7.0.0.
func Version() string { return C.GoString(C.dtl_version()) }

// An Engine runs transforms. Any number of goroutines can use one at once. It
// remembers the expressions it has parsed, so keep it rather than making another.
type Engine struct {
	core    *C.dtl_engine
	options []Option
	// Helpers can only be added before the first run.
	setup sync.Mutex
	inUse atomic.Bool
}

// use ends the time in which helpers can be added.
func (engine *Engine) use() {
	if !engine.inUse.Load() {
		engine.setup.Lock()
		defer engine.setup.Unlock()
		engine.inUse.Store(true)
	}
}

// New makes an engine. The options are used for every run, unless the call to
// Apply gives its own.
func New(options ...Option) (*Engine, error) {
	chosen, err := choose(options)
	if err != nil {
		return nil, err
	}
	core := C.dtl_engine_new()
	if core == nil {
		return nil, &Error{Code: ErrInternal, Message: "the engine could not be made"}
	}
	engine := &Engine{core: core, options: options}
	runtime.AddCleanup(engine, func(core *C.dtl_engine) { C.dtl_engine_free(core) }, core)
	// This is only to find a mistake in the name now, and not at the first run.
	if zone := chosen.timezone; zone != "" {
		if failure := C.dtl_engine_set_timezone(core, chars(zone), C.size_t(len(zone))); failure != nil {
			return nil, takeError(failure)
		}
	}
	return engine, nil
}

// Apply runs a transform and returns a complete copy of the result.
//
// The transform is one of:
//   - text, such as "(: $price * 2 :)"
//   - a map or struct of named transforms, which starts at "out"
//   - either of these as a [Value], which is faster to use many times
//
// The input is any data, or a [Host] that is asked for the parts that are used.
//
// Missing data and unsuitable types are not errors in DTL. They give Undefined. An
// error means that the expression is malformed or that something stopped it, such
// as a limit or ctx being done. It is always an [*Error].
func (engine *Engine) Apply(ctx context.Context, input, transform any, options ...Option) (any, error) {
	result, err := engine.run(ctx, input, transform, options)
	if err != nil {
		return nil, err
	}
	defer C.dtl_value_free(result)
	return decode(result), nil
}

// ApplyTo runs a transform and stores the result in target, a pointer, as
// [json.Unmarshal] does. If the result is undefined, target is left as it is.
func (engine *Engine) ApplyTo(ctx context.Context, target, input, transform any, options ...Option) error {
	result, err := engine.run(ctx, input, transform, options)
	if err != nil {
		return err
	}
	defer C.dtl_value_free(result)
	return decodeJSON(result, target)
}

func decodeJSON(value *C.dtl_value, target any) error {
	text := C.dtl_to_json(value)
	defer C.dtl_value_free(text)
	if C.dtl_value_kind(text) != C.DTL_TEXT {
		return nil
	}
	decoder := json.NewDecoder(bytes.NewReader([]byte(decode(text).(string))))
	decoder.UseNumber()
	if err := decoder.Decode(target); err != nil {
		message := fmt.Sprintf("the result does not fit in %T: %v", target, err)
		return &Error{Code: ErrArgument, Message: message, cause: err}
	}
	return nil
}
