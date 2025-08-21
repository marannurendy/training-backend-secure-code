package route

import (
	"gin-root/docs"
	"gin-root/internal/controller"

	"github.com/gin-gonic/gin"
	ginSwagger "github.com/swaggo/gin-swagger"

	swaggerfiles "github.com/swaggo/files"
)

func SetupRouter(membershipCtrl *controller.MembershipController, loanCtrl *controller.LoanController, bookCtrl *controller.BookController) *gin.Engine {
	r := gin.Default()

	docs.SwaggerInfo.BasePath = "/api/v1"
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))

	v1 := r.Group("/api/v1")
	{
		// Admin: create membership
		memberships := v1.Group("/memberships")
		{
			memberships.POST("/", membershipCtrl.CreateMembership)
		}

		// User: borrow book
		loans := v1.Group("/loans")
		{
			loans.POST("/", loanCtrl.BorrowBook)
			loans.GET("", loanCtrl.GetAllLoans)
			// loans.PUT("/:id/return", loanCtrl.ReturnBook)
			// loans.GET("/overdue", loanCtrl.ListOverdue)
		}

		// Books
		books := v1.Group("/books")
		{
			books.POST("", bookCtrl.CreateBook)
			books.GET("", bookCtrl.GetBooks)
			books.PUT("/:id", bookCtrl.UpdateBook)
			books.DELETE("/:id", bookCtrl.DeleteBook)
		}

		// Users
		// user := v1.Group("/users")
		// {
		// 	user.GET("/:id/loans", loanCtrl.GetUserLoans) // NEW: history user sendiri (termasuk denda)
		// }
	}

	return r
}
