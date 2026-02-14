package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/Egor-Pomidor-pdf/SalesTracker/salestracker/internal/config"
	handler "github.com/Egor-Pomidor-pdf/SalesTracker/salestracker/internal/handlers"
	"github.com/Egor-Pomidor-pdf/SalesTracker/salestracker/internal/repository"
	"github.com/Egor-Pomidor-pdf/SalesTracker/salestracker/internal/service"
	postgres "github.com/Egor-Pomidor-pdf/SalesTracker/salestracker/pkg/db"
	"github.com/Egor-Pomidor-pdf/SalesTracker/salestracker/pkg/server"
	"github.com/wb-go/wbf/dbpg"
	"github.com/wb-go/wbf/retry"
	"github.com/wb-go/wbf/zlog"
)

func main() {

	// make context
	ctx := context.Background()
	ctx, ctxStop := signal.NotifyContext(ctx, os.Interrupt)

	// init config
	cfg, err := config.NewConfig("", "")
	if err != nil {
		log.Fatal(err)
	}

	// init logger
	zlog.InitConsole()
	err = zlog.SetLevel(cfg.Env)
	if err != nil {
		log.Fatal(fmt.Errorf("error setting log level to '%s': %w", cfg.Env, err))
	}
	zlog.Logger.Info().
		Str("env", cfg.Env).
		Msg("Start app...")

	// strategies
	postgresRetryStrategy := config.MakeStrategy(cfg.Database.PostgresRetryConfig)

	zlog.Logger.Info().Msg("Successfully connected to ClickHouse")

	// connect to db
	var database *dbpg.DB
	err = retry.DoContext(ctx, postgresRetryStrategy, func() error {
		var postgresConnErr error
		database, postgresConnErr = dbpg.New(cfg.Database.MasterDSN, cfg.Database.SlaveDSNs,
			&dbpg.Options{
				MaxOpenConns:    cfg.Database.MaxOpenConnections,
				MaxIdleConns:    cfg.Database.MaxIdleConnections,
				ConnMaxLifetime: time.Duration(cfg.Database.ConnectionMaxLifetimeSeconds) * time.Second,
			})
		return postgresConnErr
	})
	defer database.Master.Close()

	if err != nil {
		zlog.Logger.Fatal().
			Err(err).
			Msg("failed to connect to database")
	}

	zlog.Logger.Info().Msg("Successfully connected to PostgreSQL")

	// create migrations db
	migrationsPathPostgress := "file:///app/internal/migrations/" // "../internal/migrations/db"
	err = postgres.MigrateUp(cfg.Database.MasterDSN, migrationsPathPostgress)
	if err != nil {
		zlog.Logger.Fatal().Err(err).Msg("couldn't migrate postgres on master DSN")
	}

	zlog.Logger.Info().Msg("Successfully connected to create migrations fo PSQL")

	// init repo
	repos := &repository.Repositories{
		User:        repository.NewUserRepository(database),
		Account:     repository.NewAccountRepository(database),
		Category:    repository.NewCategoryRepository(database),
		Provider:    repository.NewProviderRepository(database),
		Transaction: repository.NewTransactionRepository(database),
		Analytics:   repository.NewAnalyticsRepository(database),
	}

	srv := service.NewServices(repos)
	handl := handler.NewHandler(srv)
	router := handler.NewRouter(handl)

	// running server
	zlog.Logger.Info().Msg("server start")
	httpServer := server.NewHTTPServer(router)
	err = httpServer.GracefulRun(ctx, cfg.Server.Host, cfg.Server.Port)

	if err != nil {
		zlog.Logger.Error().
			Err(err).
			Msg("failed GracefulRun server")
	}

	zlog.Logger.Info().Msg("server gracefully stopped")

	ctxStop()
	zlog.Logger.Info().Msg("background operations gracefully stopped")
}
