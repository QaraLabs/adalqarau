package contract

import (
	"context"
	"fmt"
	"strings"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

// InsertTenderParticipants inserts tender participants into the database.
func (r *Repository) InsertTenderParticipants(
	ctx context.Context,
	participants []contract.TenderParticipant,
) error {
	const op = "contract.Repository.InsertTenderParticipants"

	if len(participants) == 0 {
		return nil
	}

	insertBuilder := squirrel.Insert("tender_participants").Columns(
		"id",
		"trd_buy_id",
		"supplier_id",
		"supplier_bin",
		"supplier_name",
		"supplier_full_name",
		"date_apply",
	)

	for _, p := range participants {
		supplierBIN := resolveSupplierBIN(p)
		supplierName := p.Supplier.NameRu
		if supplierName == "" {
			supplierName = p.SupplierName
		}
		supplierFullName := p.Supplier.FullNameRu
		if supplierFullName == "" {
			supplierFullName = p.SupplierFullName
		}

		insertBuilder = insertBuilder.Values(
			p.ID,
			p.TrdBuyID,
			p.SupplierID,
			supplierBIN,
			supplierName,
			supplierFullName,
			p.DateApply,
		)
	}

	insertBuilder = insertBuilder.Suffix(`
        ON CONFLICT (id) DO UPDATE SET
            trd_buy_id = EXCLUDED.trd_buy_id,
            supplier_id = EXCLUDED.supplier_id,
            supplier_bin = EXCLUDED.supplier_bin,
            supplier_name = EXCLUDED.supplier_name,
            supplier_full_name = EXCLUDED.supplier_full_name,
            date_apply = EXCLUDED.date_apply
    `)

	query, args, err := insertBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if _, err = r.pool.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

// InsertTenderParticipantsTx inserts tender participants within an existing transaction.
func (r *Repository) InsertTenderParticipantsTx(
	ctx context.Context,
	tx pgx.Tx,
	participants []contract.TenderParticipant,
) error {
	const op = "contract.Repository.InsertTenderParticipantsTx"

	if len(participants) == 0 {
		return nil
	}

	insertBuilder := squirrel.Insert("tender_participants").Columns(
		"id",
		"trd_buy_id",
		"supplier_id",
		"supplier_bin",
		"supplier_name",
		"supplier_full_name",
		"date_apply",
	)

	for _, p := range participants {
		supplierBIN := resolveSupplierBIN(p)
		supplierName := p.Supplier.NameRu
		if supplierName == "" {
			supplierName = p.SupplierName
		}
		supplierFullName := p.Supplier.FullNameRu
		if supplierFullName == "" {
			supplierFullName = p.SupplierFullName
		}

		insertBuilder = insertBuilder.Values(
			p.ID,
			p.TrdBuyID,
			p.SupplierID,
			supplierBIN,
			supplierName,
			supplierFullName,
			p.DateApply,
		)
	}

	insertBuilder = insertBuilder.Suffix(`
        ON CONFLICT (id) DO UPDATE SET
            trd_buy_id = EXCLUDED.trd_buy_id,
            supplier_id = EXCLUDED.supplier_id,
            supplier_bin = EXCLUDED.supplier_bin,
            supplier_name = EXCLUDED.supplier_name,
            supplier_full_name = EXCLUDED.supplier_full_name,
            date_apply = EXCLUDED.date_apply
    `)

	query, args, err := insertBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if _, err = tx.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

// resolveSupplierBIN resolves the supplier BIN from various sources.
func resolveSupplierBIN(p contract.TenderParticipant) string {
	bin := strings.TrimSpace(p.SupplierBIN)
	if bin != "" {
		return bin
	}

	bin = strings.TrimSpace(p.Supplier.BIN)
	if bin != "" {
		return bin
	}

	return strings.TrimSpace(p.Supplier.IIN)
}
