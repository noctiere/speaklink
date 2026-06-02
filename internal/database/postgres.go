package database

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"speaklink/db"
	"speaklink/internal/database/postgres"

	"github.com/jackc/pgx/v5/pgxpool"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func InitPostgresDB(cfg Config) (*postgres.Queries, error) {
	dbSource := fmt.Sprintf("postgresql://%s:%s@%s:%s/%s?sslmode=disable", cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DB)

	if err := migratePostgresDB(dbSource); err != nil {
		return nil, fmt.Errorf("database migration failed: %w", err)
	}

	pool, err := connectPostgresDB(dbSource)
	if err != nil {
		return nil, fmt.Errorf("database connection failed: %w", err)
	}

	return postgres.New(pool), nil
}

func migratePostgresDB(dbSource string) error {
	migrationDB, err := sql.Open("pgx", dbSource)
	if err != nil {
		return fmt.Errorf("failed to open migration database: %w", err)
	}
	defer migrationDB.Close()

	if err := db.RunMigrations(migrationDB, "postgres"); err != nil {
		return fmt.Errorf("failed to run database migrations: %w", err)
	}

	return nil
}

func connectPostgresDB(dbSource string) (*pgxpool.Pool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	config, err := pgxpool.ParseConfig(dbSource)
	if err != nil {
		return nil, fmt.Errorf("unable to parse database source: %w", err)
	}

	config.MaxConns = 10
	config.MinConns = 2
	config.MaxConnLifetime = 30 * time.Minute
	config.MaxConnIdleTime = 5 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %w", err)
	}

	err = pool.Ping(ctx)
	if err != nil {
		return nil, fmt.Errorf("unable to connect to database: %w", err)
	}

	log.Println("Successfully connected to the database")
	return pool, nil
}
