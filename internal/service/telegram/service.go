package telegram

import (
	"github.com/DACA-Project/daca-api/internal/adapter/telegram"
)

type Service struct {
	telegram *telegram.Adapter
}

func New(telegram *telegram.Adapter) *Service {
	return &Service{
		telegram: telegram,
	}
}
