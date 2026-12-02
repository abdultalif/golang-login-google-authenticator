package config

import (
	"os"
)

type Config struct {
	Env    string
	Port   string
	Issuer string
	DBDSN  string
}

func Load() (*Config, error) {
	c := &Config{
		Env:    get("APP_ENV", "development"),
		Port:   get("APP_PORT", "8080"),
		Issuer: get("APP_ISSUER", "MyAuthApp"),
		DBDSN:  get("DB_DSN", "host=localhost user=postgres password=postgres dbname=authdb port=5432 sslmode=disable TimeZone=Asia/Jakarta"),
	}

	return c, nil
}

func get(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
