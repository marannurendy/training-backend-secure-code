package service

import (
	"context"
	"gin-root/internal/model"
	"gin-root/internal/repository"
)

type BookService interface {
	CreateBook(ctx context.Context, req model.BookRequest) (*model.Book, error)
	GetBooks(ctx context.Context) ([]model.Book, error)
	GetBookByID(ctx context.Context, id string) (*model.Book, error)
	UpdateBook(ctx context.Context, id string, req model.Book) (*model.Book, error)
	DeleteBook(ctx context.Context, id string) error
}

type bookService struct {
	repo repository.BookRepository
}

func NewBookService(repo repository.BookRepository) BookService {
	return &bookService{repo}
}

func (s *bookService) CreateBook(ctx context.Context, req model.BookRequest) (*model.Book, error) {
	book := &model.Book{Title: req.Title, Author: req.Author}
	if err := s.repo.Create(ctx, book); err != nil {
		return nil, err
	}
	return book, nil
}

func (s *bookService) GetBooks(ctx context.Context) ([]model.Book, error) {
	return s.repo.FindAll(ctx)
}

func (s *bookService) GetBookByID(ctx context.Context, id string) (*model.Book, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *bookService) UpdateBook(ctx context.Context, id string, req model.Book) (*model.Book, error) {
	book := &model.Book{ID: id, Title: req.Title, Author: req.Author, Status: req.Status}
	if err := s.repo.Update(ctx, book); err != nil {
		return nil, err
	}
	return book, nil
}

func (s *bookService) DeleteBook(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
