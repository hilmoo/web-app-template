package connectx

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"connectrpc.com/connect/v2"
)

// ConnectLogger returns a server interceptor that logs one line per request, including any
// attributes recorded by [ConnectError]. Server-side codes log at error, other failures at warn,
// successes at debug.
func ConnectLogger(logger *slog.Logger) connect.ServerInterceptor {
	return func(next connect.ServerFunc) connect.ServerFunc {
		return func(ctx context.Context, spec connect.Spec, stream connect.ServerStream) error {
			attrsByKey := &sync.Map{}
			ctx = context.WithValue(ctx, logAttrsCtxKey{}, attrsByKey)

			start := time.Now()
			err := next(ctx, spec, stream)

			var code connect.Code
			if err != nil {
				code = connect.CodeOf(err)
			}

			attrs := []slog.Attr{
				slog.String("method", spec.Procedure),
				slog.Duration("latency", time.Since(start)),
				slog.String("connect_code", code.String()),
			}
			if err != nil {
				attrs = append(attrs, slog.String("error_msg", err.Error()))
			}
			attrsByKey.Range(func(k, v any) bool {
				key, keyOK := k.(string)
				val, valOK := v.(slog.Value)
				if keyOK && valOK {
					attrs = append(attrs, slog.Attr{Key: key, Value: val})
				}
				return true
			})

			logger.LogAttrs(ctx, connectLogLevel(err, code), "connect_request", attrs...)
			return err
		}
	}
}

func connectLogLevel(err error, code connect.Code) slog.Level {
	if err == nil {
		return slog.LevelDebug
	}
	//nolint:exhaustive // every other code is a client error
	switch code {
	case connect.CodeInternal, connect.CodeUnknown, connect.CodeDataLoss,
		connect.CodeUnimplemented, connect.CodeUnavailable:
		return slog.LevelError
	default:
		return slog.LevelWarn
	}
}
