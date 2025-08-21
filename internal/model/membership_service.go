package model

import "time"

type MembershipRequest struct {
	UserID string `json:"user_id" binding:"required"`
}

type Membership struct {
	ID        string    `json:"id" db:"id"`
	UserID    string    `json:"user_id" db:"user_id"`
	CardID    string    `json:"card_id" db:"card_id"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}
