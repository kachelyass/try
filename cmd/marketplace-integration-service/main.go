package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "net/http/pprof"

	"github.com/example/marketplace-integration-service/internal/config"
	"github.com/example/marketplace-integration-service/internal/idempotency"
	"github.com/example/marketplace-integration-service/internal/kafka"
	"github.com/example/marketplace-integration-service/internal/observability/logging"
	"github.com/example/marketplace-integration-service/internal/observability/metrics"
	"github.com/example/marketplace-integration-service/internal/service"
	"github.com/example/marketplace-integration-service/internal/storage/postgres"
	grpcapi "github.com/example/marketplace-integration-service/internal/transport/grpc"
	"github.com/example/marketplace-integration-service/internal/transport/rest"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
)

func main() {
	if err := run(); err != nil {
		slog.Error("service stopped", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load(os.Getenv("CONFIG_PATH"))
	if err != nil {
		return err
	}

	logger := logging.New(cfg.App.LogLevel, cfg.Logstash.Addr).With(slog.String("service", cfg.App.Name), slog.String("env", cfg.App.Env))
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pgCfg, err := pgxpool.ParseConfig(cfg.Postgres.DSN)
	if err != nil {
		return err
	}
	pgCfg.MaxConns = cfg.Postgres.MaxConns
	pgCfg.MinConns = cfg.Postgres.MinConns
	pool, err := pgxpool.NewWithConfig(ctx, pgCfg)
	if err != nil {
		return err
	}
	defer pool.Close()

	redisClient := redis.NewClient(&redis.Options{Addr: cfg.Redis.Addr, DB: cfg.Redis.DB})
	defer redisClient.Close()

	producer, err := kafka.NewSyncProducer(cfg.Kafka.Brokers, cfg.Kafka.ClientID)
	if err != nil {
		return err
	}
	publisher := kafka.NewPublisher(producer, cfg.Kafka.OrderLinkedTopic, cfg.Kafka.SyncFailedTopic)
	defer publisher.Close()

	reg := prometheus.NewRegistry()
	recorder := metrics.New(reg)
	integrationService := service.NewIntegrationService(
		postgres.NewRepository(pool),
		idempotency.NewRedisStore(redisClient, cfg.App.Name+":idem"),
		publisher,
		recorder,
		logger,
		cfg.Redis.IdempotencyTTL,
	)

	httpServer := &http.Server{
		Addr:              cfg.HTTP.Addr,
		Handler:           rest.New(integrationService).Routes(logger),
		ReadHeaderTimeout: 5 * time.Second,
	}
	metricsServer := &http.Server{
		Addr:              cfg.Metrics.Addr,
		Handler:           metrics.Handler(reg),
		ReadHeaderTimeout: 5 * time.Second,
	}
	pprofServer := &http.Server{
		Addr:              cfg.Pprof.Addr,
		Handler:           http.DefaultServeMux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	grpcapi.RegisterCodec()
	grpcServer := grpc.NewServer()
	grpcapi.RegisterMarketplaceIntegrationServiceServer(grpcServer, grpcapi.NewServer(integrationService))
	grpcListener, err := net.Listen("tcp", cfg.GRPC.Addr)
	if err != nil {
		return err
	}

	errCh := make(chan error, 4)
	go serveHTTP(errCh, "http", httpServer, logger)
	go serveHTTP(errCh, "metrics", metricsServer, logger)
	go serveHTTP(errCh, "pprof", pprofServer, logger)
	go func() {
		logger.Info("grpc server started", slog.String("addr", cfg.GRPC.Addr))
		if err := grpcServer.Serve(grpcListener); err != nil {
			errCh <- err
		}
	}()

	select {
	case <-ctx.Done():
		logger.Info("shutdown started")
	case err := <-errCh:
		return err
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(shutdownCtx)
	_ = metricsServer.Shutdown(shutdownCtx)
	_ = pprofServer.Shutdown(shutdownCtx)
	grpcServer.GracefulStop()
	return nil
}

func serveHTTP(errCh chan<- error, name string, server *http.Server, logger *slog.Logger) {
	logger.Info(name+" server started", slog.String("addr", server.Addr))
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		errCh <- err
	}
}
