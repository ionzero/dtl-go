package dtl

// These functions are called by bridge.c, while a transform runs.

// #include "bridge.h"
import "C"

import (
	"runtime/cgo"
	"unsafe"
)

func runOf(handle C.uintptr_t) *run { return cgo.Handle(handle).Value().(*run) }

//export goHelper
func goHelper(handle, runHandle C.uintptr_t, core *C.dtl_call, args **C.dtl_value, count C.size_t) (result *C.dtl_value) {
	run := runOf(runHandle)
	run.guard(func() {
		call := &Call{run: run, core: core}
		defer func() { call.core = nil }()
		values := make([]any, count)
		for i, arg := range unsafe.Slice(args, int(count)) {
			values[i] = decode(arg)
		}
		answer, err := cgo.Handle(handle).Value().(Helper)(call, values)
		if err == nil {
			result, err = encode(answer)
		}
		// If a transform failed, the core already has the error.
		if err != nil && !call.failed {
			run.cause = err
			message := err.Error()
			C.dtl_call_fail(core, chars(message), C.size_t(len(message)))
		}
	})
	return result
}

//export goFree
func goFree(handle C.uintptr_t) { cgo.Handle(handle).Delete() }

//export goDebug
func goDebug(handle C.uintptr_t, label *C.char, length C.size_t, value *C.dtl_value) {
	run := runOf(handle)
	run.guard(func() { run.debug(copyText(label, length), decode(value)) })
}

//export goWarn
func goWarn(handle C.uintptr_t, advice *C.char, length C.size_t) {
	run := runOf(handle)
	run.guard(func() { run.warn(copyText(advice, length)) })
}

//export goClock
func goClock(handle C.uintptr_t) (now C.int64_t) {
	run := runOf(handle)
	run.guard(func() { now = C.int64_t(run.clock().UnixMilli()) })
	return now
}

//export goRandom
func goRandom(handle C.uintptr_t, buffer *C.uint8_t, length C.size_t) {
	run := runOf(handle)
	run.guard(func() { run.random(unsafe.Slice((*byte)(buffer), int(length))) })
}

//export goRead
func goRead(handle C.uintptr_t, question *C.dtl_read, path *C.dtl_step, count C.size_t) (result *C.dtl_value) {
	run := runOf(handle)
	run.guard(func() {
		answer, err := run.host.Read(copyPath(path, count))
		switch answer := answer.(type) {
		case arrayInHost:
			C.dtl_read_array(question, C.size_t(answer))
		case objectInHost:
			C.dtl_read_object(question)
		default:
			if err == nil {
				result, err = encode(answer)
			}
		}
		run.report(question, err)
	})
	return result
}

//export goKeys
func goKeys(handle C.uintptr_t, question *C.dtl_read, path *C.dtl_step, count C.size_t) (result *C.dtl_value) {
	run := runOf(handle)
	run.guard(func() {
		keys, err := run.host.Keys(copyPath(path, count))
		if err == nil {
			// No keys is an empty list, and not null.
			result, err = encode(append([]string{}, keys...))
		}
		run.report(question, err)
	})
	return result
}

func (run *run) report(question *C.dtl_read, err error) {
	if err != nil {
		run.cause = err
		message := err.Error()
		C.dtl_read_fail(question, chars(message), C.size_t(len(message)))
	}
}

func copyPath(path *C.dtl_step, count C.size_t) []any {
	steps := make([]any, count)
	for i, step := range unsafe.Slice(path, int(count)) {
		if step.key == nil {
			steps[i] = int(step.index)
		} else {
			steps[i] = copyText(step.key, step.key_length)
		}
	}
	return steps
}
