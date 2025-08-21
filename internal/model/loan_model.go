package model

import "time"

type Loan struct {
	ID                   string     `json:"id"`
	UserID               string     `json:"user_id"`
	BookID               string     `json:"book_id"`
	BorrowedAt           time.Time  `json:"borrowed_at"`
	DueDate              *time.Time `json:"due_date,omitempty"`
	ReturnedAt           *time.Time `json:"returned_at,omitempty"`
	FineAmount           int        `json:"fine_amount"`
	CurrentEstimatedFine *int       `json:"current_estimated_fine,omitempty"`
}

type ReturnRequest struct {
	ReturnAt *time.Time `json:"return_at,omitempty"` // kalau kosong, pakai NOW()
}

type LoanView struct { // untuk list/history
	ID         string     `json:"id"`
	UserID     string     `json:"user_id"`
	BookID     string     `json:"book_id"`
	BorrowedAt time.Time  `json:"borrowed_at"`
	DueDate    *time.Time `json:"due_date,omitempty"`
	ReturnedAt *time.Time `json:"returned_at,omitempty"`
	FineAmount int        `json:"fine_amount"`
	// untuk overdue aktif, kita bisa tampilkan current_estimated_fine (tanpa menulis ke DB)
	CurrentEstimatedFine *int `json:"current_estimated_fine,omitempty"`
}
