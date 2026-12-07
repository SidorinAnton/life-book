package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/SidorinAnton/life-book/services/user-service/internal/repository/postgres"
	"github.com/SidorinAnton/life-book/shared/logger"
)

func main() {
	direction := flag.String("dir", "up", "migration action: up, down, status")
	migrationsDir := flag.String("path", "services/user-service/migrations", "path to migrations directory")
	flag.Parse()

	env := getEnv("APP_ENV", "local")
	logLevel := getEnv("LOG_LEVEL", "info")
	log := logger.New(env, logLevel)

	dsn := buildDSN()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := postgres.NewPool(ctx, dsn)
	if err != nil {
		log.Error("failed to connect to postgres", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := postgres.RunMigrationCommand(ctx, pool, *migrationsDir, *direction); err != nil {
		log.Error("migration command failed", "direction", *direction, "err", err)
		os.Exit(1)
	}

	fmt.Println("migration finished:", *direction)
}

func buildDSN() string {
	if v := os.Getenv("DATABASE_URL"); v != "" {
		return v
	}

	host := getEnv("USER_SERVICE_DB_HOST", "localhost")
	port := getEnv("USER_SERVICE_DB_PORT", "5432")
	name := getEnv("USER_SERVICE_DB_NAME", "lifebook_users")
	user := getEnv("USER_SERVICE_DB_USER", "lifebook")
	pass := getEnv("USER_SERVICE_DB_PASSWORD", "change_me_in_local_env")
	sslmode := getEnv("USER_SERVICE_DB_SSLMODE", "disable")

	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s", user, pass, host, port, name, sslmode)
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

