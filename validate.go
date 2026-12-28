package dtl

// #include "bridge.h"
import "C"

import (
	"encoding/json"
	"runtime"
)

// A Report is what [Engine.Validate] finds.
type Report struct {
	// Errors make the transform invalid: malformed expressions and regexes.
	Errors []Problem
	// Warnings may matter when it runs, such as a helper this engine lacks.
	Warnings []Problem
	// Helpers are the names of all the helpers the transform calls.
	Helpers []string
}

// A Problem is one entry in a [Report].
type Problem struct {
	Path       string // where the expression is, such as $.out.total
	Expression string
	Message    string
	Line       int // in the expression, from 1; 0 if this is about all of it
	Column     int // from 1, or 0
}

// UnmarshalJSON reads what the core writes.
func (problem *Problem) UnmarshalJSON(text []byte) error {
	var raw struct {
		Path, Expression string
		Problem          json.RawMessage
	}
	if err := json.Unmarshal(text, &raw); err != nil {
		return err
	}
	*problem = Problem{Path: raw.Path, Expression: raw.Expression}
	if json.Unmarshal(raw.Problem, &problem.Message) == nil {
		return nil
	}
	var detail struct {
		Message      string
		Line, Column int
	}
	err := json.Unmarshal(raw.Problem, &detail)
	problem.Message, problem.Line, problem.Column = detail.Message, detail.Line, detail.Column
	return err
}

// Validate checks a transform without running it. The error is only for a
// transform that is not data; what is wrong with it is in the report.
func (engine *Engine) Validate(transform any) (Report, error) {
	defer runtime.KeepAlive(engine)
	engine.use()
	var report Report
	data, err := encode(transform)
	if err != nil {
		return report, err
	}
	defer C.dtl_value_free(data)
	found := C.dtl_validate(engine.core, data)
	if found == nil {
		return report, &Error{Code: ErrInternal, Message: "the transform could not be checked"}
	}
	defer C.dtl_value_free(found)
	return report, decodeJSON(found, &report)
}
