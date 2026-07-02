package main

import (
	"fmt"
	"log"

	"alist-gateway/config"
	"alist-gateway/database"
	"alist-gateway/router"
	"alist-gateway/service"
)

func main() {
	cfg := config.Load()

	if err := database.Init(cfg); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	go checkAlistConnection(cfg)

	authService := service.NewAuthService(cfg.JWTSecret, cfg.JWTExpiryHours)
	alistClient := service.NewAlistClient(cfg.AlistURL, cfg.AlistToken)

	r := router.Setup(cfg, authService, alistClient)

	log.Printf("Gateway server starting on :%s", cfg.ServerPort)
	if err := r.Run(fmt.Sprintf(":%s", cfg.ServerPort)); err != nil {
		log.Fatal(err)
	}
}

func checkAlistConnection(cfg *config.Config) {
	if cfg.AlistToken == "" {
		log.Println("WARNING: ALIST_TOKEN not set, Alist proxy features will not work")
		return
	}
	log.Printf("Alist connection configured: %s", cfg.AlistURL)
}
