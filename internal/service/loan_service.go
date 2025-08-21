package service

import (
	"context"
	"database/sql"
	"errors"
	"gin-root/internal/model"
	"gin-root/internal/repository"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

const (
	finePerDay      = 10000
	fineCapPerMonth = 70000
	defaultLoanDays = 14 // bisa ambil dari config/env
)

type LoanService interface {
	BorrowBook(ctx context.Context, userID, bookID string) (*model.Loan, error)
	GetAllLoans(ctx context.Context) ([]model.Loan, error)
}

type loanService struct {
	repo repository.LoanRepository
	db   *sqlx.DB
}

func NewLoanService(repo repository.LoanRepository) LoanService {
	return &loanService{repo: repo}
}

func (s *loanService) BorrowBook(ctx context.Context, userID, bookID string) (*model.Loan, error) {
	// cek apakah buku sedang dipinjam
	isBorrowed, err := s.repo.IsBookBorrowed(ctx, bookID)
	if err != nil {
		return nil, err
	}
	if isBorrowed {
		return nil, errors.New("buku sedang dipinjam")
	}

	loan := &model.Loan{
		ID:         uuid.NewString(),
		UserID:     userID,
		BookID:     bookID,
		BorrowedAt: time.Now(),
	}
	err = s.repo.Borrow(ctx, loan)
	if err != nil {
		return nil, err
	}
	return loan, nil
}

func (s *loanService) GetAllLoans(ctx context.Context) ([]model.Loan, error) {
	return s.repo.GetAllLoans(ctx)
}

func (s *loanService) GetUserLoans(ctx context.Context, userID string) ([]model.Loan, error) {
	loans, err := s.repo.GetByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	// tambahkan CurrentEstimatedFine untuk yang belum dikembalikan
	now := time.Now()
	out := make([]model.Loan, 0, len(loans))
	for _, l := range loans {
		if l.ReturnedAt == nil && l.DueDate != nil && now.After(*l.DueDate) {
			est := calcFine(*l.DueDate, now)
			lv := l
			lv.CurrentEstimatedFine = &est
			out = append(out, lv)
			continue
		}
		out = append(out, l)
	}
	return out, nil
}

func (s *loanService) ReturnBook(ctx context.Context, loanID string, returnAt *time.Time) (*model.Loan, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	// lock loan row
	l, err := s.repo.GetLoanForUpdate(ctx, &sqlx.Tx{}, loanID)
	if err != nil {
		return nil, err
	}
	if l.ReturnedAt != nil {
		return nil, repository.ErrAlreadyReturned
	}

	// lock book row (to set available)
	if _, err := s.repo.GetBookStatusForUpdate(ctx, &sqlx.Tx{}, l.BookID); err != nil {
		return nil, err
	}

	rt := time.Now()
	if returnAt != nil {
		rt = *returnAt
	}

	// hitung denda (jika telat)
	fine := 0
	if l.DueDate != nil && rt.After(*l.DueDate) {
		fine = calcFine(*l.DueDate, rt)
	}

	// update loan & book
	if err := s.repo.MarkReturned(ctx, &sqlx.Tx{}, l.ID, rt, fine); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateBookStatus(ctx, &sqlx.Tx{}, l.BookID, "available"); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	// refresh view
	l.ReturnedAt = &rt
	l.FineAmount = fine
	return l, nil
}

func calcFine(due time.Time, end time.Time) int {
	if !end.After(due) {
		return 0
	}
	overdueDays := int(end.Sub(due).Hours() / 24)
	if overdueDays <= 0 {
		return 0
	}
	fine := 0
	remaining := overdueDays
	for remaining > 0 {
		take := remaining
		if take > 30 {
			take = 30
		} // satu blok "bulan"
		block := take * finePerDay
		if block > fineCapPerMonth {
			block = fineCapPerMonth
		}
		fine += block
		remaining -= take
	}
	return fine
}
