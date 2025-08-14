package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/ChemicalZ/RunMate/internal"
)

func run(ctx context.Context, args []string) error {
	ctx, cancel := signal.NotifyContext(ctx, os.Interrupt)
	defer cancel()

	config, err := internal.NewConfig()
	if err != nil {
		return err
	}

	dbURL := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable", config.PGUSER, config.PGPASSWORD, config.PGHOST, config.PGPORT, config.PGDATABASE)
	if err := internal.RunMigrations(dbURL, "migrations"); err != nil {
		return err
	}

	dbPool := internal.NewDatabasePool(config.PGUSER, config.PGPASSWORD, config.PGHOST, config.PGPORT, config.PGDATABASE)

	defer dbPool.Close()

	err = dbPool.Ping(ctx)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	s := internal.NewServer(dbPool)

	s.E.Logger.Fatal(s.E.Start(":8080"))
	return nil
}

func main() {
	ctx := context.Background()
	if err := run(ctx, os.Args); err != nil {
		if _, err := fmt.Fprintf(os.Stderr, "%s\n", err); err != nil {
			panic(err)
		}
		os.Exit(1)
	}
}
