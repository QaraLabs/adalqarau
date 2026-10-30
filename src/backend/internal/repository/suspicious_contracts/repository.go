// Package suspiciouscontracts reads how a contract was executed, from the
// contract facts.
package suspiciouscontracts

import (
	"context"
	"errors"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	suspicious_contracts "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
	"github.com/jackc/pgx/v5"
)

type Repository struct {
	queries Queries
}

func NewRepository(queries Queries) *Repository {
	return &Repository{queries: queries}
}

func (r *Repository) GetExecutionDetails(
	ctx context.Context,
	contractID int64,
	allowedRegionIDs []int64,
) (suspicious_contracts.ExecutionDetails, error) {
	const op = "suspicious_contracts.Repository.GetExecutionDetails"
	useRegionFilter := len(allowedRegionIDs) > 0
	row, err := r.queries.GetContractExecutionDetails(ctx, db.GetContractExecutionDetailsParams{
		ContractID: contractID, UseRegionFilter: useRegionFilter, AllowedRegionIds: allowedRegionIDs,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return suspicious_contracts.ExecutionDetails{}, suspicious_contracts.ErrContractNotFound
	}
	if err != nil {
		return suspicious_contracts.ExecutionDetails{}, fmt.Errorf("%s: load contract: %w", op, err)
	}

	amendmentRows, err := r.queries.ListContractExecutionAmendments(ctx, db.ListContractExecutionAmendmentsParams{
		ChainRootID: row.ChainRootID, UseRegionFilter: useRegionFilter, AllowedRegionIds: allowedRegionIDs,
	})
	if err != nil {
		return suspicious_contracts.ExecutionDetails{}, fmt.Errorf("%s: load amendments: %w", op, err)
	}
	eventRows, err := r.queries.ListContractExecutionEvents(ctx, db.ListContractExecutionEventsParams{
		ChainRootID: row.ChainRootID, UseRegionFilter: useRegionFilter, AllowedRegionIds: allowedRegionIDs,
	})
	if err != nil {
		return suspicious_contracts.ExecutionDetails{}, fmt.Errorf("%s: load events: %w", op, err)
	}

	details := suspicious_contracts.ExecutionDetails{
		ContractID: row.ID, StatusID: row.StatusID, StatusName: row.StatusName,
		StatusNameKk: row.StatusNameKk, Deleted: row.Deleted, ActualSum: row.ActualSum,
		CancellationBasisID: row.CancellationBasisID, CancellationBasis: row.CancellationBasis,
		CancellationBasisKk: row.CancellationBasisKk, SignedAt: row.SignedAt,
		ElectronicEndAt: row.ElectronicEndAt, PlannedExecutionAt: row.PlannedExecutionAt,
		ActualExecutionAt: row.ActualExecutionAt, EndedAt: row.EndedAt,
		Currency: row.Currency, ExchangeRate: row.ExchangeRate,
		Amendments: make([]suspicious_contracts.Amendment, 0, len(amendmentRows)),
		Events:     make([]suspicious_contracts.ExecutionEvent, 0, len(eventRows)),
	}
	for _, amendment := range amendmentRows {
		details.Amendments = append(details.Amendments, suspicious_contracts.Amendment{
			ContractID: amendment.ID, ParentID: amendment.ParentID,
			ContractTypeID: amendment.ContractTypeID, ContractSum: amendment.ContractSum,
			ActualSum: amendment.ActualSum, StatusID: amendment.StatusID,
			StatusName: amendment.StatusName, StatusNameKk: amendment.StatusNameKk,
			SignedAt: amendment.SignedAt, UpdatedAt: amendment.UpdatedAt, Deleted: amendment.Deleted,
		})
	}
	for _, event := range eventRows {
		details.Events = append(details.Events, suspicious_contracts.ExecutionEvent{
			Type: event.EventType, SourceID: event.SourceID, ContractID: event.ContractID,
			Date: event.EventDate, Amount: event.Amount, Currency: event.Currency,
			ExchangeRate: event.ExchangeRate, Number: event.Number, StatusID: event.StatusID,
			StatusName: event.StatusName, StatusNameKk: event.StatusNameKk, Revoked: event.Revoked,
			OverdueDays: event.OverdueDays, FineSum: event.FineSum,
		})
	}
	return details, nil
}
