package models

type Subject struct {
	ID     int    `json:"id" db:"id"`
	BIN    string `json:"bin" db:"bin"`
	IIN    string `json:"iin" db:"iin"`
	NameRU string `json:"nameRu" db:"name_ru"`
}
