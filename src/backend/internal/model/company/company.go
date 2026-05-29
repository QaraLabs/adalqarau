package company

import (
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
)

type Company struct {
	PID                 int64  `json:"pid"                 db:"pid"`
	BIN                 string `json:"bin"                 db:"bin"`
	IIN                 string `json:"iin"`
	INN                 string `json:"inn"`
	UNP                 string `json:"unp"`
	NameRu              string `json:"nameRu"              db:"name_ru"`
	FullNameRu          string `json:"fullNameRu"          db:"full_name_ru"`
	NameKk              string `json:"nameKk"              db:"name_kk"`
	FullNameKk          string `json:"fullNameKk"          db:"full_name_kk"`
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

func (c *Company) ToProtoCustomer() *pbshared.Customer {
	return &pbshared.Customer{
		Pid:        c.PID,
		Bin:        c.BIN,
		Name:       c.NameRu,
		FullName:   c.FullNameRu,
		NameKk:     c.NameKk,
		FullNameKk: c.FullNameKk,
	}
}

func (c *Company) ToProtoSupplier() *pbshared.Supplier {
	return &pbshared.Supplier{
		Pid:        c.PID,
		Bin:        c.BIN,
		Name:       c.NameRu,
		FullName:   c.FullNameRu,
		NameKk:     c.NameKk,
		FullNameKk: c.FullNameKk,
	}
}
