package main

import (
	"gin-root/configs"
	"gin-root/internal/router"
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

	sqlDB, err := database.ConnectSQL(cfg.SqlConfig)
	if err != nil {
		log.Fatalf("Error connection to sql: %v", err)
	}
	defer sqlDB.Close()

	mysqlDB, err := database.ConnectMySQL(cfg.MySqlConfig)
	if err != nil {
		log.Fatalf("Error connection to sql: %v", err)
	}
	defer mysqlDB.Close()

	r := router.SetupRouter()
	log.Fatal(r.Run(":" + cfg.ServerPort))
}
