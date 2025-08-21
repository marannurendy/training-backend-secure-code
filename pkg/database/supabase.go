package database

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

var DB *sql.DB

func InitPostgres() (*sqlx.DB, error) {
	dsn := "postgresql://postgres.dthwbtpmraxwxbqdurzu:Jakarta2025!!@aws-1-ap-southeast-1.pooler.supabase.com:6543/postgres"
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal("failed to connect supabase:", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal("failed to ping supabase:", err)
	}

	fmt.Println("Connected to Supabase Postgres ✅")
	return sqlx.Connect("postgres", dsn)
}
