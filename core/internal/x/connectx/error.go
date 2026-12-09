package connectx

import (
	"fmt"
	"maps"

	"connectrpc.com/connect/v2"
)

// Error is an RPC failure with a client-facing Reason and log-only Debug and Cause. The With*
// methods return a modified copy, so shared values like the constructors' results stay safe.
type Error struct {
	Code    connect.Code
	ID      string
	Reason  string
	Debug   string
	Details map[string]string
	Cause   error
}

func BadRequest() *Error      { return newError(connect.CodeInvalidArgument) }
func Unauthorized() *Error    { return newError(connect.CodeUnauthenticated) }
func Forbidden() *Error       { return newError(connect.CodePermissionDenied) }
func NotFound() *Error        { return newError(connect.CodeNotFound) }
func Conflict() *Error        { return newError(connect.CodeFailedPrecondition) }
func InternalFailure() *Error { return newError(connect.CodeInternal) }

func (e *Error) Error() string {
	if e.Reason != "" {
		return e.Reason
	}
	return e.Code.String()
}

func (e *Error) Unwrap() error { return e.Cause }

func (e *Error) WithID(id string) *Error {
	c := *e
	c.ID = id
	return &c
}

func (e *Error) WithReason(reason string) *Error {
	c := *e
	c.Reason = reason
	return &c
}

func (e *Error) WithReasonf(format string, args ...any) *Error {
	return e.WithReason(fmt.Sprintf(format, args...))
}

func (e *Error) WithDebug(debug string) *Error {
	c := *e
	c.Debug = debug
	return &c
}

func (e *Error) WithCause(cause error) *Error {
	c := *e
	c.Cause = cause
	return &c
}

func (e *Error) WithDetail(field, description string) *Error {
	c := *e
	c.Details = make(map[string]string, len(e.Details)+1)
	maps.Copy(c.Details, e.Details)
	c.Details[field] = description
	return &c
}

func newError(code connect.Code) *Error {
	return &Error{Code: code, ID: "", Reason: "", Debug: "", Details: nil, Cause: nil}
}
