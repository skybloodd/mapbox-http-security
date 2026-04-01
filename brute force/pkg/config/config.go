package config

import (
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerPort string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	serverPort := strings.TrimSpace(os.Getenv("SERVER_PORT"))
	if serverPort == "" {
		serverPort = "8080"
	}

	return &Config{
		ServerPort: strings.TrimPrefix(serverPort, ":"),
	}, nil
}
