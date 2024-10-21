// pkg/db/postgres.go
package db

import (
	"context"
	"database/sql"

	"github.com/RomanVassilchenko/DACA/models"
	"github.com/lib/pq"
)

type LotRepository struct {
	db *sql.DB
}

func NewLotRepository(db *sql.DB) *LotRepository {
	return &LotRepository{db: db}
}

func (r *LotRepository) InsertLot(ctx context.Context, lot models.Lot) error {
	query := `
        INSERT INTO lots (id, lot_number, ref_lot_status_id, last_update_date, union_lots, count, amount, name_ru, name_kz,
                          description_ru, description_kz, customer_id, customer_bin, customer_name_ru, customer_name_kz,
                          trd_buy_number_anno, trd_buy_id, dumping, psd_sign, consulting_services, point_list, index_date, system_id)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23)
        ON CONFLICT (id) DO NOTHING;
    `

	// Use pq.Array to handle the INT[] for point_list
	_, err := r.db.ExecContext(ctx, query,
		lot.ID, lot.LotNumber, lot.RefLotStatusID, lot.LastUpdateDate, lot.UnionLots,
		lot.Count, lot.Amount, lot.NameRU, lot.NameKZ, lot.DescriptionRU, lot.DescriptionKZ, lot.CustomerID,
		lot.CustomerBIN, lot.CustomerNameRU, lot.CustomerNameKZ, lot.TrdBuyNumberAnno, lot.TrdBuyID, lot.Dumping,
		lot.PsdSign, lot.ConsultingServices, pq.Array(lot.PointList), lot.IndexDate, lot.SystemID)
	return err
}
