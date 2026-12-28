package dtl

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"net/netip"
	"reflect"
	"runtime"
	"testing"
	"time"
)

type label string
type hash []byte

// shouty can only write itself through a pointer.
type shouty struct{ Text string }

func (s *shouty) MarshalText() ([]byte, error) { return []byte(s.Text + "!"), nil }

type stubborn struct{}

func (stubborn) MarshalJSON() ([]byte, error) { return nil, errors.New("no") }

var zero = 0

var conversions = []struct{ in, out any }{
	{nil, nil},
	{Undefined, Undefined},
	{true, true},
	{7, json.Number("7")},
	{int64(math.MinInt64), json.Number("-9223372036854775808")},
	{uint64(math.MaxUint64), json.Number("18446744073709551615")},
	{0.1, json.Number("0.1")},
	{float32(0.1), json.Number("0.1")},
	{math.NaN(), Undefined},
	{math.Inf(1), Undefined},
	{json.Number("12345678901234567890.123456789"), json.Number("12345678901234567890.123456789")},
	{json.Number("x"), Undefined},
	{big.NewInt(12), json.Number("12")},
	{"héllo\x00", "héllo\x00"},
	{"", ""},
	{"bad \xff", "bad \uFFFD"},
	{label("a"), "a"},
	{[]byte{0, 255}, []byte{0, 255}},
	{[]byte{}, []byte{}},
	{hash{1}, []byte{1}},
	{[2]uint8{1, 2}, []any{json.Number("1"), json.Number("2")}},
	{[]string(nil), nil},
	{map[string]int(nil), nil},
	{(*int)(nil), nil},
	{&zero, json.Number("0")},
	{[]string{"a"}, []any{"a"}},
	{[]any{Undefined, nil, []any{}}, []any{Undefined, nil, []any{}}},
	{map[label]any{"k": []byte{1}, "u": Undefined}, map[string]any{"k": []byte{1}, "u": Undefined}},
	{map[int]string{3: "c"}, map[string]any{"3": "c"}},
	{struct {
		A int `json:"a"`
		b int
		C []byte `json:"c,omitempty"`
	}{A: 1}, map[string]any{"a": json.Number("1")}},
	{time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC), "2026-07-01T00:00:00Z"},
	{netip.MustParseAddr("10.0.0.1"), "10.0.0.1"},
	{&shouty{"hey"}, "hey!"},
	{[]shouty{{"hey"}}, []any{"hey!"}},
	{&struct{ S shouty }{shouty{"hey"}}, map[string]any{"S": "hey!"}},
	{json.RawMessage(`{"a":[1.50]}`), map[string]any{"a": []any{json.Number("1.5")}}},
}

func TestValuesComeBackAsTheyWent(t *testing.T) {
	engine := newEngine(t)
	for _, test := range conversions {
		value, err := NewValue(test.in)
		if err != nil || !reflect.DeepEqual(value.Go(), test.out) {
			t.Errorf("%#v becomes %#v %v", test.in, value.Go(), err)
		}
		if test.out == nil {
			test.out = Undefined // A path to null gives undefined.
		}
		gives(t, engine, test.in, "$.", test.out)
		gives(t, engine, HostControl(test.in), "$.", test.out)
		gives(t, engine, map[string]any{"at": []any{test.in, []any{1}}}, "$at.0", test.out)
		gives(t, engine, HostControl(map[string]any{"at": []any{test.in, []any{1}}}), "$at.0", test.out)
		gives(t, engine, []any{value}, "$.0", test.out)
	}
	gives(t, engine, nil, "/a\\/\"b/i", "/a/\"b/i")
}

// Everything that encoding/json can write means the same here.
func TestInputIsWhatEncodingJSONWouldWrite(t *testing.T) {
	engine := newEngine(t)
	for _, test := range conversions {
		text, err := json.Marshal(test.in)
		kind := fmt.Sprintf("%T", test.in)
		if err != nil || kind == "[]uint8" || kind == "dtl.hash" || kind == "map[dtl.label]interface {}" {
			continue // Bytes stay bytes here.
		}
		expected, _ := engine.Apply(background, json.RawMessage(text), "(: $. :)")
		if test.in == any(Undefined) {
			expected = Undefined
		}
		if test.out != any(nil) && reflect.TypeOf(test.out).Kind() == reflect.Slice {
			continue // This has undefined inside, which JSON does not have.
		}
		gives(t, engine, test.in, "$.", expected)
	}
}

func TestObjectsKeepSortedKeys(t *testing.T) {
	engine := newEngine(t)
	input := map[string]int{"c": 1, "a": 2, "b": 3}
	for range 20 {
		gives(t, engine, input, "join(keys($.) '')", "abc")
		gives(t, engine, HostControl(input), "join(keys($.) '')", "abc")
	}
}

func TestWhatIsNotDataIsAnError(t *testing.T) {
	loop := map[string]any{}
	loop["loop"] = loop
	deep := any(1)
	for range 499 {
		deep = []any{deep}
	}
	if _, err := NewValue(deep); err != nil {
		t.Error(err)
	}
	for _, test := range []struct {
		data any
		code Code
	}{
		{loop, ErrTooDeep},
		{[]any{[]any{deep}}, ErrTooDeep},
		{make(chan int), ErrArgument},
		{[]any{1, func() {}}, ErrArgument},
		{map[string]any{"a": stubborn{}}, ErrArgument},
	} {
		if _, err := NewValue(test.data); !errors.Is(err, test.code) {
			t.Errorf("%T: %v", test.data, err)
		}
	}
	engine := newEngine(t)
	fails(t, engine, HostControl(loop), "$.", ErrTooDeep)
	gives(t, engine, HostControl(loop), "typeof($loop.loop.loop)", "object")
}

func TestValuesAndUndefinedAreWrittenAsJSON(t *testing.T) {
	value, _ := NewValue(map[string]any{"b": 0.5, "a": []byte("hi")})
	text, err := json.Marshal([]any{value, Undefined})
	if err != nil || string(text) != `[{"a":"aGk=","b":0.5},null]` {
		t.Error(string(text), err)
	}
}

// What is no longer used is freed, and nothing is freed too soon.
func TestTheGarbageCollectorFreesValuesAndEngines(t *testing.T) {
	for i := range 200 {
		value, _ := NewValue([]any{i, "text"})
		engine := newEngine(t)
		_ = engine.Register("echo", KindAny, func(_ *Call, args []any) (any, error) { return args[0], nil })
		if i%20 == 0 {
			runtime.GC()
		}
		gives(t, engine, value, "echo($.1)", "text")
	}
	runtime.GC()
}
