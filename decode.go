package dtl

// #include "bridge.h"
import "C"

import (
	"encoding/json"
	"unsafe"
)

// decode copies a value from the core, which stays with the caller.
func decode(value *C.dtl_value) any {
	var view C.dtl_view
	C.bridge_look(value, &view)
	defer C.bridge_clear(&view)
	return copyView(&view)
}

func copyView(view *C.dtl_view) any {
	switch view.kind {
	case C.DTL_NULL:
		return nil
	case C.DTL_BOOLEAN:
		return bool(view.boolean)
	case C.DTL_NUMBER:
		return json.Number(copyText(view.text, view.length))
	case C.DTL_TEXT:
		return copyText(view.text, view.length)
	case C.DTL_REGEX:
		return copyRegex(view)
	case C.DTL_BYTES:
		return append([]byte{}, unsafe.Slice((*byte)(unsafe.Pointer(view.text)), int(view.length))...)
	case C.DTL_ARRAY:
		return copyList(view.value, int(view.length))
	case C.DTL_OBJECT:
		return copyObject(view.value, int(view.length))
	}
	return Undefined
}

// copyRegex gives a regex as it is written: /pattern/flags.
func copyRegex(view *C.dtl_view) any {
	var text string
	if err := json.Unmarshal([]byte(copyText(view.text, view.length)), &text); err != nil {
		return Undefined
	}
	return text
}

func copyText(start *C.char, length C.size_t) string {
	return string(unsafe.Slice((*byte)(unsafe.Pointer(start)), int(length)))
}

func copyList(list *C.dtl_value, length int) []any {
	items := make([]any, length)
	var view C.dtl_view
	defer C.bridge_clear(&view)
	for i := range items {
		C.bridge_item(list, C.size_t(i), &view)
		items[i] = copyView(&view)
	}
	return items
}

func copyObject(object *C.dtl_value, length int) map[string]any {
	fields := make(map[string]any, length)
	var view C.dtl_view
	defer C.bridge_clear(&view)
	for i := range length {
		C.bridge_field(object, C.size_t(i), &view)
		fields[copyText(view.key_text, view.key_length)] = copyView(&view)
	}
	return fields
}
