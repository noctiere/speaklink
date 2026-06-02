package db

import (
	"database/sql"
	"embed"
	"log"

	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var embedMigrations embed.FS

// RunMigrations executes all pending database migrations.
func RunMigrations(dbConn *sql.DB, dialect string) error {
	goose.SetBaseFS(embedMigrations)

	if err := goose.SetDialect(dialect); err != nil {
		return err
	}

	log.Println("Checking database migrations...")
	if err := goose.Up(dbConn, "migrations"); err != nil {
		return err
	}

	log.Println("Database migrations applied successfully")
	return nil
}
