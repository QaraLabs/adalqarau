package contract

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	sq "github.com/Masterminds/squirrel"
)

func (r *Repository) InsertContractPlan(ctx context.Context, contractID int64, plan models.Plan) error {
	insertBuilder := sq.Insert("contract_plans").Columns(
		"id",
		"contract_id",
		"rootrecord_id",
		"ref_trade_methods_id",
		"ref_units_code",
		"code_gu",
		"count",
		"price",
		"amount",
		"ref_months_id",
		"ref_pln_point_status_id",
		"ref_subject_type_id",
		"ref_enstru_code",
		"ref_enstru_id",
		"date_create",
		"timestamp",
		"ref_point_type_id",
		"desc_ru",
		"extra_desc_ru",
		"sum1",
		"supply_date_ru",
		"prepayment",
		"ref_justification_id",
		"ref_amendment_agreem_type_id",
		"createdin_act_id",
		"is_active",
		"active_act_id",
		"is_deleted",
		"pln_point_year",
		"ref_amendm_agreem_justif_id",
	).Values(
		plan.ID,
		contractID,
		plan.RootrecordID,
		plan.RefTradeMethodsId,
		plan.RefUnitsCode,
		plan.CodeGu,
		plan.Count,
		plan.Price,
		plan.Amount,
		plan.RefMonthsId,
		plan.RefPlnPointStatusId,
		plan.RefSubjectTypeId,
		plan.RefEnstruCode,
		plan.RefEnstruId,
		plan.DateCreate,
		plan.Timestamp,
		plan.RefPointTypeId,
		plan.DescRu,
		plan.ExtraDescRu,
		plan.Sum1,
		plan.SupplyDateRu,
		plan.Prepayment,
		plan.RefJustificationId,
		plan.RefAmendmentAgreemTypeId,
		plan.CreatedinActId,
		plan.IsActive,
		plan.ActiveActId,
		plan.IsDeleted,
		plan.PlnPointYear,
		plan.RefAmendmAgreemJustifId,
	).Suffix(`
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
	`)

	query, args, err := insertBuilder.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return err
	}

	_, err = r.pool.Exec(ctx, query, args...)
	return err
}
