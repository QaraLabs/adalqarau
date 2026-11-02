package exports_test

import (
	"log/slog"

	"github.com/QaraLabs/adalqarau/src/backend/internal/exports"
)

func newTestService(args ...any) *exports.Service {
	repository, _ := args[0].(exports.Repository)
	storage, _ := args[10].(exports.S3)
	service, err := exports.NewService(exports.ServiceDependencies{
		Logger:     slog.New(slog.DiscardHandler),
		Repository: repository,
		Storage:    storage,
	})
	if err != nil {
		panic(err)
	}
	return service
}
