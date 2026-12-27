package migrate

import (
	"fmt"
	"path/filepath"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func Up(databaseURL, migrationsPath string) error {
	abs, err := filepath.Abs(migrationsPath)
	if err != nil {
		return err
	}
	m, err := migrate.New("file://"+abs, pgxURL(databaseURL))
	if err != nil {
		return err
	}
	defer m.Close()
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return err
	}
	return nil
}

func Down(databaseURL, migrationsPath string) error {
	abs, err := filepath.Abs(migrationsPath)
	if err != nil {
		return err
	}
	m, err := migrate.New("file://"+abs, pgxURL(databaseURL))
	if err != nil {
		return err
	}
	defer m.Close()
	if err := m.Down(); err != nil && err != migrate.ErrNoChange {
		return err
	}
	return nil
}

func pgxURL(databaseURL string) string {
	if len(databaseURL) >= 11 && databaseURL[:11] == "postgres://" {
		return "pgx5://" + databaseURL[len("postgres://"):]
	}
	if len(databaseURL) >= 13 && databaseURL[:13] == "postgresql://" {
		return "pgx5://" + databaseURL[len("postgresql://"):]
	}
	return databaseURL
}

func MustPath(path string) string {
	if path == "" {
		return "migrations"
	}
	return path
}

func Errf(format string, args ...any) error {
	return fmt.Errorf(format, args...)
}
