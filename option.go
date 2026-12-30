package dtl

// #include "bridge.h"
import "C"

import (
	"fmt"
	"time"
)

// An Option changes how transforms run. Give it to [New] for every run, or to
// [Engine.Apply] for one.
type Option func(*choices)

type setting struct {
	number C.dtl_setting
	value  uint64
}

type choices struct {
	settings []setting
	name     string
	timezone string
	debug    func(label string, value any)
	warn     func(advice string)
	clock    func() time.Time
	random   func(buffer []byte)
	err      error
}

// choose puts options together. Later ones win.
func choose(options ...[]Option) (*choices, error) {
	chosen := &choices{}
	for _, list := range options {
		for _, option := range list {
			option(chosen)
		}
	}
	return chosen, chosen.err
}

func number(what C.dtl_setting, name string, value int64) Option {
	return func(chosen *choices) {
		if value < 0 {
			message := fmt.Sprintf("%s cannot be negative", name)
			chosen.err = &Error{Code: ErrArgument, Message: message}
		}
		chosen.settings = append(chosen.settings, setting{what, uint64(value)})
	}
}

// milliseconds rounds up, so that a very short limit does not become 0, which
// is no limit.
func milliseconds(limit time.Duration) int64 {
	whole := limit.Milliseconds()
	if limit > time.Duration(whole)*time.Millisecond {
		whole++
	}
	return whole
}

// WithTimeLimit limits how long a run can take. 0 is no limit, which is the
// default. A deadline in the context does the same.
func WithTimeLimit(limit time.Duration) Option {
	return number(C.DTL_TIME_LIMIT_MS, "a time limit", milliseconds(limit))
}

// WithRegexTimeLimit limits how long one regex match can take. The default is
// 100 milliseconds, and 0 is no limit.
func WithRegexTimeLimit(limit time.Duration) Option {
	return number(C.DTL_REGEX_TIME_LIMIT_MS, "a time limit", milliseconds(limit))
}

// WithMaxValueSize limits the size of any one value a transform makes, in bytes.
// The default is 50 million, and 0 is no limit.
func WithMaxValueSize(bytes int64) Option {
	return number(C.DTL_MAX_VALUE_SIZE, "a size", bytes)
}

// WithMaxTotalSize limits the size of all that a transform holds at once, in
// bytes. The default is 250 million, and 0 is no limit.
func WithMaxTotalSize(bytes int64) Option {
	return number(C.DTL_MAX_TOTAL_SIZE, "a size", bytes)
}

// WithDepth limits how many transforms can run inside each other. The default
// is 50.
func WithDepth(depth int) Option {
	return number(C.DTL_DEPTH, "a depth", int64(depth))
}

// WithHostCacheSize sets how much to remember of what a [Host] gives, in bytes.
// The default is 16 million, and 0 remembers nothing.
func WithHostCacheSize(bytes int64) Option {
	return number(C.DTL_HOST_CACHE_SIZE, "a size", bytes)
}

// WithTetchy makes missing paths and unsuitable types an error, which helps to
// find mistakes in a transform.
func WithTetchy(tetchy bool) Option {
	return func(chosen *choices) {
		value := setting{number: C.DTL_TETCHY}
		if tetchy {
			value.value = 1
		}
		chosen.settings = append(chosen.settings, value)
	}
}

// WithName starts at the named transform instead of at "out".
func WithName(name string) Option {
	return func(chosen *choices) { chosen.name = name }
}

// WithTimezone sets the time zone for dates that do not say, such as
// America/Denver. The default is the server's.
func WithTimezone(name string) Option {
	return func(chosen *choices) { chosen.timezone = name }
}

// WithDebug receives what a transform gives to debug(), which by default goes
// nowhere.
func WithDebug(debug func(label string, value any)) Option {
	return func(chosen *choices) { chosen.debug = debug }
}

// WithWarn receives advice about transforms from dtl-core.
// An engine gives each piece of advice once. By default it goes nowhere.
func WithWarn(warn func(advice string)) Option {
	return func(chosen *choices) { chosen.warn = warn }
}

// WithClock is what the transform sees as the time, instead of the system clock.
func WithClock(clock func() time.Time) Option {
	return func(chosen *choices) { chosen.clock = clock }
}

// WithRandom fills buffers with random bytes, instead of the system. This makes
// results that depend on chance repeatable, for tests.
func WithRandom(random func(buffer []byte)) Option {
	return func(chosen *choices) { chosen.random = random }
}
