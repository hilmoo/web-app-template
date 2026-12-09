package connectx

import (
	"context"
	"log/slog"
	"sync"

	"connectrpc.com/connect"
	"github.com/ory/herodot"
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
func ConnectError(ctx context.Context, err *herodot.DefaultError) error {
	args := []any{
		slog.String("id", err.IDField),
		slog.String("reason", err.ReasonField),
		slog.Int("code", err.CodeField),
	}
	if err.DebugField != "" {
		args = append(args, slog.String("debug", err.DebugField))
	}
	if len(err.DetailsField) > 0 {
		args = append(args, slog.Any("details", err.DetailsField))
	}
	addLogAttrs(ctx, slog.Group("error", args...))

	cerr := connect.NewError(connect.Code(err.GRPCStatus().Code()), err)

	if d, dErr := connect.NewErrorDetail(
		&errdetails.ErrorInfo{Reason: err.ReasonField, Domain: "", Metadata: nil},
	); dErr == nil {
		cerr.AddDetail(d)
	}

	if details := err.Details(); details != nil {
		var badReq errdetails.BadRequest
		for field, value := range details {
			desc, _ := value.(string)
			badReq.FieldViolations = append(badReq.FieldViolations, &errdetails.BadRequest_FieldViolation{
				Field:            field,
				Description:      desc,
				Reason:           "",
				LocalizedMessage: nil,
			})
		}
		if d, dErr := connect.NewErrorDetail(&badReq); dErr == nil {
			cerr.AddDetail(d)
		}
	}

	return cerr
}
