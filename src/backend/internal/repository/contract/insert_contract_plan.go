package contract

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

func (r *Repository) InsertContractPlan(
	ctx context.Context,
	contractID int64,
	plan contract.Plan,
) error {
	const op = "contract.Repository.InsertContractPlan"

	insertBuilder := r.buildContractPlanInsert(contractID, plan)

	query, args, err := insertBuilder.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if _, err = r.pool.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

// InsertContractPlanTx inserts contract plan within an existing transaction.
func (r *Repository) InsertContractPlanTx(
	ctx context.Context,
	tx pgx.Tx,
	contractID int64,
	plan contract.Plan,
) error {
	const op = "contract.Repository.InsertContractPlanTx"

	insertBuilder := r.buildContractPlanInsert(contractID, plan)

	query, args, err := insertBuilder.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if _, err = tx.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repository) InsertContractPlansTx(
	ctx context.Context,
	tx pgx.Tx,
	contracts []contract.Contract,
) error {
	const op = "contract.Repository.InsertContractPlansTx"

	columns := r.getContractPlanColumns()
	insertBuilder := sq.Insert("contract_plans").Columns(columns...)
	hasValues := false

	for _, contractEl := range contracts {
		for _, unit := range contractEl.ContractUnits {
			if unit.Plans == nil {
				continue
			}
			plan := *unit.Plans
			plan.Sanitize()
			insertBuilder = insertBuilder.Values(r.getContractPlanValues(contractEl.ID, plan)...)
			hasValues = true
		}
	}
	if !hasValues {
		return nil
	}

	insertBuilder = insertBuilder.Suffix(r.getContractPlanConflictSuffix())
	query, args, err := insertBuilder.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if _, err = tx.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (r *Repository) buildContractPlanInsert(
	contractID int64,
	plan contract.Plan,
) sq.InsertBuilder {
	columns := r.getContractPlanColumns()
	values := r.getContractPlanValues(contractID, plan)
	conflictSuffix := r.getContractPlanConflictSuffix()

	return sq.Insert("contract_plans").
		Columns(columns...).
		Values(values...).
		Suffix(conflictSuffix)
}

func (r *Repository) getContractPlanColumns() []string {
	return []string{
		"id", "contract_id", "rootrecord_id", "ref_trade_methods_id", "ref_units_code",
		"code_gu", "count", "price", "amount", "ref_months_id", "ref_pln_point_status_id",
		"ref_subject_type_id", "ref_enstru_code", "ref_enstru_id", "date_create",
		"timestamp", "ref_point_type_id", "desc_ru", "extra_desc_ru", "desc_kk",
		"extra_desc_kk", "sum1",
		"supply_date_ru", "prepayment", "ref_justification_id", "ref_amendment_agreem_type_id",
		"createdin_act_id", "is_active", "active_act_id", "is_deleted", "pln_point_year",
		"ref_amendm_agreem_justif_id",
	}
}

func (r *Repository) getContractPlanValues(contractID int64, plan contract.Plan) []interface{} {
	return []interface{}{
		plan.ID,
		contractID,
		plan.RootrecordID,
		plan.RefTradeMethodsID,
		plan.RefUnitsCode,
		plan.CodeGu,
		plan.Count,
		plan.Price,
		plan.Amount,
		plan.RefMonthsID,
		plan.RefPlnPointStatusID,
		plan.RefSubjectTypeID,
		plan.RefEnstruCode,
		plan.RefEnstruID,
		plan.DateCreate,
		plan.Timestamp,
		plan.RefPointTypeID,
		plan.DescRu,
		plan.ExtraDescRu,
		plan.DescKk,
		plan.ExtraDescKk,
		plan.Sum1,
		plan.SupplyDateRu,
		plan.Prepayment,
		plan.RefJustificationID,
		plan.RefAmendmentAgreemTypeID,
		plan.CreatedinActID,
		plan.IsActive,
		plan.ActiveActID,
		plan.IsDeleted,
		plan.PlnPointYear,
		plan.RefAmendmAgreemJustifID,
	}
}

func (r *Repository) getContractPlanConflictSuffix() string {
	return `
		ON CONFLICT (id,contract_id) DO UPDATE SET
			contract_id = EXCLUDED.contract_id,
			rootrecord_id = EXCLUDED.rootrecord_id,
			ref_trade_methods_id = EXCLUDED.ref_trade_methods_id,
			ref_units_code = EXCLUDED.ref_units_code,
			code_gu = EXCLUDED.code_gu,
			count = EXCLUDED.count,
			price = EXCLUDED.price,
			amount = EXCLUDED.amount,
			ref_months_id = EXCLUDED.ref_months_id,
			ref_pln_point_status_id = EXCLUDED.ref_pln_point_status_id,
			ref_subject_type_id = EXCLUDED.ref_subject_type_id,
			ref_enstru_code = EXCLUDED.ref_enstru_code,
			ref_enstru_id = EXCLUDED.ref_enstru_id,
			date_create = EXCLUDED.date_create,
			timestamp = EXCLUDED.timestamp,
				ref_point_type_id = EXCLUDED.ref_point_type_id,
				desc_ru = EXCLUDED.desc_ru,
				extra_desc_ru = EXCLUDED.extra_desc_ru,
				desc_kk = EXCLUDED.desc_kk,
				extra_desc_kk = EXCLUDED.extra_desc_kk,
				sum1 = EXCLUDED.sum1,
			supply_date_ru = EXCLUDED.supply_date_ru,
			prepayment = EXCLUDED.prepayment,
			ref_justification_id = EXCLUDED.ref_justification_id,
			ref_amendment_agreem_type_id = EXCLUDED.ref_amendment_agreem_type_id,
			createdin_act_id = EXCLUDED.createdin_act_id,
			is_active = EXCLUDED.is_active,
			active_act_id = EXCLUDED.active_act_id,
			is_deleted = EXCLUDED.is_deleted,
			pln_point_year = EXCLUDED.pln_point_year,
			ref_amendm_agreem_justif_id = EXCLUDED.ref_amendm_agreem_justif_id;
	`
}
