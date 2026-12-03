package models

import "time"

type District struct {
	ID         int64      `json:"id"`
	DivisionID int64      `json:"division_id"`
	Name       string     `json:"name"`
	BnName     *string    `db:"bn_name" json:"bn_name"`
	Lat        *string    `json:"lat"`
	Lon        *string    `json:"lon"`
	URL        *string    `json:"url"`
	CreatedAt  *time.Time `json:"created_at"`
	UpdatedAt  *time.Time `json:"updated_at"`

	Division    *Division    `model:"belongs_to" json:"division,omitzero"`
	Upazilas    []Upazila    `model:"has_many" json:"upazilas,omitzero"`
	PostOffices []PostOffice `model:"has_many" json:"post_offices,omitzero"`
}
