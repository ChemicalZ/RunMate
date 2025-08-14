package internal

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	PGUSER     string
	PGPASSWORD string
	PGHOST     string
	PGPORT     int
	PGDATABASE string
}

func NewConfig() (*Config, error) {
	if err := godotenv.Load("../.env"); err != nil {
		return nil, fmt.Errorf("error loading .env file: %w", err)
	}
	pgUser := os.Getenv("POSTGRES_USER")
	if pgUser == "" {
		return nil, errors.New("invalid Config: PGUSER is not set")
	}
	pgPassword := os.Getenv("POSTGRES_PASSWORD")
	if pgPassword == "" {
		return nil, errors.New("invalid Config: PGPASSWORD is not set")
	}
	pgHost := os.Getenv("POSTGRES_HOST")
	if pgHost == "" {
		return nil, errors.New("invalid Config: PGHOST is not set")
	}
	pgPortStr := os.Getenv("POSTGRES_PORT")
	pgPort, err := strconv.Atoi(pgPortStr)
	if err != nil || pgPort == 0 {
		return nil, errors.New("invalid Config: PGPORT is not set or not a valid number")
	}
	pgDatabase := os.Getenv("POSTGRES_DB")
	if pgDatabase == "" {
		return nil, errors.New("invalid Config: PGDATABASE is not set")
	}
	return &Config{PGUSER: pgUser, PGPASSWORD: pgPassword, PGHOST: pgHost, PGPORT: pgPort, PGDATABASE: pgDatabase}, nil

}

func (c Config) String() string {
	return fmt.Sprintf("PGUSER=%s, PGHOST=%s, PGPORT=%d, PGDATABASE=%s", c.PGUSER, c.PGHOST, c.PGPORT, c.PGDATABASE)
	// intentionally exclude PGPASSWORD
}
