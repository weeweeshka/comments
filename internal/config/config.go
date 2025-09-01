package config

import (
	"github.com/ilyakaznacheev/cleanenv"
	"os"
)

type Config struct {
	StoragePath string `yml:"storage_path"`
	GRPC
}

type GRPC struct {
	Port    string `yml:"port"`
	Timeout int    `yml:"timeout"`
}

func MustLoadConfig() *Config {
	configPath := "config/local.yaml"
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		panic("Config file does not exist")
	}

	var cfg Config
	if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
		panic(err)
	}

	return &cfg
}
