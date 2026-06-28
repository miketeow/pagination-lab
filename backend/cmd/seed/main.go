package main

import (
	"context"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

// ─── Seed configuration — tweak these to reproduce different problems ──────────
const (
	totalBooks = 5000

	// clusterSize = how many consecutive rows share the SAME created_at.
	//
	//   1   -> every row gets a unique created_at.
	//          Naive keyset-on-created_at will *appear* correct (tie bug hidden).
	//
	//   50  -> rows are minted in batches of 50 sharing one timestamp, deliberately
	//          creating ties that straddle page boundaries. This is what breaks a
	//          naive `WHERE created_at < $cursor` query.
	//
	// Start at 1 for the happy path, then re-seed with 50 to watch it break.
	clusterSize = 50

	// step = time gap between successive clusters.
	step = 1 * time.Second
)

// ──────────────────────────────────────────────────────────────────────────────

func main() {
	_ = godotenv.Load()
	ctx := context.Background()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL not set")
	}

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer pool.Close()

	// Oldest cluster starts in the past so created_at marches forward to ~now.
	clusters := (totalBooks + clusterSize - 1) / clusterSize
	base := time.Now().Add(-time.Duration(clusters) * step)

	rows := make([][]any, 0, totalBooks)
	for i := 0; i < totalBooks; i++ {
		cluster := i / clusterSize
		createdAt := base.Add(time.Duration(cluster) * step)

		// published_at is independent of created_at on purpose — random over ~5y.
		publishedAt := time.Now().Add(-time.Duration(rand.IntN(5*365*24)) * time.Hour)
		id := uuid.New()
		name := fmt.Sprintf("Book %05d", i)
		rating := rand.IntN(10) + 1

		// id is omitted -> Postgres DEFAULT gen_random_uuid() fires (COPY applies
		// defaults for columns not in the column list).
		rows = append(rows, []any{[16]byte(id), name, rating, publishedAt, createdAt})
	}

	n, err := pool.CopyFrom(
		ctx,
		pgx.Identifier{"books"},
		[]string{"id", "books_name", "rating", "published_at", "created_at"},
		pgx.CopyFromRows(rows),
	)
	if err != nil {
		log.Fatalf("copy: %v", err)
	}

	log.Printf("seeded %d books (clusterSize=%d)", n, clusterSize)
}
