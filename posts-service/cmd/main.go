


package main

import (
	"context"
	"log"
	"net"
	"os"
	"strings"
	"time"

	"google.golang.org/grpc"

	"github.com/example/promo-system/pkg/database"
	"github.com/example/promo-system/pkg/kafkax"
	"github.com/example/promo-system/posts-service/handler"
	"github.com/example/promo-system/posts-service/repository"
	"github.com/example/promo-system/posts-service/service"
	postspb "github.com/example/promo-system/proto/posts"
)

func main() {
	dsn := env("POSTS_DB_DSN", "postgres:
	addr := env("POSTS_GRPC_ADDR", ":50051")
	brokers := strings.Split(env("KAFKA_BROKERS", "localhost:9092"), ",")
	migrationsDir := env("POSTS_MIGRATIONS_DIR", "migrations/posts")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := database.Connect(ctx, database.DefaultConfig(dsn))
	if err != nil {
		log.Fatalf("posts: db connect: %v", err)
	}
	defer pool.Close()

	if err := database.Migrate(ctx, pool, migrationsDir); err != nil {
		log.Fatalf("posts: migrate: %v", err)
	}

	producer := kafkax.NewProducer(kafkax.ProducerConfig{Brokers: brokers})
	defer producer.Close()

	repo := repository.NewPostgres(pool)
	svc := service.New(repo, producer)
	h := handler.New(svc)

	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("posts: listen: %v", err)
	}

	srv := grpc.NewServer()
	postspb.RegisterPostsServiceServer(srv, h)

	log.Printf("posts-service listening on %s", addr)
	if err := srv.Serve(lis); err != nil {
		log.Fatalf("posts: grpc serve: %v", err)
	}
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
