package controller

import (
	"gin-root/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type LoanController struct {
	service service.LoanService
}

func NewLoanController(s service.LoanService) *LoanController {
	return &LoanController{service: s}
}

// BorrowBook godoc
// @Summary Borrow a book
// @Tags Loans
// @Accept json
// @Produce json
// @Param body body model.BorrowRequest true "Borrow request"
// @Success 201 {object} map[string]interface{} "Loan created"
// @Failure 400 {object} map[string]string "Invalid request"
// @Failure 409 {object} map[string]string "Book already borrowed"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /loans [post]
func (c *LoanController) BorrowBook(ctx *gin.Context) {
	var req struct {
		UserID string `json:"user_id" binding:"required"`
		BookID string `json:"book_id" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	loan, err := c.service.BorrowBook(ctx, req.UserID, req.BookID)
	if err != nil {
		ctx.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, loan)
}

// @Summary Get all loan history
// @Tags Loans
// @Produce json
// @Success 200 {array} map[string]interface{}
// @Router /loans [get]
func (c *LoanController) GetAllLoans(ctx *gin.Context) {
	loans, err := c.service.GetAllLoans(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, loans)
}

// @Summary Return a book & calculate fine
// @Tags Loans
// @Accept json
// @Produce json
// @Param id path string true "Loan ID"
// @Param body body model.ReturnRequest false "Return payload (optional return_at)"
// @Success 200 {object} model.Loan
// @Failure 400 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Router /loans/{id}/return [put]
// func (c *LoanController) ReturnBook(ctx *gin.Context) {
//   id := ctx.Param("id")
//   var req model.ReturnRequest
//   if err := ctx.ShouldBindJSON(&req); err != nil && err.Error() != "EOF" {
//     ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
//     return
//   }
//   // validasi optional return_at (ISO time)
//   if req.ReturnAt != nil && req.ReturnAt.IsZero() {
//     ctx.JSON(http.StatusBadRequest, gin.H{"error":"invalid return_at"})
//     return
//   }
//   loan, err := c.service.(ctx, id, req.ReturnAt)
//   if err != nil {
//     ctx.JSON(http.StatusConflict, gin.H{"error": err.Error()})
//     return
//   }
//   ctx.JSON(http.StatusOK, loan)
// }
