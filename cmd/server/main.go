package main

import (
	"gin-root/configs"
	"gin-root/internal/controller"
	"gin-root/internal/repository"
	route "gin-root/internal/router"
	"gin-root/internal/service"
	"gin-root/pkg/database"
	"log"
)

// @title My Gin API
// @version 1.0
// @description This is a sample server for a Gin API.
// @termsOfService http://swagger.io/terms/
// @contact.name API Support
// @contact.url http://www.example.com/support
// @contact.email support@example.com
// @license.name MIT
// @license.url https://opensource.org/licenses/MIT
// @host localhost:8080
// @BasePath /api/v1
func main() {
	cfg, err := configs.LoadConfig()
	if err != nil {
		log.Fatalf("Error loading config : %v", err)
	}

	// connect supabase postgres
	db, err := database.InitPostgres()
	if err != nil {
		log.Fatal("cannot connect to db:", err)
	}

	// repo
	membershipRepo := repository.NewMembershipRepository(db)
	loanRepo := repository.NewLoanRepository(db)
	bookRepo := repository.NewBookRepository(db)

	// service
	membershipService := service.NewMembershipService(membershipRepo)
	loanService := service.NewLoanService(loanRepo)
	bookService := service.NewBookService(bookRepo)

	// controller
	membershipCtrl := controller.NewMembershipController(membershipService)
	loanCtrl := controller.NewLoanController(loanService)
	bookCtrl := controller.NewBookController(bookService)

	// route
	r := route.SetupRouter(membershipCtrl, loanCtrl, bookCtrl)

	// run server
	log.Printf("Server running on port %s", cfg.ServerPort)
	if err := r.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
