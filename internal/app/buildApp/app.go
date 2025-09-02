package buildApp

import (
	runGrpc "github.com/weeweeshka/comments/internal/app/runApp"
	storage "github.com/weeweeshka/comments/internal/repository"
	buisness "github.com/weeweeshka/comments/internal/service"
	"go.uber.org/zap"
)

type App struct {
	GRPCServer runGrpc.GRPCServer
}

func NewApp(port string, logr *zap.Logger, storagePath string) (*App, error) {
	storage, err := storage.NewStorage(storagePath, logr)
	if err != nil {
		return &App{}, err
	}

	comments := buisness.NewComments(logr, storage)
	grpcApp, err := runGrpc.NewGRPCServer(logr, port, comments)
	if err != nil {
		return &App{}, err
	}

	return &App{GRPCServer: *grpcApp}, nil
}
