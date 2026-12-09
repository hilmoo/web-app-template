package helper

import (
	"context"
	"crypto/subtle"
	"maps"
	"net/http"
	"strings"

	"connectrpc.com/connect/v2"

	"web-app-template-core/internal/x/connectx"

	"github.com/google/uuid"
)

const (
	SessionCookieName = "session"
	// ServiceUserIDHeader lets a service caller act on behalf of a user. It is only
	// honoured together with valid service credentials.
	ServiceUserIDHeader = "X-User-Id"
)

type Access int

const (
	AccessAuthenticated Access = iota
	AccessPublic
	AccessService
)

// AccessPolicy overrides the default (AccessAuthenticated) per procedure. Procedures that
// are not listed require authentication, so new services are protected by default.
type AccessPolicy map[string]Access

// Merge returns a new policy holding the entries of p and all of others.
func (p AccessPolicy) Merge(others ...AccessPolicy) AccessPolicy {
	out := make(AccessPolicy, len(p))
	maps.Copy(out, p)
	for _, o := range others {
		maps.Copy(out, o)
	}
	return out
}

type principalCtxKey struct{}

type Principal struct {
	Service bool
	// UserID is the user session's owner, or for service callers the user named in
	// ServiceUserIDHeader. It is uuid.Nil when there is no user.
	UserID uuid.UUID
}

// PrincipalFromContext returns the caller authenticated by the interceptor, if any.
func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalCtxKey{}).(Principal)
	return p, ok
}

// UserIDFromContext returns the user the request acts as: the session's user, or for
// service callers the user passed in ServiceUserIDHeader. It fails when there is none.
func UserIDFromContext(ctx context.Context) (uuid.UUID, *connectx.Error) {
	p, ok := PrincipalFromContext(ctx)
	if !ok || p.UserID == uuid.Nil {
		return uuid.Nil, connectx.Unauthorized().WithReason("user session required")
	}
	return p.UserID, nil
}

// SessionResolver maps a raw session token to the id of its user.
// Any error means the token is not a valid, unexpired session.
type SessionResolver interface {
	UserIDByToken(ctx context.Context, token string) (uuid.UUID, error)
}

type authenticator struct {
	sessions      SessionResolver
	serviceSecret string
	policy        AccessPolicy
}

// NewAuthInterceptor returns a Connect interceptor that authenticates every call.
// Procedures missing from policy require authentication.
func NewAuthInterceptor(arg HandlerParams, sessions SessionResolver, policy ...AccessPolicy) connect.ServerInterceptor {
	p := make(AccessPolicy)
	for _, v := range policy {
		maps.Copy(p, v)
	}
	a := &authenticator{
		sessions:      sessions,
		serviceSecret: arg.Config.ServiceSecret,
		policy:        p,
	}
	return func(next connect.ServerFunc) connect.ServerFunc {
		return func(ctx context.Context, spec connect.Spec, stream connect.ServerStream) error {
			info, ok := connect.CallInfoForServerContext(ctx)
			if !ok {
				return connectx.ConnectError(ctx, connectx.InternalFailure().WithReason("missing request metadata"))
			}
			ctx, err := a.authenticate(ctx, spec.Procedure, info.RequestHeader())
			if err != nil {
				return err
			}
			return next(ctx, spec, stream)
		}
	}
}

func (i *authenticator) authenticate(
	ctx context.Context,
	procedure string,
	header *connect.Header,
) (context.Context, error) {
	policy := i.policy[procedure]

	principal, errH := i.resolve(ctx, header)
	if errH != nil {
		// Credentials on public procedures are ignored, so a stale cookie can't block login.
		if policy == AccessPublic {
			return ctx, nil
		}
		return ctx, connectx.ConnectError(ctx, errH)
	}

	switch policy {
	case AccessPublic:
	case AccessService:
		if !principal.Service {
			return ctx, connectx.ConnectError(ctx, connectx.Forbidden().WithReason("service credentials required"))
		}
	case AccessAuthenticated:
		if !principal.Service && principal.UserID == uuid.Nil {
			return ctx, connectx.ConnectError(ctx, connectx.Unauthorized().WithReason("authentication required"))
		}
	}

	return context.WithValue(ctx, principalCtxKey{}, principal), nil
}

// resolve identifies the caller. No credentials yields an empty Principal and no error.
func (i *authenticator) resolve(ctx context.Context, header *connect.Header) (Principal, *connectx.Error) {
	if bearer, ok := bearerToken(header); ok {
		if i.serviceSecret == "" || subtle.ConstantTimeCompare([]byte(bearer), []byte(i.serviceSecret)) != 1 {
			return Principal{}, connectx.Unauthorized().WithReason("invalid service credentials")
		}
		principal := Principal{Service: true, UserID: uuid.Nil}
		if v := header.Get(ServiceUserIDHeader); v != "" {
			userID, err := uuid.Parse(v)
			if err != nil {
				return Principal{}, connectx.BadRequest().WithReasonf("invalid %s header", ServiceUserIDHeader)
			}
			principal.UserID = userID
		}
		return principal, nil
	}

	token, errH := SessionTokenFromHeader(header)
	if errH != nil {
		return Principal{}, nil //nolint:nilerr // no credentials; the access policy decides
	}
	userID, err := i.sessions.UserIDByToken(ctx, token)
	if err != nil {
		return Principal{}, connectx.Unauthorized().WithReason("authentication required").WithDebug(err.Error())
	}
	return Principal{UserID: userID, Service: false}, nil
}

func bearerToken(h *connect.Header) (string, bool) {
	const prefix = "Bearer "
	v := h.Get("Authorization")
	if len(v) <= len(prefix) || !strings.EqualFold(v[:len(prefix)], prefix) {
		return "", false
	}
	return strings.TrimSpace(v[len(prefix):]), true
}

// SessionTokenFromHeader returns the raw session token from the request's Cookie header.
func SessionTokenFromHeader(h *connect.Header) (string, *connectx.Error) {
	req := http.Request{Header: http.Header{"Cookie": h.Values("Cookie")}}
	cookie, err := req.Cookie(SessionCookieName)
	if err != nil || cookie.Value == "" {
		return "", connectx.Unauthorized().WithReason("authentication required").WithDebug("missing session cookie")
	}
	return cookie.Value, nil
}
