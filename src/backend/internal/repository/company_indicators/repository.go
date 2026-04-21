package company_indicators

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/database"
)

const inReviewStatus = int(common.InReview)

type Repository struct {
	pool database.DBPool
}

func NewCompanyIndicatorsRepository(pool database.DBPool) *Repository {
	return &Repository{pool: pool}
}
