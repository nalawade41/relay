package store

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// pgxpool.New does not connect until the pool is used, so no database is needed here.
func TestNewEventStore(t *testing.T) {
	t.Parallel()
	pool, err := pgxpool.New(context.Background(), "postgres://user:pass@localhost:5432/db")
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	s := NewEventStore(pool)
	if s.pool != pool {
		t.Error("store does not hold the pool it was given")
	}
}
