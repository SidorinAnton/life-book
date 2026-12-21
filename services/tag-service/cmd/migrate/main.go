package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/SidorinAnton/life-book/shared/config"
	"github.com/SidorinAnton/life-book/shared/db"
	"github.com/SidorinAnton/life-book/shared/logger"
)

func main() {
	direction := flag.String("dir", "up", "migration action: up, down, downToZero, status")
	migrationsDir := flag.String("path", "services/tag-service/migrations", "path to migrations directory")
	flag.Parse()

	env := config.String("APP_ENV", "local")
	logLevel := config.String("LOG_LEVEL", "info")
	log := logger.New(env, logLevel)

	dsn := config.PostgresDSN("TAG_SERVICE")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := db.NewPool(ctx, dsn)
	if err != nil {
		log.Error("failed to connect to postgres", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := db.RunMigrationCommand(ctx, pool, *migrationsDir, *direction); err != nil {
		log.Error("migration command failed", "direction", *direction, "err", err)
		os.Exit(1)
	}

	fmt.Println("migration finished:", *direction)
}