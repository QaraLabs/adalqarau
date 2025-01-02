package auth

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (r *Repository) GetUser(username, passwordHash string) (models.User, error) {
	query := `
		SELECT username, password, regions
		FROM users
		WHERE username = $1 AND password = $2;
	`

	var user models.User
	var regions string

	err := r.db.QueryRow(query, username, passwordHash).Scan(&user.Username, &user.Password, &regions)
	if err != nil {
		if err == sql.ErrNoRows {
			return models.User{}, models.ErrUserNotFound
		}
		return models.User{}, fmt.Errorf("failed to execute query: %w", err)
	}

	user.Regions, err = parsePostgresArrayToInt32(regions)
	if err != nil {
		return models.User{}, fmt.Errorf("failed to parse regions: %w", err)
	}

	return user, nil
}

func parsePostgresArrayToInt32(arrayStr string) ([]int32, error) {
	arrayStr = strings.Trim(arrayStr, "{}")
	if arrayStr == "" {
		return []int32{}, nil
	}

	strValues := strings.Split(arrayStr, ",")
	intValues := make([]int32, len(strValues))

	for i, strVal := range strValues {
		val, err := strconv.Atoi(strVal)
		if err != nil {
			return nil, fmt.Errorf("invalid int32 value: %s", strVal)
		}
		intValues[i] = int32(val)
	}

	return intValues, nil
}
