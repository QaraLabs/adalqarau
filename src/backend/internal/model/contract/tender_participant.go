package contract

import (
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
)

// TenderParticipant represents a supplier who submitted an application for a tender.
type TenderParticipant struct {
	ID               int64           `json:"id"               db:"id"`
	TrdBuyID         int64           `json:"buyId"            db:"trd_buy_id"`
	SupplierID       int64           `json:"supplierId"       db:"supplier_id"`
	SupplierBIN      string          `json:"supplierBinIin"   db:"supplier_bin"`
	SupplierName     string          `json:"supplierName"     db:"supplier_name"`
	SupplierFullName string          `json:"supplierFullName" db:"supplier_full_name"`
	DateApply        string          `json:"dateApply"        db:"date_apply"`
	IsDeleted        int             `json:"isDeleted"        db:"is_deleted"`
	CreatedAt        time.Time       `json:"createdAt"        db:"created_at"`
	Supplier         company.Company `json:"Supplier"         db:"-"`
}

// TrdAppResponse represents the GraphQL response for tender applications.
type TrdAppResponse struct {
	TrdApp []TenderParticipant `json:"TrdApp"`
}
