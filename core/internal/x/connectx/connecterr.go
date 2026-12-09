package connectx

import (
	"context"
	"log/slog"
	"sync"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connectproto"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
)

type logAttrsCtxKey struct{}

// addLogAttrs is a no-op when ctx did not pass through [ConnectLogger].
func addLogAttrs(ctx context.Context, attrs ...slog.Attr) {
	m, ok := ctx.Value(logAttrsCtxKey{}).(*sync.Map)
	if !ok {
		return
	}
	for _, a := range attrs {
		m.Store(a.Key, a.Value)
	}
}

// ConnectError records err on the request log line and converts it into a Connect error
// carrying its reason and field details.
func ConnectError(ctx context.Context, err *Error) error {
	args := []any{
		slog.String("id", err.ID),
		slog.String("reason", err.Reason),
		slog.String("code", err.Code.String()),
	}
	if err.Debug != "" {
		args = append(args, slog.String("debug", err.Debug))
	}
	if len(err.Details) > 0 {
		args = append(args, slog.Any("details", err.Details))
	}
	addLogAttrs(ctx, slog.Group("error", args...))

	cerr := connect.NewError(err.Code, err.Error()).WithCause(err)

	info := &errdetails.ErrorInfo{Reason: err.Reason, Domain: "", Metadata: nil}
	if d, dErr := connectproto.NewErrorDetail(info); dErr == nil {
		cerr = cerr.WithDetail(d)
	}

	if len(err.Details) > 0 {
		var badReq errdetails.BadRequest
		for field, desc := range err.Details {
			badReq.FieldViolations = append(badReq.FieldViolations, &errdetails.BadRequest_FieldViolation{
				Field:            field,
				Description:      desc,
				Reason:           "",
				LocalizedMessage: nil,
			})
		}
		if d, dErr := connectproto.NewErrorDetail(&badReq); dErr == nil {
			cerr = cerr.WithDetail(d)
		}
	}

	return cerr
}
