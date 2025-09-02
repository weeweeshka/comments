package main

import (
	"github.com/weeweeshka/comments/internal/app/buildApp"
	"github.com/weeweeshka/comments/internal/config"
	"github.com/weeweeshka/comments/pkg/lib/logger"
	"go.uber.org/zap"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	cfg := config.MustLoadConfig()
	logr := logger.SetupLogger()

	logr.Info("Config loaded")
	logr.Info("Logger setup")

	app, err := buildApp.NewApp(cfg.Port, logr, cfg.StoragePath)
	if err != nil {
		panic("Failed to initialise app")
	}
	go func() {
		app.GRPCServer.Run()
	}()
	logr.Info("Server started", zap.String("port", cfg.Port))
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)
	<-stop
	slog.Info("App stopped")
	app.GRPCServer.GracefullyStop()
}
