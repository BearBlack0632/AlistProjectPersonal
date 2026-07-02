package config

import (
	"os"
	"strconv"
)

type Config struct {
	ServerPort     string
	AlistURL       string
	AlistToken     string
	JWTSecret      string
	JWTExpiryHours int
	DBDsn          string
	AdminUsername   string
	AdminPassword  string
}

func Load() *Config {
	expiry := 48
	if v := os.Getenv("JWT_EXPIRY_HOURS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			expiry = n
		}
	}

	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "./data/gateway.db"
	}

	adminUser := os.Getenv("ADMIN_USERNAME")
	if adminUser == "" {
		adminUser = "admin"
	}

	return &Config{
		ServerPort:     getEnv("SERVER_PORT", "8080"),
		AlistURL:       getEnv("ALIST_URL", "http://localhost:5244"),
		AlistToken:     os.Getenv("ALIST_TOKEN"),
		JWTSecret:      getEnv("JWT_SECRET", "change-me-in-production"),
		JWTExpiryHours: expiry,
		DBDsn:          dsn,
		AdminUsername:   adminUser,
		AdminPassword:  os.Getenv("ADMIN_PASSWORD"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
