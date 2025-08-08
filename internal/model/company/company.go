package company

import (
	pb_shared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
)

type Company struct {
	PID                 int64  `json:"pid"                 db:"pid"`
	BIN                 string `json:"bin"                 db:"bin"`
	IIN                 string `json:"iin"`
	INN                 string `json:"inn"`
	UNP                 string `json:"unp"`
	NameRu              string `json:"nameRu"              db:"name_ru"`
	FullNameRu          string `json:"fullNameRu"          db:"full_name_ru"`
	Email               string `json:"email"               db:"email"`
	Phone               string `json:"phone"               db:"phone"`
	Website             string `json:"website"             db:"website"`
	CountryCode         string `json:"countryCode"         db:"country_code"`
	Qvazi               int    `json:"qvazi"               db:"qvazi"`
	Customer            int    `json:"customer"            db:"customer"`
	Organizer           int    `json:"organizer"           db:"organizer"`
	MarkNationalCompany int    `json:"markNationalCompany" db:"mark_national_company"`
	Year                int    `json:"year"                db:"year"`
	Supplier            int    `json:"supplier"            db:"supplier"`
	TypeSupplier        int    `json:"typeSupplier"        db:"type_supplier"`
}

func (c *Company) ToProtoCustomer() *pb_shared.Customer {
	return &pb_shared.Customer{
		Pid:      c.PID,
		Bin:      c.BIN,
		Name:     c.NameRu,
		FullName: c.FullNameRu,
	}
}

func (c *Company) ToProtoSupplier() *pb_shared.Supplier {
	return &pb_shared.Supplier{
		Pid:      c.PID,
		Bin:      c.BIN,
		Name:     c.NameRu,
		FullName: c.FullNameRu,
	}
}
