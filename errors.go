package dtl

// #include "bridge.h"
import "C"

// A Code says what kind of problem an [Error] is. Use it with errors.Is:
//
//	if errors.Is(err, dtl.ErrParse) { ... }
type Code int

const (
	ErrArgument       Code = C.DTL_ERROR_ARGUMENT         // this package was used wrongly
	ErrInternal       Code = C.DTL_ERROR_INTERNAL         // a bug in DTL
	ErrJSON           Code = C.DTL_ERROR_JSON             // malformed JSON
	ErrParse          Code = C.DTL_ERROR_PARSE            // a malformed expression
	ErrRegex          Code = C.DTL_ERROR_REGEX            // a malformed regex
	ErrUnknownHelper  Code = C.DTL_ERROR_UNKNOWN_HELPER   // a helper that does not exist
	ErrHelper         Code = C.DTL_ERROR_HELPER           // a helper of yours failed
	ErrTimezone       Code = C.DTL_ERROR_TIMEZONE         // WithTimezone has an unknown name
	ErrHost           Code = C.DTL_ERROR_HOST             // the Host could not read something
	ErrTimeLimit      Code = C.DTL_ERROR_TIME_LIMIT       // the run took too long
	ErrRegexTimeLimit Code = C.DTL_ERROR_REGEX_TIME_LIMIT // a regex match took too long
	ErrRegexFailed    Code = C.DTL_ERROR_REGEX_FAILED     // PCRE2 gave up
	ErrTooDeep        Code = C.DTL_ERROR_TOO_DEEP         // too much nesting
	ErrTooLarge       Code = C.DTL_ERROR_TOO_LARGE        // too much data
	ErrStopped        Code = C.DTL_ERROR_STOPPED          // the context was done
	ErrTetchy         Code = C.DTL_ERROR_TETCHY           // tetchy mode refused something
)

var descriptions = map[Code]string{
	ErrArgument:       "wrong use of the dtl package",
	ErrInternal:       "a bug in DTL",
	ErrJSON:           "malformed JSON",
	ErrParse:          "malformed expression",
	ErrRegex:          "malformed regex",
	ErrUnknownHelper:  "unknown helper",
	ErrHelper:         "a helper failed",
	ErrTimezone:       "unknown time zone",
	ErrHost:           "the input could not be read",
	ErrTimeLimit:      "time limit reached",
	ErrRegexTimeLimit: "regex time limit reached",
	ErrRegexFailed:    "the regex failed",
	ErrTooDeep:        "nested too deep",
	ErrTooLarge:       "too large",
	ErrStopped:        "stopped",
	ErrTetchy:         "refused by tetchy mode",
}

func (code Code) Error() string { return "dtl: " + descriptions[code] }

// An Error is why a transform did not give a result.
type Error struct {
	Code    Code
	Message string
	cause   error
}

func (err *Error) Error() string { return "dtl: " + err.Message }

// Unwrap lets errors.Is and errors.As find the Code, and the error behind this
// one: what a helper or Host returned, or why the context is done.
func (err *Error) Unwrap() []error {
	if err.cause == nil {
		return []error{err.Code}
	}
	return []error{err.Code, err.cause}
}

// takeError copies an error from the core, and frees it.
func takeError(failure *C.dtl_error) *Error {
	defer C.dtl_error_free(failure)
	var length C.size_t
	message := C.dtl_error_message(failure, &length)
	return &Error{
		Code:    Code(C.dtl_error_get_code(failure)),
		Message: C.GoStringN(message, C.int(length)),
	}
}
