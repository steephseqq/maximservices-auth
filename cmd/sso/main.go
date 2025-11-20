package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"sso/internal/app"
	usergrpc "sso/internal/clients/user-service/grpc"
	"sso/internal/config"
	"syscall"

	"github.com/joho/godotenv"
	"github.com/steephseqq/maximlibs/logger/sl"
)

const (
	envLocal = "local"
	envDev   = "dev"
	envProd  = "prod"
)

func main() {
	if err := godotenv.Load(); err != nil {
		panic(err)
	}

	cfg := config.MustLoad()

	log := setupLogger(cfg.Env)

	log.Info("starting application", slog.Any("cfg", cfg))
	userClient, err := usergrpc.New(
		context.Background(),
		log,
		cfg.Clients.UserService.Address,
		cfg.Clients.UserService.Timeout,
		cfg.Clients.UserService.RetriesCount,
	)
	if err != nil {
		log.Error("failed to init user-service client", sl.Err(err))
		os.Exit(1)
	}
	application := app.New(log, cfg.GRPC.Port, cfg.StoragePath, cfg.TokenTTL, *userClient)

	go application.GRPCSrv.MustRun()

	//Graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)

	<-stop
	application.GRPCSrv.Stop()
	log.Info("application stopped")
}

func setupLogger(env string) *slog.Logger {
	var log *slog.Logger

	switch env {
	case envLocal:
		log = slog.New(
			slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)
	case envDev:
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)
	case envProd:
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
		)
	}
	return log
}
