package models

import "time"

type Division struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	BnName    *string    `db:"bn_name" json:"bn_name"`
	URL       *string    `json:"url"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`

	Districts []District `model:"has_many" json:"districts,omitzero"`
}
