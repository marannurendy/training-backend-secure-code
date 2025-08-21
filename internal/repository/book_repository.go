package repository

import (
	"context"
	"gin-root/internal/model"

	"github.com/jmoiron/sqlx"
)

type BookRepository interface {
	Create(ctx context.Context, book *model.Book) error
	FindAll(ctx context.Context) ([]model.Book, error)
	FindByID(ctx context.Context, id string) (*model.Book, error)
	Update(ctx context.Context, book *model.Book) error
	Delete(ctx context.Context, id string) error
}

type bookRepository struct {
	db *sqlx.DB
}

func NewBookRepository(db *sqlx.DB) BookRepository {
	return &bookRepository{db}
}

func (r *bookRepository) Create(ctx context.Context, book *model.Book) error {
	query := `INSERT INTO books (title, author, status) VALUES ($1, $2, 'available') RETURNING id, created_at, updated_at`
	return r.db.QueryRowContext(ctx, query, book.Title, book.Author).
		Scan(&book.ID, &book.CreatedAt, &book.UpdatedAt)
}

func (r *bookRepository) FindAll(ctx context.Context) ([]model.Book, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, title, author, status, created_at, updated_at FROM books`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var books []model.Book
	for rows.Next() {
		var b model.Book
		if err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.Status, &b.CreatedAt, &b.UpdatedAt); err != nil {
			return nil, err
		}
		books = append(books, b)
	}
	return books, nil
}

func (r *bookRepository) FindByID(ctx context.Context, id string) (*model.Book, error) {
	var b model.Book
	err := r.db.QueryRowContext(ctx, `SELECT id, title, author, status, created_at, updated_at FROM books WHERE id=$1`, id).
		Scan(&b.ID, &b.Title, &b.Author, &b.Status, &b.CreatedAt, &b.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *bookRepository) Update(ctx context.Context, book *model.Book) error {
	query := `UPDATE books SET title=$1, author=$2, status=$3, updated_at=NOW() WHERE id=$4 RETURNING updated_at`
	return r.db.QueryRowContext(ctx, query, book.Title, book.Author, book.Status, book.ID).
		Scan(&book.UpdatedAt)
}

func (r *bookRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM books WHERE id=$1`, id)
	return err
}
