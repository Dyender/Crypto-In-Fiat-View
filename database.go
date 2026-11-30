package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func openConnectionDB(DBurl string) (*sql.DB, error) {
	db, err := sql.Open("pgx", DBurl)

	if err != nil {
		return nil, fmt.Errorf("open connection db: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err = db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping connection db: %w", err)
	}

	return db, nil

}
