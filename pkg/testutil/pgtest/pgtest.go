












package pgtest

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v4/pgxpool"

	"github.com/example/promo-system/pkg/database"
)





func NewDatabase(t *testing.T, migrationsDir string) (*pgxpool.Pool, func()) {
	t.Helper()
	adminDSN := os.Getenv("POSTGRES_DSN")
	if adminDSN == "" {
		t.Skip("POSTGRES_DSN not set; skipping integration test")
	}

	dbName := "test_" + randSuffix()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	adminPool, err := database.Connect(ctx, database.DefaultConfig(adminDSN))
	if err != nil {
		t.Fatalf("pgtest: connect admin: %v", err)
	}
	defer adminPool.Close()

	if _, err := adminPool.Exec(ctx, "CREATE DATABASE "+dbName); err != nil {
		t.Fatalf("pgtest: create db: %v", err)
	}

	testDSN := replaceDatabase(adminDSN, dbName)
	pool, err := database.Connect(ctx, database.DefaultConfig(testDSN))
	if err != nil {
		t.Fatalf("pgtest: connect test db: %v", err)
	}
	if err := database.Migrate(ctx, pool, migrationsDir); err != nil {
		pool.Close()
		t.Fatalf("pgtest: migrate: %v", err)
	}

	cleanup := func() {
		pool.Close()
		dropCtx, dropCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer dropCancel()
		adminPool2, err := database.Connect(dropCtx, database.DefaultConfig(adminDSN))
		if err != nil {
			return
		}
		defer adminPool2.Close()
		
		adminPool2.Exec(dropCtx, fmt.Sprintf(
			"SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = '%s'", dbName))
		adminPool2.Exec(dropCtx, "DROP DATABASE IF EXISTS "+dbName)
	}
	return pool, cleanup
}




func MigrationsDir(service string) string {
	
	candidates := []string{
		fmt.Sprintf("migrations/%s", service),
		fmt.Sprintf("../migrations/%s", service),
		fmt.Sprintf("../../migrations/%s", service),
		fmt.Sprintf("../../../migrations/%s", service),
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return candidates[0]
}

func randSuffix() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}



func replaceDatabase(dsn, newDB string) string {
	u, err := url.Parse(dsn)
	if err != nil {
		
		idx := strings.LastIndex(dsn, "/")
		q := strings.Index(dsn, "?")
		if idx < 0 {
			return dsn
		}
		if q < 0 {
			return dsn[:idx+1] + newDB
		}
		return dsn[:idx+1] + newDB + dsn[q:]
	}
	u.Path = "/" + newDB
	return u.String()
}
