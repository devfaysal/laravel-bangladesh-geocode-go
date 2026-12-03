package models

import "time"

type PostOffice struct {
	ID         int64      `json:"id"`
	DistrictID int64      `json:"district_id"`
	Thana      string     `json:"thana"`
	ThanaBn    string     `db:"thana_bn" json:"thana_bn"`
	Name       string     `json:"name"`
	BnName     string     `db:"bn_name" json:"bn_name"`
	PostCode   string     `json:"post_code"`
	CreatedAt  *time.Time `json:"created_at"`
	UpdatedAt  *time.Time `json:"updated_at"`

	District *District `model:"belongs_to" json:"district,omitzero"`
}
