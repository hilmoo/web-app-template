package app

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	"proto/services/core/v1/corev1connect"

	"web-app-template-core/internal/features/auth"
	"web-app-template-core/internal/features/health"
	"web-app-template-core/internal/helper"
	"web-app-template-core/internal/x/connectx"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"connectrpc.com/grpcreflect/v2"
)

func Handler(arg helper.HandlerParams) http.Handler {
	api := http.NewServeMux()
	RegisterConnect(arg, api)

	healthMux := http.NewServeMux()
	health.NewHTTP().Register(healthMux)

	web := http.NewServeMux()
	registerFrontend(web)

	mux := http.NewServeMux()
	mux.Handle("/api/", http.StripPrefix("/api", api))
	mux.Handle("GET /api/health", healthMux)
	mux.Handle("/", web)

	return mux
}

var AccessInternalOnly = helper.AccessPolicy{} //nolint:gochecknoglobals // static policy table

func RegisterConnect(handleArg helper.HandlerParams, mux *http.ServeMux) []string {
	authBundle := auth.Provide(auth.Deps{
		Pool:     handleArg.Pool,
		Validate: handleArg.Validate,
		Secret:   handleArg.Config.Secret,
		IsProd:   handleArg.Config.IsProd,
	})

	var interceptors []connect.ServerInterceptor
	if handleArg.Config.IsProd {
		interceptors = append(interceptors, recoverInterceptor(handleArg.Logger))
	}
	interceptors = append(
		interceptors,
		connectx.ConnectLogger(handleArg.Logger),
		helper.NewAuthInterceptor(
			handleArg,
			authBundle.Svc,
			auth.Access,
			AccessInternalOnly,
		),
	)

	server := connect.NewServer(interceptors...)
	corev1connect.RegisterAuthServiceHandler(server, authBundle.Handler)
	grpcreflect.Register(server)
	connecthttp.Mount(mux, server)

	return serviceNames(server)
}

func serviceNames(server *connect.Server) []string {
	seen := map[string]bool{}
	var names []string
	for spec := range server.Specs() {
		service, _, _ := strings.Cut(strings.TrimPrefix(spec.Procedure, "/"), "/")
		if !seen[service] {
			seen[service] = true
			names = append(names, service)
		}
	}
	return names
}

func recoverInterceptor(logger *slog.Logger) connect.ServerInterceptor {
	return func(next connect.ServerFunc) connect.ServerFunc {
		return func(ctx context.Context, spec connect.Spec, stream connect.ServerStream) (err error) {
			defer func() {
				panicValue := recover()
				if panicValue == nil {
					return
				}
				if panicValue == http.ErrAbortHandler { //nolint:errorlint // sentinel panic value, not an error chain
					panic(panicValue)
				}
				logger.ErrorContext(ctx, "connect handler panic", "procedure", spec.Procedure, "panic", panicValue)
				err = connect.NewError(connect.CodeInternal, "internal error")
			}()
			return next(ctx, spec, stream)
		}
	}
}
