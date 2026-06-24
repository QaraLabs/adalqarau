package auth

import "github.com/QaraLabs/adalqarau/src/backend/internal/db"

type Service struct {
	queries *db.Queries
}

func NewAuthService(queries *db.Queries) *Service {
	return &Service{
		queries: queries,
	}
}
