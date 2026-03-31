package model

import "time"

type Paste struct {
	Id        string    `json:"id,omitempty"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json: "createdAt,omitempty"`
}
