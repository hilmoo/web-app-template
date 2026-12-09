package connectx

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"connectrpc.com/connect"
)

// ConnectLogger returns a unary interceptor that logs one line per request, including any
// attributes recorded by [ConnectError]. Server-side codes log at error, other failures at warn,
// successes at debug.
func ConnectLogger(logger *slog.Logger) connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			attrsByKey := &sync.Map{}
			ctx = context.WithValue(ctx, logAttrsCtxKey{}, attrsByKey)

			start := time.Now()
			resp, err := next(ctx, req)

			var code connect.Code
			if err != nil {
				code = connect.CodeOf(err)
			}

			attrs := []slog.Attr{
				slog.String("method", req.Spec().Procedure),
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
			return resp, err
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
