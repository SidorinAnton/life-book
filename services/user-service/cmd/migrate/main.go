package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/SidorinAnton/life-book/shared/config"
	"github.com/SidorinAnton/life-book/shared/logger"
	"github.com/SidorinAnton/life-book/shared/postgres"
)

func main() {
	direction := flag.String("dir", "up", "migration action: up, down, status")
	migrationsDir := flag.String("path", "services/user-service/migrations", "path to migrations directory")
	flag.Parse()

	env := config.String("APP_ENV", "local")
	logLevel := config.String("LOG_LEVEL", "info")
	log := logger.New(env, logLevel)

	dsn := config.PostgresDSN("USER_SERVICE_DB_")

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
