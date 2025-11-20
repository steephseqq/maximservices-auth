package app

import (
	"log/slog"
	grpcapp "sso/internal/app/grpc"
	"sso/internal/clients/user-service/grpc"
	"sso/internal/services/auth"
	"sso/internal/storage/postgres"
	"time"
)

type App struct {
	GRPCSrv *grpcapp.App
}

func New(
	log *slog.Logger,
	grpcPort int,
	storagePath string,
	tokenTTL time.Duration,
	userClient grpc.Client,
) *App {
	storage := postgres.MustLoad()

	authService := auth.New(log, storage, storage, tokenTTL, &userClient)

	grpcApp := grpcapp.New(log, authService, grpcPort)

	return &App{
		GRPCSrv: grpcApp,
	}
}
