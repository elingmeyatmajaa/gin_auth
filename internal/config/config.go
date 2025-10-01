package config

import (
	"os"
	"strconv"
)

type Config struct {
	DBHost        string
	DBPort        string
	DBUser        string
	DBPass        string
	DBName        string
	JWTSecret     string
	JWTExpMinutes int
	Port          string
}

func Load() *Config {
	expMin, _ := strconv.Atoi(getenv("JWT_EXP_MINUTES", "60"))
	return &Config{
		DBHost:        getenv("DB_HOST", "127.0.0.1"),
		DBPort:        getenv("DB_PORT", "3306"),
		DBUser:        getenv("DB_USER", "root"),
		DBPass:        getenv("DB_PASS", "password"),
		DBName:        getenv("DB_NAME", "myappdb"),
		JWTSecret:     getenv("JWT_SECRET", "secret"),
		JWTExpMinutes: expMin,
		Port:          getenv("PORT", "8080"),
	}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
