package dtl

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

var background = context.Background()

func newEngine(t testing.TB, options ...Option) *Engine {
	t.Helper()
	engine, err := New(options...)
	if err != nil {
		t.Fatal(err)
	}
	return engine
}

// gives checks what an expression makes of some input.
func gives(t *testing.T, engine *Engine, input any, source string, expected any, options ...Option) {
	t.Helper()
	result, err := engine.Apply(background, input, "(: "+source+" :)", options...)
	if err != nil {
		t.Errorf("%s: %v", source, err)
	} else if !reflect.DeepEqual(result, expected) {
		t.Errorf("%s gives %#v, not %#v", source, result, expected)
	}
}

// fails checks that an expression is stopped by a kind of error.
func fails(t *testing.T, engine *Engine, input any, source string, code Code, options ...Option) error {
	t.Helper()
	result, err := engine.Apply(background, input, "(: "+source+" :)", options...)
	var ours *Error
	if !errors.Is(err, code) || !errors.As(err, &ours) || ours.Code != code {
		t.Errorf("%s gives %v and %v, not %v", source, result, err, code)
	}
	return err
}

func TestTransformsCanBeTextOrNamed(t *testing.T) {
	engine := newEngine(t)
	gives(t, engine, map[string]any{"price": 2.5}, "$price * 2", json.Number("5"))
	named := map[string]any{"out": "(: $. -> other :)", "other": map[string]any{"n": "(: $. + 1 :)"}}
	for _, options := range [][]Option{nil, {WithName("other")}} {
		result, err := engine.Apply(background, 5, named, options...)
		if err != nil || !reflect.DeepEqual(result, map[string]any{"n": json.Number("6")}) {
			t.Error(result, err)
		}
	}
	library, err := NewValue(named)
	if err != nil {
		t.Fatal(err)
	}
	var out struct{ N int }
	if err := engine.ApplyTo(background, &out, 5, library); err != nil || out.N != 6 {
		t.Error(out, err)
	}
}

func TestApplyToFillsATypeOfYourOwn(t *testing.T) {
	engine := newEngine(t)
	type line struct {
		Item  string `json:"item"`
		Total float64
	}
	input := []line{{"pen", 1.5}, {"cup", 4}}
	var lines []line
	source := `(: map($. '(: { ("item" uc($item.item)) ("Total" $item.Total * 2) } :)') :)`
	err := engine.ApplyTo(background, &lines, input, source)
	if err != nil || !reflect.DeepEqual(lines, []line{{"PEN", 3}, {"CUP", 8}}) {
		t.Error(lines, err)
	}
	// JSON text keeps the order of keys.
	var text json.RawMessage
	err = engine.ApplyTo(background, &text, json.RawMessage(`{"z":1,"a":0.10}`), "(: $. :)")
	if err != nil || string(text) != `{"z":1,"a":0.1}` {
		t.Error(string(text), err)
	}
	same := 7
	if err := engine.ApplyTo(background, &same, nil, "(: $missing :)"); err != nil || same != 7 {
		t.Error("undefined should leave the target alone", same, err)
	}
	err = engine.ApplyTo(background, &same, nil, "(: 'text' :)")
	var mismatch *json.UnmarshalTypeError
	if !errors.Is(err, ErrArgument) || !errors.As(err, &mismatch) {
		t.Error(err)
	}
}

func TestErrorsSayWhatKindTheyAre(t *testing.T) {
	engine := newEngine(t)
	fails(t, engine, nil, "1 +", ErrParse)
	fails(t, engine, nil, "nope()", ErrUnknownHelper)
	fails(t, engine, nil, "strftime('%H' 0)", ErrTimezone, WithTimezone("America/Dever"))
	fails(t, engine, func() {}, "1", ErrArgument)
	fails(t, engine, json.RawMessage("{"), "1", ErrJSON)
	if _, err := New(WithTimezone("America/Dever")); !errors.Is(err, ErrTimezone) {
		t.Error(err)
	}
	if _, err := New(WithTimeLimit(-time.Second)); !errors.Is(err, ErrArgument) {
		t.Error(err)
	}
	for code, description := range descriptions {
		if description == "" || code.Error() != "dtl: "+description {
			t.Error(int(code))
		}
	}
}

