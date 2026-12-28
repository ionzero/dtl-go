package dtl

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
)

type userKey struct{}

var errDatabase = errors.New("the database is down")

func register(t *testing.T, engine *Engine, name string, kind Kind, helper Helper) {
	t.Helper()
	if err := engine.Register(name, kind, helper); err != nil {
		t.Fatal(err)
	}
}

func TestHelpersAreChosenByTheirFirstArgument(t *testing.T) {
	engine := newEngine(t)
	says := func(answer any) Helper {
		return func(_ *Call, args []any) (any, error) { return []any{answer, len(args)}, nil }
	}
	register(t, engine, "kind", KindText, says("text"))
	register(t, engine, "kind", KindAny, says("other"))
	register(t, engine, "length", KindNumber, says("mine"))
	gives(t, engine, nil, "kind('a' 1)", []any{"text", json.Number("2")})
	gives(t, engine, nil, "kind($a)", []any{"other", json.Number("1")})
	gives(t, engine, nil, "length(5)", []any{"mine", json.Number("1")})
	gives(t, engine, nil, "length('four')", json.Number("4"))

	err := engine.Register("late", KindAny, says("late"))
	if !errors.Is(err, ErrArgument) {
		t.Error("registering after the first use gives", err)
	}
	other := newEngine(t)
	for _, err := range []error{
		other.Register("", KindAny, says("")),
		other.Register("x", 77, says("")),
		other.Register("x", KindAny, nil),
	} {
		if !errors.Is(err, ErrArgument) {
			t.Error(err)
		}
	}
}

func TestHelpersSeeTheContextAndCanRunTransforms(t *testing.T) {
	engine := newEngine(t)
	register(t, engine, "user", KindAny, func(call *Call, _ []any) (any, error) {
		return call.Context().Value(userKey{}), nil
	})
	register(t, engine, "twice", KindAny, func(call *Call, args []any) (any, error) {
		once, err := call.Transform(args[0], args[1])
		if err != nil {
			return nil, err
		}
		return call.Transform(once, args[1])
	})
	register(t, engine, "nested", KindAny, func(call *Call, args []any) (any, error) {
		return engine.Apply(call.Context(), args[0], "(: user() & twice($. '(: $. * 2 :)') :)")
	})
	ctx := context.WithValue(background, userKey{}, "jay")
	result, err := engine.Apply(ctx, 5, "(: [user() nested(3)] :)")
	if text, _ := json.Marshal(result); err != nil || string(text) != `["jay","jay12"]` {
		t.Error(string(text), err)
	}
	fails(t, engine, 5, "twice(1 '(: nope() :)')", ErrUnknownHelper)
	recursive := map[string]string{"out": "(: twice($. 'out') :)"}
	if _, err := engine.Apply(background, 1, recursive); !errors.Is(err, ErrTooDeep) {
		t.Error(err)
	}
}

func TestWhatAHelperReturnsIsReported(t *testing.T) {
	engine := newEngine(t)
	register(t, engine, "query", KindAny, func(*Call, []any) (any, error) { return nil, errDatabase })
	register(t, engine, "none", KindAny, func(*Call, []any) (any, error) { return Undefined, nil })
	register(t, engine, "odd", KindAny, func(*Call, []any) (any, error) { return make(chan int), nil })
	var kept *Call
	register(t, engine, "keep", KindAny, func(call *Call, _ []any) (any, error) {
		kept = call
		return nil, nil
	})
	err := fails(t, engine, nil, "[1 query()]", ErrHelper)
	if !errors.Is(err, errDatabase) || err.Error() != "dtl: helper query() failed: the database is down" {
		t.Error(err)
	}
	gives(t, engine, nil, "none() || 'else'", "else")
	fails(t, engine, nil, "odd()", ErrHelper)
	gives(t, engine, nil, "keep()", nil)
	if _, err := kept.Transform(1, "(: 1 :)"); !errors.Is(err, ErrArgument) {
		t.Error(err)
	}
}

func TestAPanicGoesThroughToTheCallerOfApply(t *testing.T) {
	engine := newEngine(t)
	register(t, engine, "crash", KindAny, func(*Call, []any) (any, error) { panic("oh no") })
	crash := func(input any, source string, options ...Option) (problem any) {
		defer func() { problem = recover() }()
		_, _ = engine.Apply(background, input, source, options...)
		return nil
	}
	debug := func(string, any) { panic("oh no") }
	for _, problem := range []any{
		crash(nil, "(: [crash() crash() 1] :)"),
		crash(nil, "(: debug(1) :)", WithDebug(debug)),
		crash(badHost{}, "(: $a :)"),
	} {
		if problem != "oh no" {
			t.Error("the caller sees", problem)
		}
	}
	gives(t, engine, nil, "1 + 1", json.Number("2"))
}

type badHost struct{}

func (badHost) Read([]any) (any, error)      { panic("oh no") }
func (badHost) Keys([]any) ([]string, error) { panic("oh no") }
