package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"suzuki-sales/backend/internal/auth/domain"
	"suzuki-sales/backend/internal/platform/config"
	"suzuki-sales/backend/internal/platform/db"
)

func main() {
	ctx := context.Background()
	cfg := config.Load()
	pool, err := db.New(ctx, cfg.DatabaseURL)
	if err != nil || pool == nil {
		log.Fatal("DATABASE_URL tidak valid atau kosong")
	}
	defer pool.Close()

	adminHash, _ := domain.HashPassword(getEnv("SEED_ADMIN_PASSWORD", "admin123"))
	salesHash, _ := domain.HashPassword(getEnv("SEED_SALES_PASSWORD", "sales123"))

	_, err = pool.Exec(ctx, `
		INSERT INTO users (role, name, email, password_hash, is_active)
		VALUES ('ADMIN', 'Admin', 'admin@suzuki.co.id', $1, TRUE)
		ON CONFLICT (email) DO NOTHING`, adminHash)
	if err != nil {
		log.Fatal(err)
	}
	_, err = pool.Exec(ctx, `
		INSERT INTO users (role, name, email, password_hash, is_active)
		VALUES ('SALES', 'Sales', 'sales@suzuki.co.id', $1, TRUE)
		ON CONFLICT (email) DO NOTHING`, salesHash)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("seed done: admin@suzuki.co.id / sales@suzuki.co.id")
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
