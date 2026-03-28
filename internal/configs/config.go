package configs

import "os"

type Config struct {
	ServerAddress string
	DatabaseUrl   string
}

func Load() *Config {
	conf := &Config{
		ServerAddress: getEnv("SERVER_ADDRESS", ":8000"),
		DatabaseUrl:   getEnv("DATABASE_URL", "postgres://user:pass@localhost:5432/dbname"),
	}

	return conf
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
