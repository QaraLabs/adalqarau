package rpc

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"strings"

	"connectrpc.com/connect"
)

// NewAuthInterceptor requires every call to carry the shared bearer token.
// The analytics service has exactly one caller, the API; it identifies users and passes their
// scope in each request, so the analytics service authenticates the caller, not the user.
func NewAuthInterceptor(token string) connect.Interceptor {
	return &authInterceptor{want: sha256.Sum256([]byte(token))}
}

type authInterceptor struct {
	want [sha256.Size]byte
}

func (a *authInterceptor) authorize(header string) error {
	presented, ok := strings.CutPrefix(header, "Bearer ")
	if !ok {
		return connect.NewError(connect.CodeUnauthenticated, errors.New("missing bearer token"))
	}
	// Hashing first makes the comparison independent of the token length.
	got := sha256.Sum256([]byte(presented))
	if subtle.ConstantTimeCompare(got[:], a.want[:]) != 1 {
		return connect.NewError(connect.CodeUnauthenticated, errors.New("invalid bearer token"))
	}
	return nil
}

func (a *authInterceptor) WrapUnary(next connect.UnaryFunc) connect.UnaryFunc {
	return func(ctx context.Context, request connect.AnyRequest) (connect.AnyResponse, error) {
		if err := a.authorize(request.Header().Get("Authorization")); err != nil {
			return nil, err
		}
		return next(ctx, request)
	}
}

func (a *authInterceptor) WrapStreamingClient(next connect.StreamingClientFunc) connect.StreamingClientFunc {
	return next
}

func (a *authInterceptor) WrapStreamingHandler(next connect.StreamingHandlerFunc) connect.StreamingHandlerFunc {
	return func(ctx context.Context, stream connect.StreamingHandlerConn) error {
		if err := a.authorize(stream.RequestHeader().Get("Authorization")); err != nil {
			return err
		}
		return next(ctx, stream)
	}
}
