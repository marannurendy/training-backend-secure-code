package repository

import (
	"context"
	"database/sql"
	"errors"
	"gin-root/internal/model"
	"time"

	"github.com/jmoiron/sqlx"
)

var (
	ErrLoanNotFound    = errors.New("loan not found")
	ErrAlreadyReturned = errors.New("loan already returned")
)

type LoanRepository interface {
	Borrow(ctx context.Context, l *model.Loan) error
	IsBookBorrowed(ctx context.Context, bookID string) (bool, error)
	GetAllLoans(ctx context.Context) ([]model.Loan, error)
	GetByUser(ctx context.Context, userID string) ([]model.Loan, error)
	GetLoanForUpdate(ctx context.Context, tx *sqlx.Tx, loanID string) (*model.Loan, error)
	GetBookStatusForUpdate(ctx context.Context, tx *sqlx.Tx, bookID string) (string, error)
	MarkReturned(ctx context.Context, tx *sqlx.Tx, loanID string, returnedAt time.Time, fine int) error
	UpdateBookStatus(ctx context.Context, tx *sqlx.Tx, bookID string, status string) error
	ListOverdue(ctx context.Context, now time.Time) ([]model.Loan, error)
}

type loanRepository struct {
	db *sqlx.DB
}

func NewLoanRepository(db *sqlx.DB) LoanRepository {
	return &loanRepository{db: db}
}

func (r *loanRepository) Borrow(ctx context.Context, l *model.Loan) error {
	q := `INSERT INTO loans (user_id, book_id, borrowed_at, due_date, fine_amount)
        VALUES ($1, $2, NOW(), $3, 0)
        RETURNING id, borrowed_at, due_date, returned_at, fine_amount`
	row := r.db.QueryRowContext(ctx, q, l.UserID, l.BookID, l.DueDate)
	if err := row.Scan(&l.ID, &l.BorrowedAt, &l.DueDate, &l.ReturnedAt, &l.FineAmount); err != nil {
		return err
	}
	return nil
}

func (r *loanRepository) IsBookBorrowed(ctx context.Context, bookID string) (bool, error) {
	var count int
	err := r.db.GetContext(ctx, &count,
		`SELECT COUNT(*) FROM loans WHERE book_id=$1 AND returned_at IS NULL`, bookID)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *loanRepository) GetAllLoans(ctx context.Context) ([]model.Loan, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id,user_id,book_id,borrowed_at,due_date,returned_at,fine_amount
                                       FROM loans ORDER BY borrowed_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Loan
	for rows.Next() {
		var l model.Loan
		if err := rows.Scan(&l.ID, &l.UserID, &l.BookID, &l.BorrowedAt, &l.DueDate, &l.ReturnedAt, &l.FineAmount); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, nil
}

func (r *loanRepository) GetByUser(ctx context.Context, userID string) ([]model.Loan, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id,user_id,book_id,borrowed_at,due_date,returned_at,fine_amount
                                       FROM loans WHERE user_id=$1 ORDER BY borrowed_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Loan
	for rows.Next() {
		var l model.Loan
		if err := rows.Scan(&l.ID, &l.UserID, &l.BookID, &l.BorrowedAt, &l.DueDate, &l.ReturnedAt, &l.FineAmount); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, nil
}

func (r *loanRepository) GetLoanForUpdate(ctx context.Context, tx *sqlx.Tx, loanID string) (*model.Loan, error) {
	q := `SELECT id,user_id,book_id,borrowed_at,due_date,returned_at,fine_amount
        FROM loans WHERE id=$1 FOR UPDATE`
	var l model.Loan
	err := tx.QueryRowContext(ctx, q, loanID).
		Scan(&l.ID, &l.UserID, &l.BookID, &l.BorrowedAt, &l.DueDate, &l.ReturnedAt, &l.FineAmount)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrLoanNotFound
	}
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func (r *loanRepository) GetBookStatusForUpdate(ctx context.Context, tx *sqlx.Tx, bookID string) (string, error) {
	q := `SELECT status FROM books WHERE id=$1 FOR UPDATE`
	var status string
	err := tx.QueryRowContext(ctx, q, bookID).Scan(&status)
	if err != nil {
		return "", err
	}
	return status, nil
}

func (r *loanRepository) MarkReturned(ctx context.Context, tx *sqlx.Tx, loanID string, returnedAt time.Time, fine int) error {
	_, err := tx.ExecContext(ctx, `UPDATE loans SET returned_at=$1, fine_amount=$2 WHERE id=$3`, returnedAt, fine, loanID)
	return err
}

func (r *loanRepository) UpdateBookStatus(ctx context.Context, tx *sqlx.Tx, bookID string, status string) error {
	_, err := tx.ExecContext(ctx, `UPDATE books SET status=$1, updated_at=NOW() WHERE id=$2`, status, bookID)
	return err
}

func (r *loanRepository) ListOverdue(ctx context.Context, now time.Time) ([]model.Loan, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id,user_id,book_id,borrowed_at,due_date,returned_at,fine_amount
                                       FROM loans
                                       WHERE returned_at IS NULL AND due_date IS NOT NULL AND due_date < $1
                                       ORDER BY due_date ASC`, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Loan
	for rows.Next() {
		var l model.Loan
		if err := rows.Scan(&l.ID, &l.UserID, &l.BookID, &l.BorrowedAt, &l.DueDate, &l.ReturnedAt, &l.FineAmount); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, nil
}
