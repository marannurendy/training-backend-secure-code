package controller

import (
	"gin-root/internal/model"
	"gin-root/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type BookController struct {
	service service.BookService
}

func NewBookController(s service.BookService) *BookController {
	return &BookController{service: s}
}

// @Summary Create Book
// @Tags Books
// @Accept json
// @Produce json
// @Param body body model.BookRequest true "Book request"
// @Success 201 {object} model.Book
// @Router /books [post]
func (c *BookController) CreateBook(ctx *gin.Context) {
	var req model.BookRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	book, err := c.service.CreateBook(ctx, req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusCreated, book)
}

// @Summary Get all books
// @Tags Books
// @Produce json
// @Success 200 {array} model.Book
// @Router /books [get]
func (c *BookController) GetBooks(ctx *gin.Context) {
	books, err := c.service.GetBooks(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, books)
}

// @Summary Update book by ID
// @Tags Books
// @Accept json
// @Produce json
// @Param id path string true "Book ID"
// @Param body body model.Book true "Book data"
// @Success 200 {object} model.Book
// @Router /books/{id} [put]
func (c *BookController) UpdateBook(ctx *gin.Context) {
	id := ctx.Param("id")
	var req model.Book
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	book, err := c.service.UpdateBook(ctx, id, req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, book)
}

// @Summary Delete book by ID
// @Tags Books
// @Param id path string true "Book ID"
// @Success 204
// @Router /books/{id} [delete]
func (c *BookController) DeleteBook(ctx *gin.Context) {
	id := ctx.Param("id")
	if err := c.service.DeleteBook(ctx, id); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.Status(http.StatusNoContent)
}
