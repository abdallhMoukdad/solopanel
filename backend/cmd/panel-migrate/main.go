package main

import (
	"context"
	"log"

	"github.com/abdallhMoukdad/solopanel/internal/config"
	"github.com/abdallhMoukdad/solopanel/internal/database"
)

func main() {
	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	db, err := database.NewPool(ctx, cfg)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	defer db.Close()

	migrator := database.NewMigrator(db)
	if err := migrator.Up(ctx); err != nil {
		log.Fatalf("run migrations: %v", err)
	}

	log.Println("migrations applied")
}
