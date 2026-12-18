package db

import (
	"context"
	"database/sql"
	"fmt"
	"os"

	db_sdk "github.com/siper92/akha/projects/flow_gen/internal/sdk/db-sdk"
)

func OpenRepository(ctx context.Context, path string) (Repository, error) {
	s, err := Open(ctx, path)
	if err != nil {
		return nil, err
	}

	return s, nil
}

func OpenReadOnly(ctx context.Context, path string) (Repository, error) {
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("db: open read only %s: %w", path, err)
	}

	conn, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		return nil, fmt.Errorf("db: open read only %s: %w", path, err)
	}
	conn.SetMaxOpenConns(1)

	if err := conn.PingContext(ctx); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("db: open read only %s: %w", path, err)
	}

	return &SQLite{conn: conn, q: db_sdk.New(conn)}, nil
}
