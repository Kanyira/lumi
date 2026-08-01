package database

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lumitransit/api/internal/config"
)

var DB *pgxpool.Pool

func ConnectPostgres(cfg *config.Config) {
	poolConfig, err := pgxpool.ParseConfig(cfg.PostgresURL)
	if err != nil {
		log.Printf("Unable to parse database URL: %v", err)
		return
	}

	// Establish the connection pool
	pool, err := pgxpool.NewWithConfig(context.Background(), poolConfig)
	if err != nil {
		log.Printf("Unable to connect to database: %v", err)
		return
	}

	// Ping the database to guarantee the connection is alive
	if err := pool.Ping(context.Background()); err != nil {
		log.Printf("Database did not respond to ping: %v", err)
		return
	}

	fmt.Println("✅ Successfully connected to PostgreSQL/PostGIS!")
	DB = pool
}
