package contract

type Plan struct {
	ID                       int64   `json:"id"                       db:"id"`
	ContractID               int64   `json:"contractId"               db:"contract_id"`
	RootrecordID             int64   `json:"rootrecordId"             db:"rootrecord_id"`
	RefTradeMethodsID        int64   `json:"refTradeMethodsId"        db:"ref_trade_methods_id"`
	RefUnitsCode             string  `json:"refUnitsCode"             db:"ref_units_code"`
	CodeGu                   string  `json:"codeGu"                   db:"code_gu"`
	Count                    float64 `json:"count"                    db:"count"`
	Price                    float64 `json:"price"                    db:"price"`
	Amount                   float64 `json:"amount"                   db:"amount"`
	RefMonthsID              int64   `json:"refMonthsId"              db:"ref_months_id"`
	RefPlnPointStatusID      int64   `json:"refPlnPointStatusId"      db:"ref_pln_point_status_id"`
	RefSubjectTypeID         int64   `json:"refSubjectTypeId"         db:"ref_subject_type_id"`
	RefEnstruCode            string  `json:"refEnstruCode"            db:"ref_enstru_code"`
	RefEnstruID              int64   `json:"refEnstruId"              db:"ref_enstru_id"`
	DateCreate               string  `json:"dateCreate"               db:"date_create"`
	Timestamp                string  `json:"timestamp"                db:"timestamp"`
	RefPointTypeID           int64   `json:"refPointTypeId"           db:"ref_point_type_id"`
	DescRu                   string  `json:"descRu"                   db:"desc_ru"`
	ExtraDescRu              string  `json:"extraDescRu"              db:"extra_desc_ru"`
	DescKk                   string  `json:"descKk"                   db:"desc_kk"`
	ExtraDescKk              string  `json:"extraDescKk"              db:"extra_desc_kk"`
	Sum1                     float64 `json:"sum1"                     db:"sum1"`
	SupplyDateRu             string  `json:"supplyDateRu"             db:"supply_date_ru"`
	Prepayment               float64 `json:"prepayment"               db:"prepayment"`
	RefJustificationID       int64   `json:"refJustificationId"       db:"ref_justification_id"`
	RefAmendmentAgreemTypeID int64   `json:"refAmendmentAgreemTypeId" db:"ref_amendment_agreem_type_id"`
	CreatedinActID           int64   `json:"createdinActId"           db:"createdin_act_id"`
	IsActive                 int     `json:"isActive"                 db:"is_active"`
	ActiveActID              int64   `json:"activeActId"              db:"active_act_id"`
	IsDeleted                int     `json:"isDeleted"                db:"is_deleted"`
	PlnPointYear             int     `json:"plnPointYear"             db:"pln_point_year"`
	RefAmendmAgreemJustifID  int64   `json:"refAmendmAgreemJustifId"  db:"ref_amendm_agreem_justif_id"`
}

// Sanitize cleans all string fields by removing null bytes and invalid UTF-8 sequences.
// This prevents PostgreSQL errors when inserting data from external APIs.
func (p *Plan) Sanitize() {
	p.RefUnitsCode = sanitizeUTF8String(p.RefUnitsCode)
	p.CodeGu = sanitizeUTF8String(p.CodeGu)
	p.RefEnstruCode = sanitizeUTF8String(p.RefEnstruCode)
	p.DateCreate = sanitizeUTF8String(p.DateCreate)
	p.Timestamp = sanitizeUTF8String(p.Timestamp)
	p.DescRu = sanitizeUTF8String(p.DescRu)
	p.ExtraDescRu = sanitizeUTF8String(p.ExtraDescRu)
	p.DescKk = sanitizeUTF8String(p.DescKk)
	p.ExtraDescKk = sanitizeUTF8String(p.ExtraDescKk)
	p.SupplyDateRu = sanitizeUTF8String(p.SupplyDateRu)
}
