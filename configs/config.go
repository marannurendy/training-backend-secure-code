package configs

import (
	"github.com/spf13/viper"
)

type Config struct {
	ServerPort  string
	SqlConfig   SqlConfig
	MySqlConfig MySqlConfig
	// MongoConfig MongoConfig
}

type SqlConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
}

type MySqlConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
}

// Tambah kalau ada dependency source db lain
// type MongoConfig struct {
//     URI      string
//     Database string
// }

func LoadConfig() (*Config, error) {
	viper.SetConfigFile(".env")
	err := viper.ReadInConfig()
	if err != nil {
		return nil, err
		// log.Fatalf("Error loading .env file: %v", err)
	}

	return &Config{
		ServerPort: viper.GetString("SERVER_PORT"),
		SqlConfig: SqlConfig{
			Host:     viper.GetString("DB_SQL_HOST"),
			Port:     viper.GetString("DB_SQL_PORT"),
			User:     viper.GetString("DB_SQL_USER"),
			Password: viper.GetString("DB_SQL_PASSWORD"),
			DBName:   viper.GetString("DB_SQL_NAME"),
		},
		MySqlConfig: MySqlConfig{
			Host:     viper.GetString("DB_SINGLESTORE_HOST"),
			Port:     viper.GetString("DB_SINGLESTORE_PORT"),
			User:     viper.GetString("DB_SINGLESTORE_USER"),
			Password: viper.GetString("DB_SINGLESTORE_PASSWORD"),
			DBName:   viper.GetString("GPE_TEST"),
		},
		// MongoConfig: MongoConfig{
		// 	URI:      viper.GetString("DB_MONGO_URI"),
		// 	Database: viper.GetString("DB_MONGO_DATABASE"),
		// },
	}, nil
}
