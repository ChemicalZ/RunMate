package internal

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewDatabasePool(user string, password string, host string, port int, database string) *pgxpool.Pool {
	pool, err := pgxpool.New(context.Background(), fmt.Sprintf("postgres://%s:%s@%s:%d/%s", user, password, host, port, database))
	if err != nil {
		_, err := fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		if err != nil {
			return nil
		}
		os.Exit(1)
	}
	return pool
}

// RunMigrations attempts to apply migrations and auto-recovers from a dirty state if needed.
func RunMigrations(dbURL string, migrationsPath string) error {
	sourceURL := fmt.Sprintf("file://%s", migrationsPath)

	m, err := migrate.New(sourceURL, dbURL)
	if err != nil {
		return fmt.Errorf("creating migration instance: %w", err)
	}

	err = m.Up()
	if err != nil {
		// Fix #1: Check error message string instead of ErrDirty symbol (not exported)
		if err.Error() == "dirty database" || containsDirty(err.Error()) {
			// Fix #2: m.Version returns (uint, bool, error)
			version, _, verr := m.Version()
			if verr != nil {
				return fmt.Errorf("failed to read dirty migration version: %w", verr)
			}

			log.Printf(" Migration failed: database dirty at version %d — forcing clean state...", version)

			if forceErr := m.Force(int(version)); forceErr != nil {
				return fmt.Errorf("failed to force clean state at version %d: %w", version, forceErr)
			}

			log.Println("🔁 Retrying migration after force...")
			if err = m.Up(); err != nil && err != migrate.ErrNoChange {
				return fmt.Errorf("retry migration failed: %w", err)
			}
		} else if err != migrate.ErrNoChange {
			return fmt.Errorf("applying migrations failed: %w", err)
		}
	}

	log.Println(" Migrations applied successfully")
	return nil
}

// containsDirty is a fallback check since migrate.ErrDirty is not an error var, just a string
func containsDirty(msg string) bool {
	return msg == "dirty database" || // exact
		msg == "no migration files found but database is marked dirty" ||
		msg == "dirty database version" ||
		msg == "database dirty"
}
