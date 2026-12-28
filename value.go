package dtl

// #include "bridge.h"
import "C"

import "runtime"

type undefined int

// Undefined is what DTL gives for data that is not there. It differs from nil,
// which is DTL's null. encoding/json writes it as null.
const Undefined undefined = 0

func (undefined) String() string               { return "undefined" }
func (undefined) MarshalJSON() ([]byte, error) { return []byte("null"), nil }

// A Kind is a type of data in DTL.
type Kind int

const (
	KindUndefined Kind = C.DTL_UNDEFINED
	KindNull      Kind = C.DTL_NULL
	KindBoolean   Kind = C.DTL_BOOLEAN
	KindNumber    Kind = C.DTL_NUMBER
	KindText      Kind = C.DTL_TEXT
	KindBytes     Kind = C.DTL_BYTES
	KindArray     Kind = C.DTL_ARRAY
	KindObject    Kind = C.DTL_OBJECT
	KindRegex     Kind = C.DTL_REGEX
	KindAny       Kind = C.DTL_ANY // only for Engine.Register
)

// A Value is data that has already been given to DTL. Use one for a library of
// transforms, or for input that many transforms use, so that it is only copied
// once. It can be used anywhere that data can, by many goroutines at once, and
// it never changes.
type Value struct {
	core *C.dtl_value
}

// NewValue copies data. It fails if encoding/json cannot write it.
func NewValue(data any) (*Value, error) {
	core, err := encode(data)
	if err != nil {
		return nil, err
	}
	value := &Value{core}
	runtime.AddCleanup(value, func(core *C.dtl_value) { C.dtl_value_free(core) }, core)
	return value, nil
}

// Go copies the data out again, as the types that Apply returns.
func (value *Value) Go() any {
	defer runtime.KeepAlive(value)
	return decode(value.core)
}

// MarshalJSON writes the data as JSON.
func (value *Value) MarshalJSON() ([]byte, error) {
	defer runtime.KeepAlive(value)
	text := C.dtl_to_json(value.core)
	defer C.dtl_value_free(text)
	if json, ok := decode(text).(string); ok {
		return []byte(json), nil
	}
	return []byte("null"), nil
}

// copy gives another reference to the same data, which the caller frees.
func (value *Value) copy() *C.dtl_value {
	defer runtime.KeepAlive(value)
	return C.dtl_value_copy(value.core)
}
