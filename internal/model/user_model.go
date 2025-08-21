package model

import "time"

type BorrowRequest struct {
	UserID  string     `json:"user_id" binding:"required"`
	BookID  string     `json:"book_id" binding:"required"`
	DueDate *time.Time `json:"due_date,omitempty"`
}

type User struct {
	ID        string    `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Email     string    `json:"email" db:"email"`
	Role      string    `json:"role" db:"role"` // "ADMIN" or "USER"
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}
