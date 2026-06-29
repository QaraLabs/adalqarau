package visualization

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

const (
	publicVisualizationFromYear int32 = 2016
)

func resolveVisualizationYearRange(
	ctx context.Context,
	fromYear, toYear int32,
) (int32, int32, error) {
	if isAuthenticatedVisualizationRequest(ctx) {
		if fromYear == 0 {
			fromYear = contract.MinFinYear
		}
		if toYear == 0 {
			toYear = int32(time.Now().Year())
		}
		if fromYear > toYear {
			return 0, 0, invalidVisualizationRangeError(fromYear, toYear)
		}
		return fromYear, toYear, nil
	}

	if fromYear == 0 {
		fromYear = publicVisualizationFromYear
	}
	currentYear := publicVisualizationToYear()
	if toYear == 0 {
		toYear = currentYear
	}
	if fromYear > toYear {
		return 0, 0, invalidVisualizationRangeError(fromYear, toYear)
	}
	if fromYear < publicVisualizationFromYear || toYear > currentYear {
		return 0, 0, forbiddenVisualizationRangeError(fromYear, toYear)
	}

	return fromYear, toYear, nil
}

func resolveVisualizationOptionalYear(
	ctx context.Context,
	hasYear bool,
	year int32,
) (*int32, error) {
	if !hasYear || year <= 0 {
		return nil, human_error.BadRequest(
			fmt.Errorf("visualization year is required"),
			"Необходимо указать год",
		)
	}

	currentYear := publicVisualizationToYear()
	if isAuthenticatedVisualizationRequest(ctx) {
		return &year, nil
	}
	if year < publicVisualizationFromYear || year > currentYear {
		return nil, forbiddenVisualizationYearError(year)
	}

	return &year, nil
}

func publicVisualizationToYear() int32 {
	return int32(time.Now().Year())
}

func isAuthenticatedVisualizationRequest(ctx context.Context) bool {
	_, err := context_info.GetContextInfo(ctx)
	return err == nil
}

func invalidVisualizationRangeError(fromYear, toYear int32) error {
	return human_error.BadRequest(
		fmt.Errorf("invalid visualization year range: %d-%d", fromYear, toYear),
		"Некорректный диапазон лет",
	)
}

func forbiddenVisualizationRangeError(fromYear, toYear int32) error {
	return human_error.Forbidden(
		fmt.Errorf("public visualization range %d-%d is not allowed", fromYear, toYear),
		"Без авторизации доступны только данные с 2016 года по текущий год",
	)
}

func forbiddenVisualizationYearError(year int32) error {
	return human_error.Forbidden(
		fmt.Errorf("public visualization year %d is not allowed", year),
		"Без авторизации доступны только данные с 2016 года по текущий год",
	)
}
