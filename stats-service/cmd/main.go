


package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"google.golang.org/grpc"

	"github.com/example/promo-system/pkg/database"
	statskafka "github.com/example/promo-system/stats-service/kafka"
	"github.com/example/promo-system/stats-service/handler"
	"github.com/example/promo-system/stats-service/repository"
	"github.com/example/promo-system/stats-service/service"
	statspb "github.com/example/promo-system/proto/stats"
)

func main() {
	dsn := env("STATS_DB_DSN", "postgres:
	addr := env("STATS_GRPC_ADDR", ":50052")
	brokers := strings.Split(env("KAFKA_BROKERS", "localhost:9092"), ",")
	groupID := env("STATS_GROUP_ID", "stats-service")
	migrationsDir := env("STATS_MIGRATIONS_DIR", "migrations/stats")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	connectCtx, connectCancel := context.WithTimeout(ctx, 10*time.Second)
	pool, err := database.Connect(connectCtx, database.DefaultConfig(dsn))
	connectCancel()
	if err != nil {
		log.Fatalf("stats: db connect: %v", err)
	}
	defer pool.Close()

	if err := database.Migrate(ctx, pool, migrationsDir); err != nil {
		log.Fatalf("stats: migrate: %v", err)
	}

	repo := repository.NewPostgres(pool)
	svc := service.New(repo)

	stopConsumers, consumerErrs := statskafka.RunConsumers(ctx, brokers, groupID, svc)
	defer stopConsumers()

	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("stats: listen: %v", err)
	}
	srv := grpc.NewServer()
	statspb.RegisterStatsServiceServer(srv, handler.New(svc))

	go func() {
		log.Printf("stats-service gRPC listening on %s", addr)
		if err := srv.Serve(lis); err != nil {
			log.Printf("stats: grpc serve: %v", err)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	select {
	case <-sigCh:
		log.Println("stats: shutdown")
	case err := <-consumerErrs:
		log.Printf("stats: consumer exited: %v", err)
	}
	srv.GracefulStop()
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
