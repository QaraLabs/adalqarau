package middleware_test

import (
	"context"
	"errors"
	"testing"

	"connectrpc.com/connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/middleware"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/emptypb"
)

func TestHumanErrorConnectInterceptor_ConvertsHumanErrorCode(t *testing.T) {
	t.Parallel()

	interceptor := middleware.HumanErrorConnectInterceptor()
	handler := interceptor(
		func(_ context.Context, _ connect.AnyRequest) (connect.AnyResponse, error) {
			return nil, human_error.Unauthorized(
				errors.New("token has invalid claims: token is expired"),
				"Токен авторизации истёк",
			)
		},
	)

	_, err := handler(t.Context(), connect.NewRequest(&emptypb.Empty{}))
	require.Error(t, err)

	var connectErr *connect.Error
	require.ErrorAs(t, err, &connectErr)
	assert.Equal(t, connect.CodeUnauthenticated, connectErr.Code())
}

func TestHumanErrorConnectInterceptor_PreservesConnectErrorCodes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		code connect.Code
	}{
		{name: "invalid argument", code: connect.CodeInvalidArgument},
		{name: "not found", code: connect.CodeNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			wantErr := connect.NewError(tt.code, errors.New("preserved message"))
			handler := middleware.HumanErrorConnectInterceptor()(
				func(context.Context, connect.AnyRequest) (connect.AnyResponse, error) {
					return nil, wantErr
				},
			)

			_, err := handler(t.Context(), connect.NewRequest(&emptypb.Empty{}))
			require.ErrorIs(t, err, wantErr)
			var connectErr *connect.Error
			require.ErrorAs(t, err, &connectErr)
			assert.Equal(t, tt.code, connectErr.Code())
			assert.Equal(t, "preserved message", connectErr.Message())
		})
	}
}