func TestOptionsAreForTheEngineOrOneRun(t *testing.T) {
	engine := newEngine(t, WithTetchy(true), WithTimezone("Asia/Kolkata"), WithMaxValueSize(1000))
	fails(t, engine, nil, "$a.b", ErrTetchy)
	gives(t, engine, nil, "$a.b", Undefined, WithTetchy(false))
	gives(t, engine, nil, "strftime('%H:%M' 0)", "05:30")
	gives(t, engine, nil, "strftime('%H:%M' 0)", "00:00", WithTimezone("UTC"))
	long := "length(repeat(2000 '' '(: $. & \"x\" :)'))"
	fails(t, engine, nil, long, ErrTooLarge)
	gives(t, engine, nil, long, json.Number("2000"), WithMaxValueSize(0))

	forever := "repeat(1000000000000 1 '(: $. + 1 :)')"
	fails(t, engine, nil, forever, ErrTimeLimit, WithTimeLimit(20*time.Millisecond))
	fails(t, engine, nil, forever, ErrTimeLimit, WithTimeLimit(time.Nanosecond))
	fails(t, engine, nil, "'"+strings.Repeat("a", 50)+"!' =~ /(a+)+$/", ErrRegexTimeLimit,
		WithRegexTimeLimit(5*time.Millisecond))
	fails(t, engine, nil, "$. -> 'out'", ErrTooDeep, WithDepth(3))
}

func TestTheHostProvidesTimeChanceAndDebugging(t *testing.T) {
	engine := newEngine(t)
	noon := func() time.Time { return time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC) }
	gives(t, engine, nil, "strftime('%F %H' now())", "2026-07-01 12", WithClock(noon), WithTimezone("UTC"))
	seven := json.Number("7")
	sevens := func(buffer []byte) {
		for i := range buffer {
			buffer[i] = 7
		}
	}
	gives(t, engine, nil, "random_bytes(3)", []any{seven, seven, seven}, WithRandom(sevens))
	var seen []any
	debug := func(label string, value any) { seen = append(seen, label, value) }
	gives(t, engine, nil, "debug('here' [1])", []any{json.Number("1")}, WithDebug(debug))
	if len(seen) != 2 || !reflect.DeepEqual(seen[1], []any{json.Number("1")}) {
		t.Error(seen)
	}
}

func TestOldNamesWorkAndGiveAWarning(t *testing.T) {
	var seen []string
	engine, err := New(WithWarn(func(advice string) { seen = append(seen, advice) }))
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		gives(t, engine, []any{"a"}, "map($. '(: $index & $item :)')", []any{"0a"})
	}
	if !reflect.DeepEqual(seen, []string{"$index is deprecated, use @index: (: $index & $item :)"}) {
		t.Error(seen)
	}
}

func TestTheContextStopsARun(t *testing.T) {
	engine := newEngine(t)
	forever := "(: repeat(1000000000000 1 '(: $. + 1 :)') :)"
	ctx, cancel := context.WithTimeout(background, 30*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := engine.Apply(ctx, nil, forever)
	if !errors.Is(err, ErrStopped) || !errors.Is(err, context.DeadlineExceeded) {
		t.Error(err)
	}
	if took := time.Since(start); took > 2*time.Second {
		t.Error("stopping took", took)
	}
	reason := errors.New("the user left")
	left, leave := context.WithCancelCause(background)
	leave(reason)
	if _, err := engine.Apply(left, nil, "(: 1 :)"); !errors.Is(err, reason) {
		t.Error(err)
	}
	// Cancelling at any moment, also just as a run ends, is safe.
	for i := range 300 {
		ctx, cancel := context.WithCancel(background)
		go func() {
			time.Sleep(time.Duration(i) * 200 * time.Nanosecond)
			cancel()
		}()
		_, err := engine.Apply(ctx, nil, "(: repeat(50 1 '(: $. + 1 :)') :)")
		if err != nil && !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	}
}

func TestManyGoroutinesCanShareAnEngine(t *testing.T) {
	engine := newEngine(t)
	twice := func(call *Call, args []any) (any, error) { return call.Transform(args[0], args[1]) }
	if err := engine.Register("via", KindAny, twice); err != nil {
		t.Fatal(err)
	}
	var group sync.WaitGroup
	for i := range 16 {
		group.Add(1)
		go func() {
			defer group.Done()
			for n := range 200 {
				number, _ := json.Marshal(i + n + 1)
				gives(t, engine, map[string]any{"n": i + n}, "via($n '(: $. + 1 :)')", json.Number(number))
			}
		}()
	}
	group.Wait()
}

func TestValidateReportsEveryProblem(t *testing.T) {
	engine := newEngine(t)
	report, err := engine.Validate(map[string]any{"out": "(: 1 + :)", "b": []any{"(: nope(uc($a)) :)"}})
	if err != nil {
		t.Fatal(err)
	}
	expected := Report{
		Errors:   []Problem{{"$.out", " 1 + ", "unexpected end of expression", 1, 6}},
		Warnings: []Problem{{"$.b[0]", " nope(uc($a)) ", "unknown helper nope()", 0, 0}},
		Helpers:  []string{"nope", "uc"},
	}
	if !reflect.DeepEqual(report, expected) {
		t.Errorf("%+v", report)
	}
}

// They are updated together, so a difference means that one was forgotten.
func TestTheHeaderAndTheLibraryAreTheSameVersion(t *testing.T) {
	if headerVersion != Version() {
		t.Errorf("dtl.h is %s and the library is %s", headerVersion, Version())
	}
}
