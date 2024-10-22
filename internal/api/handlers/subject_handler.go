package handlers

import (
	"context"

	"github.com/RomanVassilchenko/DACA/models"
	"github.com/RomanVassilchenko/DACA/pkg/db"
)

type SubjectService struct {
	repo *db.SubjectRepository
}

func NewSubjectService(repo *db.SubjectRepository) *SubjectService {
	return &SubjectService{repo: repo}
}

func (s *SubjectService) SaveSubjects(ctx context.Context, subjects []models.Subject) error {
	return s.repo.InsertSubjects(ctx, subjects)
}
