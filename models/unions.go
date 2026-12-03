package models

import "time"

type Union struct {
	ID        int64      `json:"id"`
	UpazilaID int64      `json:"upazila_id"`
	Name      string     `json:"name"`
	BnName    *string    `db:"bn_name" json:"bn_name"`
	URL       *string    `json:"url"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`

	Upazila *Upazila `model:"belongs_to" json:"upazila,omitzero"`
}
