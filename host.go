package dtl

import (
	"fmt"
	"reflect"
	"sort"
)

// A Host keeps the input, and is asked for each part when a transform needs it.
// Use it for large data of which little is used. Give it to Apply as the input.
//
// A path has a string for each key and an int for each position. An empty path
// is the whole input. The data must not change during the run. It can be asked
// for the same part more than once.
type Host interface {
	// Read returns what is at a path:
	//   - data, or Undefined if there is nothing there
	//   - ArrayInHost or ObjectInHost, to be asked about what is inside later
	//
	// To return a whole small record is faster than being asked for its fields.
	// An error stops the transform.
	Read(path []any) (any, error)
	// Keys returns the keys of an object that was left in the host, in order.
	Keys(path []any) ([]string, error)
}

type arrayInHost int
type objectInHost struct{}

// ArrayInHost is for [Host.Read] to say that there is an array of this length.
func ArrayInHost(length int) any { return arrayInHost(max(length, 0)) }

// ObjectInHost is for [Host.Read] to say that there is an object.
func ObjectInHost() any { return objectInHost{} }

// The most fields or items that isRecord() accepts.
const maxRecord = 32

// HostControl leaves maps and slices where they are, and copies only the parts
// that a transform uses. Structs are copied whole. The data must not change
// during the run.
func HostControl(data any) Host { return inPlace{reflect.ValueOf(&data).Elem()} }

type inPlace struct{ data reflect.Value }

func (host inPlace) Read(path []any) (any, error) {
	found := host.find(path)
	switch {
	case !found.IsValid():
		return Undefined, nil
	case !isOpen(found) || isRecord(found):
		return boxed(found), nil
	case found.Kind() == reflect.Map:
		return ObjectInHost(), nil
	}
	return ArrayInHost(found.Len()), nil
}

func (host inPlace) Keys(path []any) ([]string, error) {
	found := host.find(path)
	if !isOpen(found) || found.Kind() != reflect.Map {
		return nil, fmt.Errorf("there is no object at %v", path)
	}
	keys := make([]string, 0, found.Len())
	for _, key := range found.MapKeys() {
		keys = append(keys, key.String())
	}
	sort.Strings(keys)
	return keys, nil
}

// find follows a path. It gives the zero Value if there is nothing.
func (host inPlace) find(path []any) reflect.Value {
	at := inside(host.data)
	for _, step := range path {
		if !isOpen(at) {
			return reflect.Value{}
		}
		switch step := step.(type) {
		case string:
			if at.Kind() != reflect.Map {
				return reflect.Value{}
			}
			at = at.MapIndex(reflect.ValueOf(step).Convert(at.Type().Key()))
		case int:
			if at.Kind() == reflect.Map || step >= at.Len() {
				return reflect.Value{}
			}
			at = at.Index(step)
		}
		at = inside(at)
	}
	return at
}

// inside gives what an interface or a pointer holds, unless it writes itself.
func inside(data reflect.Value) reflect.Value {
	for data.Kind() == reflect.Interface || data.Kind() == reflect.Pointer {
		isStruct := data.Kind() == reflect.Pointer && data.Type().Elem().Kind() == reflect.Struct
		if data.IsNil() || isStruct || data.Kind() == reflect.Pointer && writesItself(data.Type()) {
			break
		}
		data = data.Elem()
	}
	return data
}

// isOpen tells whether this can be read in parts. That is only so if encode()
// would write it as an ordinary array or object.
func isOpen(data reflect.Value) bool {
	switch data.Kind() {
	case reflect.Map:
		return !data.IsNil() && hasTextKeys(data.Type()) && !writesItself(data.Type())
	case reflect.Slice:
		isBytes := data.Type().Elem().Kind() == reflect.Uint8
		return !data.IsNil() && !isBytes && !writesItself(data.Type())
	case reflect.Array:
		return !writesItself(data.Type())
	}
	return false
}

// isRecord tells whether this is small, and has nothing else inside. It is
// faster to copy that whole than to be asked for each field.
func isRecord(data reflect.Value) bool {
	if data.Len() > maxRecord {
		return false
	}
	if data.Kind() == reflect.Map {
		for fields := data.MapRange(); fields.Next(); {
			if isOpen(inside(fields.Value())) {
				return false
			}
		}
		return true
	}
	for i := range data.Len() {
		if isOpen(inside(data.Index(i))) {
			return false
		}
	}
	return true
}
