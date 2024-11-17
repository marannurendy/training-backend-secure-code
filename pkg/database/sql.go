package database

import (
	"database/sql"
	"fmt"
	"gin-root/configs"

	_ "github.com/denisenkom/go-mssqldb"
)

func ConnectSQL(cfg configs.SqlConfig) (*sql.DB, error) {
	dsn := fmt.Sprintf("sqlserver://%s:%s@%s:%s?database=%s&connection+timeout=90&dial+timeout=60", cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DBName)

	fmt.Println(dsn)

	db, err := sql.Open("sqlserver", dsn)
	if err != nil {
		return nil, err
	}

	if err = db.Ping(); err != nil {
		return nil, err
	}

	fmt.Println("Connected to SQL Server")
	return db, nil
}
