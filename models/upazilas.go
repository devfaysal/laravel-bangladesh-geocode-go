package models

import "time"

type Upazila struct {
	ID         int64      `json:"id"`
	DistrictID int64      `json:"district_id"`
	Name       string     `json:"name"`
	BnName     *string    `db:"bn_name" json:"bn_name"`
	URL        *string    `json:"url"`
	CreatedAt  *time.Time `json:"created_at"`
	UpdatedAt  *time.Time `json:"updated_at"`

	District *District `model:"belongs_to" json:"district,omitzero"`
	Unions   []Union   `model:"has_many" json:"unions,omitzero"`
}
