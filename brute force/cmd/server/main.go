package main

import (
	"fmt"
	"log"

	"route-bot/internal/server"
	"route-bot/pkg/config"
	"route-bot/pkg/logger"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	appLogger := logger.New()
	appLogger.Info("starting HTTP server")

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	handler := server.NewLabHandler(appLogger)
	handler.RegisterRoutes(router)

	address := fmt.Sprintf(":%s", cfg.ServerPort)
	appLogger.Info("listening on %s", address)

	if err := router.Run(address); err != nil {
		appLogger.Error("server failed: %v", err)
		log.Fatal(err)
	}
}
