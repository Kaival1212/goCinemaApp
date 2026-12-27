package database

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Open(ctx context.Context, dbUrl string) (*pgxpool.Pool, error) {

	conn, err := pgxpool.New(ctx, dbUrl)

	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	if err := conn.Ping(ctx); err != nil {
		conn.Close()
		return nil, fmt.Errorf("ping database: %w", err)

	}

	log.Println("Successfully connected to the database!")

	return conn, nil
}
