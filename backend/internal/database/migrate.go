package database

import (
	"database/sql"
	"fmt"
	"path/filepath"

	"github.com/Emilcha21/2watch/internal/config"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func RunMigrations(cfg config.AppConfig) error {
	root, err := config.ProjectRoot()
	if err != nil {
		return fmt.Errorf("find project root: %w", err)
	}

	db, err := sql.Open("pgx", cfg.DSN())
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close()

	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("set dialect: %w", err)
	}

	migrationsDir := filepath.Join(root, "backend", "sqlc", "migrations")
	if err := goose.Up(db, migrationsDir); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}

	return nil
}
