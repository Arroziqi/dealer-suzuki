package config

import (
	"os"
	"strconv"
)

// Config memuat konfigurasi dari environment variable.
type Config struct {
	Env          string
	Port         string
	DatabaseURL  string
	JWTSecret    string
	TokenTTL     int // detik access token
	RefreshTTL   int // detik refresh token
	InterestRate float64 // placeholder flat rate simulasi
}

// Load membaca konfigurasi dari env dengan default yang aman.
func Load() Config {
	return Config{
		Env:          getEnv("APP_ENV", "development"),
		Port:         getEnv("APP_PORT", "8080"),
		DatabaseURL:  os.Getenv("DATABASE_URL"),
		JWTSecret:    getEnv("JWT_SECRET", "dev-secret-change-me"),
		TokenTTL:     getEnvInt("TOKEN_TTL", 900),
		RefreshTTL:   getEnvInt("REFRESH_TTL", 604800),
		InterestRate: getEnvFloat("SIMULATION_INTEREST_RATE", 7.0),
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getEnvInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func getEnvFloat(key string, def float64) float64 {
	if v := os.Getenv(key); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return def
}
