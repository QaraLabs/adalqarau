package unloadexcel_test

import unloadexcel "github.com/QaraLabs/adalqarau/src/backend/internal/service/unload_excel"

func newTestService(args ...any) *unloadexcel.Service {
	repository, _ := args[0].(unloadexcel.Repository)
	storage, _ := args[10].(unloadexcel.S3)
	service, err := unloadexcel.NewService(unloadexcel.ServiceDependencies{
		Repository: repository,
		Storage:    storage,
	})
	if err != nil {
		panic(err)
	}
	return service
}
