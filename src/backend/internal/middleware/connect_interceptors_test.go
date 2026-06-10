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
