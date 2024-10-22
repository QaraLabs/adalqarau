package db

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/RomanVassilchenko/DACA/models"
)

type SubjectRepository struct {
	db *sql.DB
}

func NewSubjectRepository(db *sql.DB) *SubjectRepository {
	return &SubjectRepository{db: db}
}

func (r *SubjectRepository) InsertSubjects(ctx context.Context, subjects []models.Subject) error {
	if len(subjects) == 0 {
		return nil
	}

	query := `
        INSERT INTO subjects (bin, iin, name_ru)
        VALUES %s
        ON CONFLICT DO NOTHING;
    `

	valueStrings := make([]string, 0, len(subjects))
	valueArgs := make([]interface{}, 0, len(subjects)*3)

	for i, subject := range subjects {
		valueStrings = append(valueStrings, fmt.Sprintf("($%d, $%d, $%d)",
			i*3+1, i*3+2, i*3+3))
		valueArgs = append(valueArgs,
			subject.BIN,
			subject.IIN,
			subject.NameRU)
	}

	fullQuery := fmt.Sprintf(query, strings.Join(valueStrings, ", "))

	_, err := r.db.ExecContext(ctx, fullQuery, valueArgs...)
	return err
}
