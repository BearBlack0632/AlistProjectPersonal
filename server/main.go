package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"alist-gateway/config"
	"alist-gateway/database"
	"alist-gateway/middleware"
	"alist-gateway/router"
	"alist-gateway/service"
)

func main() {
	cfg := config.Load()

	if err := database.Init(cfg); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Initialize security components
	accountLockout := middleware.NewAccountLockout(cfg.LockoutThreshold, cfg.LockoutDuration)
	ipBlockList := middleware.NewIPBlockList(cfg.IPBlockThreshold, cfg.IPBlockWindow, cfg.IPBlockDuration)

	go checkAlistConnection(cfg)

	authService := service.NewAuthService(cfg.JWTSecret, cfg.JWTExpiryHours, cfg.PasswordEncryptKey)
	alistClient := service.NewAlistClient(cfg.AlistURL, cfg.AlistToken)

	// Auto-login to Alist if credentials are provided and no token is set
	if cfg.AlistAdminPass != "" && alistClient.Token == "" {
		log.Println("Attempting auto-login to Alist...")
		token, err := alistClient.Login("admin", cfg.AlistAdminPass)
		if err != nil {
			log.Printf("WARNING: Alist auto-login failed: %v", err)
			log.Printf("WARNING: Alist proxy features will not work. Set ALIST_TOKEN in .env or fix credentials.")
		} else {
			alistClient.SetToken(token)
			log.Println("Auto-login to Alist successful, token acquired")
		}
	}

	tunnelManager := service.NewTunnelManager()

	// Auto-start tunnel if previously enabled
	if s, err := database.Store.Settings.GetByKey("tunnel_auto_start"); err == nil && s.Value == "true" {
		log.Println("Auto-starting tunnel (tunnel_auto_start=true)...")
		if err := tunnelManager.Start(cfg.TunnelTargetPort); err != nil {
			log.Printf("WARNING: Tunnel auto-start failed: %v", err)
		} else {
			log.Println("Tunnel auto-start initiated successfully")
		}
	}

	r := router.Setup(cfg, authService, alistClient, accountLockout, ipBlockList, tunnelManager)

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%s", cfg.ServerPort),
		Handler:           r,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		ReadHeaderTimeout: 10 * time.Second,
	}

	// Graceful shutdown
	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit
		log.Println("Shutting down server...")

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			log.Printf("Server forced to shutdown: %v", err)
		}
	}()

	log.Printf("Gateway server starting on :%s", cfg.ServerPort)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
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
