package contract

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	sq "github.com/Masterminds/squirrel"
	"github.com/lib/pq"
)

func (r *Repository) InsertContracts(ctx context.Context, contracts []models.Contract) error {
	if len(contracts) == 0 {
		return nil
	}

	insertBuilder := sq.Insert("contracts").Columns(
		"id",
		"contract_sum",
		"fakt_sum",
		"root_id",
		"parent_id",
		"customer_bin",
		"supplier_bin",
		"crdate",
		"last_update_date",
		"fin_year",
		"ref_contract_year_type_id",
		"ref_contract_status_id",
		"ref_subject_type_id",
		"ref_contract_type_id",
		"organizer",
		"contract_number_sys",
		"supplier_legal_address",
		"region_id",
	)

	for _, contract := range contracts {
		insertBuilder = insertBuilder.Values(
			contract.ID,
			contract.ContractSum,
			contract.FaktSum,
			contract.RootID,
			contract.ParentID,
			contract.CustomerBIN,
			contract.SupplierBIN,
			contract.CrDate,
			contract.LastUpdateDate,
			contract.FinYear,
			contract.RefContractYearTypeID,
			contract.RefContractStatusID,
			contract.RefSubjectTypeID,
			contract.RefContractTypeID,
			contract.Supplier.Organizer,
			contract.ContractNumberSys,
			contract.SupplierLegalAddress,
			contract.RegionID,
		)
	}

	insertBuilder = insertBuilder.Suffix(`
        ON CONFLICT (id) DO UPDATE SET
            contract_sum = EXCLUDED.contract_sum,
            fakt_sum = EXCLUDED.fakt_sum,
            root_id = EXCLUDED.root_id,
            parent_id = EXCLUDED.parent_id,
            customer_bin = EXCLUDED.customer_bin,
            supplier_bin = EXCLUDED.supplier_bin,
            crdate = EXCLUDED.crdate,
            last_update_date = EXCLUDED.last_update_date,
            fin_year = EXCLUDED.fin_year,
            ref_contract_year_type_id = EXCLUDED.ref_contract_year_type_id,
            ref_contract_status_id = EXCLUDED.ref_contract_status_id,
            ref_subject_type_id = EXCLUDED.ref_subject_type_id,
						ref_contract_type_id = EXCLUDED.ref_contract_type_id,
            organizer = EXCLUDED.organizer,
            contract_number_sys = EXCLUDED.contract_number_sys,
						supplier_legal_address = EXCLUDED.supplier_legal_address,
						region_id = EXCLUDED.region_id;
    `)

	query, args, err := insertBuilder.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return err
	}

	_, err = r.db.ExecContext(ctx, query, args...)
	return err
}

func (r *Repository) InsertRegions(ctx context.Context, regions []string) error {
	if len(regions) == 0 {
		return nil
	}

	insertBuilder := sq.Insert("region").Columns("name")

	for _, region := range regions {
		insertBuilder = insertBuilder.Values(region)
	}

	insertBuilder = insertBuilder.Suffix(`
				ON CONFLICT (name) DO NOTHING;
		`)

	query, args, err := insertBuilder.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return err
	}

	_, err = r.db.ExecContext(ctx, query, args...)
	return err
}

func (r *Repository) GetRegionIDsByAddresses(ctx context.Context, addresses []string) (map[string]int64, error) {
	if len(addresses) == 0 {
		return nil, nil
	}

	query := sq.Select("id", "name").
		From("region").
		Where("name = ANY(?)", pq.Array(addresses)).
		PlaceholderFormat(sq.Dollar)

	rows, err := query.RunWith(r.db).QueryContext(ctx)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	regionIDs := make(map[string]int64)
	for rows.Next() {
		var id int64
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		regionIDs[name] = id
	}

	return regionIDs, nil
}
