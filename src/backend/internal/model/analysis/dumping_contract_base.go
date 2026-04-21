package analysis

import (
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
)

// DumpingContractBase contains common fields and methods for dumping contracts.
type DumpingContractBase struct {
	ID                int64     `json:"id"                           db:"id"`
	ContractNumberSys string    `json:"contract_number_sys"          db:"contract_number_sys"`
	DumpingPercentage float64   `json:"dumping_percentage"           db:"dumping_percentage"`
	TotalPlannedSum   float64   `json:"total_planned_sum"            db:"total_planned_sum"`
	TotalContractSum  float64   `json:"total_contract_sum"           db:"total_contract_sum"`
	FaktTradeName     string    `json:"fakt_trade_name"              db:"fakt_trade_name"`
	CustomerBIN       string    `json:"customer_bin"                 db:"customer_bin"`
	SupplierBIN       string    `json:"supplier_bin"                 db:"supplier_bin"`
	RegionID          int       `json:"region_id"                    db:"region_id"`
	Year              int       `json:"year"                         db:"year"`
	Status            int       `json:"status"                       db:"status"`
	Reason            string    `json:"reason,omitempty"             db:"reason"`
	AssignedTo        *string   `json:"assigned_to,omitempty"        db:"assigned_to"`
	AssignedToName    *string   `json:"assigned_to_name,omitempty"`
	CreatedAt         time.Time `json:"created_at,omitempty"         db:"created_at"`
	LastContractDate  *string   `json:"last_contract_date,omitempty" db:"last_contract_date"`

	Customer company.Company `json:"customer"`
	Supplier company.Company `json:"supplier"`
}

// GetID returns the contract ID.
func (d *DumpingContractBase) GetID() int64 { return d.ID }

// GetContractNumberSys returns the contract number system.
func (d *DumpingContractBase) GetContractNumberSys() string { return d.ContractNumberSys }

// GetDumpingPercentage returns the dumping percentage.
func (d *DumpingContractBase) GetDumpingPercentage() float64 { return d.DumpingPercentage }

// GetTotalPlannedSum returns the total planned sum.
func (d *DumpingContractBase) GetTotalPlannedSum() float64 { return d.TotalPlannedSum }

// GetTotalContractSum returns the total contract sum.
func (d *DumpingContractBase) GetTotalContractSum() float64 { return d.TotalContractSum }

// GetFaktTradeName returns the actual trade name.
func (d *DumpingContractBase) GetFaktTradeName() string { return d.FaktTradeName }

// GetCustomerBIN returns the customer BIN.
func (d *DumpingContractBase) GetCustomerBIN() string { return d.CustomerBIN }

// GetSupplierBIN returns the supplier BIN.
func (d *DumpingContractBase) GetSupplierBIN() string { return d.SupplierBIN }

// GetRegionID returns the region ID.
func (d *DumpingContractBase) GetRegionID() int { return d.RegionID }

// GetYear returns the year.
func (d *DumpingContractBase) GetYear() int { return d.Year }

// GetStatus returns the status.
func (d *DumpingContractBase) GetStatus() int { return d.Status }

// GetReason returns the reason.
func (d *DumpingContractBase) GetReason() string { return d.Reason }

// GetCreatedAt returns the creation date as string.
func (d *DumpingContractBase) GetCreatedAt() string { return d.CreatedAt.Format(time.RFC3339) }

// GetLastContractDate returns the last contract date.
func (d *DumpingContractBase) GetLastContractDate() *string {
	return d.LastContractDate
}
