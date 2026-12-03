package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Env           string
	Port          string
	Issuer        string
	DBDSN         string
	ResetURL      string
	EncryptionKey string
	RefreshTTL    time.Duration
	TempTokenTTL  time.Duration
	ResetTokenTTL time.Duration
}

func Load() (*Config, error) {
	c := &Config{
		Env:           get("APP_ENV", "development"),
		Port:          get("APP_PORT", "8080"),
		Issuer:        get("APP_ISSUER", "MyAuthApp"),
		ResetURL:      get("RESET_PASSWORD_URL", "http://localhost:3000/reset-password"),
		DBDSN:         get("DB_DSN", "host=localhost user=postgres password=postgres dbname=authdb port=5432 sslmode=disable TimeZone=Asia/Jakarta"),
		RefreshTTL:    minutes("REFRESH_TOKEN_TTL_MIN", 7*24*60),
		TempTokenTTL:  minutes("TEMP_TOKEN_TTL_MIN", 5),
		ResetTokenTTL: minutes("RESET_TOKEN_TTL_MIN", 15),
		EncryptionKey: get("ENCRYPTION_KEY", ""),
	}

	return c, nil
}

func get(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func minutes(key string, def int) time.Duration {
	return time.Duration(getInt(key, def)) * time.Minute
}
