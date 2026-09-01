package serviceconfig

import (
	"context"
	"errors"
	"testing"

	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/stretchr/testify/require"
)

type repositoryStub struct {
	configs model.ConfigMap
}

func (r repositoryStub) GetAll(context.Context) (model.ConfigMap, error) {
	return r.configs, nil
}

func (repositoryStub) GetByKey(context.Context, string) (*model.ServiceConfig, error) {
	return nil, errors.New("unexpected GetByKey call")
}

func (repositoryStub) Upsert(context.Context, *model.ServiceConfig) error {
	return errors.New("unexpected Upsert call")
}

func TestGetBusinessConfigRejectsMalformedPersistedValue(t *testing.T) {
	t.Parallel()

	service := NewService(repositoryStub{configs: model.ConfigMap{
		model.KeyContractSyncWorkerCount: {
			Key:   model.KeyContractSyncWorkerCount,
			Value: "not-an-integer",
		},
	}})

	_, err := service.GetBusinessConfig(t.Context())
	require.ErrorContains(t, err, "get business config")
	require.ErrorContains(t, err, model.KeyContractSyncWorkerCount)
}
