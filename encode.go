package dtl

// #include "bridge.h"
import "C"

import (
	"encoding"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
	"unsafe"
)

// The core accepts this many levels of data. Data that contains itself has more.
const maxDepth = 500

var errTooDeep = &Error{Code: ErrTooDeep, Message: "data is nested more than 500 levels deep"}

// chars points C at the contents of a string, for one call.
func chars(text string) *C.char {
	return (*C.char)(unsafe.Pointer(unsafe.StringData(text)))
}

// encode copies data to the core. The caller frees the result.
func encode(data any) (*C.dtl_value, error) { return encodeAt(data, 0) }

func encodeAt(data any, depth int) (*C.dtl_value, error) {
	if depth > maxDepth {
		return nil, errTooDeep
	}
	switch data := data.(type) {
	case nil:
		return C.dtl_null(), nil
	case undefined:
		return C.dtl_undefined(), nil
	case string:
		return encodeText(data), nil
	case json.Number:
		return C.dtl_number_from_text(chars(string(data)), C.size_t(len(data))), nil
	case []byte:
		if data == nil {
			return C.dtl_null(), nil
		}
		start := (*C.uint8_t)(unsafe.SliceData(data))
		return C.dtl_bytes(start, C.size_t(len(data))), nil
	case json.RawMessage:
		return encodeJSON(data)
	case *Value:
		if data == nil {
			return C.dtl_null(), nil
		}
		return data.copy(), nil
	case json.Marshaler, encoding.TextMarshaler:
		return encodeOther(data)
	}
	return encodeReflected(reflect.ValueOf(data), depth)
}

func encodeText(text string) *C.dtl_value {
	if !utf8.ValidString(text) {
		text = strings.ToValidUTF8(text, "\uFFFD")
	}
	return C.dtl_text(chars(text), C.size_t(len(text)))
}

func encodeReflected(data reflect.Value, depth int) (*C.dtl_value, error) {
	switch data.Kind() {
	case reflect.Bool:
		return C.dtl_boolean(C.bool(data.Bool())), nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return C.dtl_number_from_int(C.int64_t(data.Int())), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		if number := data.Uint(); number > math.MaxInt64 {
			text := strconv.FormatUint(number, 10)
			return C.dtl_number_from_text(chars(text), C.size_t(len(text))), nil
		}
		return C.dtl_number_from_int(C.int64_t(data.Uint())), nil
	case reflect.Float32:
		// 0.1 as a float32 means 0.1, and not the 0.10000000149 it is nearest to.
		text := strconv.FormatFloat(data.Float(), 'g', -1, 32)
		return C.dtl_number_from_text(chars(text), C.size_t(len(text))), nil
	case reflect.Float64:
		return C.dtl_number_from_double(C.double(data.Float())), nil
	case reflect.String:
		return encodeText(data.String()), nil
	case reflect.Pointer:
		if data.IsNil() {
			return C.dtl_null(), nil
		}
		if data.Elem().Kind() == reflect.Struct {
			return encodeOther(data.Interface())
		}
		return encodeAt(boxed(data.Elem()), depth+1)
	case reflect.Slice, reflect.Array:
		return encodeList(data, depth)
	case reflect.Map:
		if hasTextKeys(data.Type()) {
			return encodeMap(data, depth)
		}
	}
	return encodeOther(data.Interface())
}

// encodeOther leaves structs and other types to encoding/json.
func encodeOther(data any) (*C.dtl_value, error) {
	text, err := json.Marshal(data)
	if err != nil {
		message := fmt.Sprintf("%T is not data: %v", data, err)
		return nil, &Error{Code: ErrArgument, Message: message, cause: err}
	}
	return encodeJSON(text)
}

func encodeJSON(text []byte) (*C.dtl_value, error) {
	var failure *C.dtl_error
	start := (*C.char)(unsafe.Pointer(unsafe.SliceData(text)))
	value := C.dtl_from_json(start, C.size_t(len(text)), &failure)
	if value == nil {
		return nil, takeError(failure)
	}
	return value, nil
}

var (
	jsonMarshaler = reflect.TypeFor[json.Marshaler]()
	textMarshaler = reflect.TypeFor[encoding.TextMarshaler]()
)

// writesItself tells whether encoding/json would leave writing to the type.
func writesItself(kind reflect.Type) bool {
	return kind.Implements(jsonMarshaler) || kind.Implements(textMarshaler)
}

// boxed gives a value as an interface. If only a pointer to it can write itself,
// this gives the pointer, as encoding/json does.
func boxed(data reflect.Value) any {
	if data.CanAddr() && !writesItself(data.Type()) && writesItself(reflect.PointerTo(data.Type())) {
		return data.Addr().Interface()
	}
	return data.Interface()
}

func encodeList(data reflect.Value, depth int) (*C.dtl_value, error) {
	if data.Kind() == reflect.Slice && data.IsNil() {
		return C.dtl_null(), nil
	}
	if data.Kind() == reflect.Slice && data.Type().Elem().Kind() == reflect.Uint8 {
		return encodeAt(data.Bytes(), depth)
	}
	list := C.dtl_array()
	for i := range data.Len() {
		item, err := encodeAt(boxed(data.Index(i)), depth+1)
		if err == nil && !bool(C.dtl_array_push(list, item)) {
			err = errTooDeep
		}
		if err != nil {
			C.dtl_value_free(list)
			return nil, err
		}
	}
	return list, nil
}

func hasTextKeys(kind reflect.Type) bool {
	return kind.Key().Kind() == reflect.String && !kind.Key().Implements(textMarshaler)
}

func encodeMap(data reflect.Value, depth int) (*C.dtl_value, error) {
	if data.IsNil() {
		return C.dtl_null(), nil
	}
	keys := data.MapKeys()
	sort.Slice(keys, func(i, j int) bool { return keys[i].String() < keys[j].String() })
	object := C.dtl_object()
	for _, key := range keys {
		name := strings.ToValidUTF8(key.String(), "\uFFFD")
		field, err := encodeAt(data.MapIndex(key).Interface(), depth+1)
		if err == nil && !bool(C.dtl_object_set(object, chars(name), C.size_t(len(name)), field)) {
			err = errTooDeep
		}
		if err != nil {
			C.dtl_value_free(object)
			return nil, err
		}
	}
	return object, nil
}
