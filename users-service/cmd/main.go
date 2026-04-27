


package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/example/promo-system/pkg/database"
	"github.com/example/promo-system/pkg/kafkax"
	"github.com/example/promo-system/users-service/handler"
	"github.com/example/promo-system/users-service/repository"
	"github.com/example/promo-system/users-service/service"
)

func main() {
	dsn := env("USERS_DB_DSN", "postgres:
	addr := env("USERS_HTTP_ADDR", ":8081")
	brokers := strings.Split(env("KAFKA_BROKERS", "localhost:9092"), ",")
	migrationsDir := env("USERS_MIGRATIONS_DIR", "migrations/users")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := database.Connect(ctx, database.DefaultConfig(dsn))
	if err != nil {
		log.Fatalf("users: db connect: %v", err)
	}
	defer pool.Close()

	if err := database.Migrate(ctx, pool, migrationsDir); err != nil {
		log.Fatalf("users: migrate: %v", err)
	}

	producer := kafkax.NewProducer(kafkax.ProducerConfig{Brokers: brokers})
	defer producer.Close()

	repo := repository.NewPostgres(pool)
	svc := service.New(repo, producer)

	r := gin.Default()
	handler.New(svc).Register(r)

	log.Printf("users-service listening on %s", addr)
	srv := &http.Server{Addr: addr, Handler: r, ReadHeaderTimeout: 5 * time.Second}
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("users: http: %v", err)
	}
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
