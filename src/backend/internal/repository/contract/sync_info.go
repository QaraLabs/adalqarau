package contract

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	contractmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (r *Repository) GetLastSyncTime(ctx context.Context, entityType string) (time.Time, error) {
	lastSyncTime, err := r.queries.GetLastSyncTime(ctx, entityType)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return time.Now().AddDate(0, 0, -7), nil
		}
		return time.Time{}, fmt.Errorf("get last sync time: %w", err)
	}
	if !lastSyncTime.Valid {
		return time.Now().AddDate(0, 0, -7), nil
	}
	return lastSyncTime.Time, nil
}

func (r *Repository) UpdateLastSyncTime(ctx context.Context, entityType string, syncTime time.Time) error {
	if err := r.queries.UpsertLastSyncTime(ctx, db.UpsertLastSyncTimeParams{
		EntityType:   entityType,
		LastSyncTime: pgtype.Timestamptz{Time: syncTime, Valid: true},
	}); err != nil {
		return fmt.Errorf("update last sync time: %w", err)
	}
	return nil
}

type tenderParticipantJSONRow struct {
	ID               int64  `json:"id"`
	TrdBuyID         int64  `json:"trd_buy_id"`
	SupplierID       int64  `json:"supplier_id"`
	SupplierBIN      string `json:"supplier_bin"`
	SupplierName     string `json:"supplier_name"`
	SupplierFullName string `json:"supplier_full_name"`
	DateApply        string `json:"date_apply"`
}

func (r *Repository) SaveTenderParticipants(
	ctx context.Context,
	trdBuyID int64,
	participants []contractmodel.TenderParticipant,
) error {
	rows := make([]tenderParticipantJSONRow, 0, len(participants))
	for _, participant := range participants {
		rows = append(rows, tenderParticipantJSONRow{
			ID: participant.ID, TrdBuyID: participant.TrdBuyID, SupplierID: participant.SupplierID,
			SupplierBIN: participant.SupplierBIN, SupplierName: participant.SupplierName,
			SupplierFullName: participant.SupplierFullName, DateApply: participant.DateApply,
		})
	}
	payload, err := json.Marshal(rows)
	if err != nil {
		return fmt.Errorf("marshal tender participants: %w", err)
	}
	if err = r.markIngestion(ctx); err != nil {
		return fmt.Errorf("save tender participants: %w", err)
	}
	if err = r.queries.ReconcileTenderParticipantsFromJSON(
		ctx,
		db.ReconcileTenderParticipantsFromJSONParams{
			TrdBuyID:     trdBuyID,
			Participants: string(payload),
		},
	); err != nil {
		return fmt.Errorf("save tender participants: %w", err)
	}
	if err = r.markIngestion(ctx); err != nil {
		return fmt.Errorf("save tender participants: %w", err)
	}
	return nil
}
