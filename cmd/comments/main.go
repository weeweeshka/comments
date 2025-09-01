package main

import (
	ba "github.com/weeweeshka/comments/internal/app/buildApp"
	"github.com/weeweeshka/comments/internal/config"
	"github.com/weeweeshka/comments/pkg/lib/logger"
)

func main() {
	cfg := config.MustLoadConfig()
	logr := logger.SetupLogger()

	logr.Info("Config loaded")
	logr.Info("Logger setup")

	app, err := buildApp.New
}
