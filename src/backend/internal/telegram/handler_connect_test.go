package telegram

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/authctx"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	telegramPb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/telegram/v1"
)

func TestConnectDoesNotLogConnectionCode(t *testing.T) {
	const (
		code             = "731905"
		passwordSentinel = "password-must-not-appear"
		sessionSentinel  = "session-must-not-appear"
	)
	var output bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&output, &slog.HandlerOptions{Level: slog.LevelDebug}))
	ctx := authctx.SetContextInfo(t.Context(), authctx.ContextInfo{
		UserID: 1, Username: "ordinary.user",
	})
	service := NewHandler(logger, notificationServiceStub{})

	_, err := service.Connect(
		ctx,
		connect.NewRequest(&telegramPb.ConnectRequest{Code: code}),
	)
	if err != nil {
		t.Fatalf("Connect() error = %v", err)
	}

	logs := output.String()
	for _, secret := range []string{code, passwordSentinel, sessionSentinel} {
		if strings.Contains(logs, secret) {
			t.Fatalf("logs contain secret %q: %s", secret, logs)
		}
	}
}

type notificationServiceStub struct{}

func (notificationServiceStub) NotifyUnloadCreated(context.Context, export.Unload) error {
	return nil
}

func (notificationServiceStub) NotifyUnloadCompleted(context.Context, export.Unload) error {
	return nil
}

func (notificationServiceStub) NotifyUserUnloadCompleted(context.Context, export.Unload) error {
	return nil
}

func (notificationServiceStub) NotifyCompanyReportGenerated(
	context.Context,
	string,
	string,
	string,
) error {
	return nil
}

func (notificationServiceStub) GenerateConnectCode(context.Context, int64) (string, error) {
	return "", nil
}

func (notificationServiceStub) ConnectUser(context.Context, string, string) error {
	return nil
}
