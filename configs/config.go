package configs

import (
	"github.com/spf13/viper"
)

type Config struct {
	ServerPort     string
	SupabaseConfig SupabaseConfig
	JWTCOnfig      JWTConfig
	// MongoConfig MongoConfig
}
type SupabaseConfig struct {
	URL string
	Key string
}

type JWTConfig struct {
	Secret     string
	TTLMinutes int
}

func LoadConfig() (*Config, error) {
	viper.SetConfigFile(".env")
	err := viper.ReadInConfig()
	if err != nil {
		return nil, err
		// log.Fatalf("Error loading .env file: %v", err)
	}

	return &Config{
		ServerPort: viper.GetString("SERVER_PORT"),
		SupabaseConfig: SupabaseConfig{
			URL: viper.GetString("SUPABASE_URL"),
			Key: viper.GetString("SUPABASE_KEY"),
		},
		JWTCOnfig: JWTConfig{
			Secret:     viper.GetString("JWT_SECRET"),
			TTLMinutes: viper.GetInt("JWT_TTL_MINUTES"),
		},
	}, nil
}
