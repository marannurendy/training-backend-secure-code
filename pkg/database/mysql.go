package database

import (
	"database/sql"
	"fmt"
	"gin-root/configs"

	_ "github.com/go-sql-driver/mysql"
)

func ConnectMySQL(cfg configs.MySqlConfig) (*sql.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s", cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DBName)

	fmt.Println(dsn)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	if err = db.Ping(); err != nil {
		return nil, err
	}

	fmt.Println("Connected to SingleStore")
	return db, nil
}
