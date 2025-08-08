package company

import (
	pb_shared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
)

type Company struct {
	PID                 int64  `json:"pid"                 db:"pid"                   yaml:"pid"`
	BIN                 string `json:"bin"                 db:"bin"                   yaml:"bin"`
	IIN                 string `json:"iin"                 db:"iin"                   yaml:"iin"`
	INN                 string `json:"inn"                 db:"inn"                   yaml:"inn"`
	UNP                 string `json:"unp"                 db:"unp"                   yaml:"unp"`
	NameRu              string `json:"nameRu"              db:"name_ru"               yaml:"name_ru"`
	FullNameRu          string `json:"fullNameRu"          db:"full_name_ru"          yaml:"full_name_ru"`
	Email               string `json:"email"               db:"email"                 yaml:"email"`
	Phone               string `json:"phone"               db:"phone"                 yaml:"phone"`
	Website             string `json:"website"             db:"website"               yaml:"website"`
	CountryCode         string `json:"countryCode"         db:"country_code"          yaml:"country_code"`
	Qvazi               int    `json:"qvazi"               db:"qvazi"                 yaml:"qvazi"`
	Customer            int    `json:"customer"            db:"customer"              yaml:"customer"`
	Organizer           int    `json:"organizer"           db:"organizer"             yaml:"organizer"`
	MarkNationalCompany int    `json:"markNationalCompany" db:"mark_national_company" yaml:"mark_national_company"`
	Year                int    `json:"year"                db:"year"                  yaml:"year"`
	Supplier            int    `json:"supplier"            db:"supplier"              yaml:"supplier"`
	TypeSupplier        int    `json:"typeSupplier"        db:"type_supplier"         yaml:"type_supplier"`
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
