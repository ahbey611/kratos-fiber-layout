package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ahbey611/kratos-fiber-layout/pkg/config"
	"github.com/ahbey611/kratos-fiber-layout/pkg/logger"
)

func main() {
	var configPath string
	// example: go run ./cmd -conf ./configs/config.yaml
	flag.StringVar(&configPath, "conf", "/configs/config.yaml", "config file path")
	flag.Parse()

	// Load configuration
	cfg, err := config.Load(configPath)
	if err != nil {
		log.Printf("Failed to load configuration from %s: %v", configPath, err)
		panic("Failed to load configuration: " + err.Error())
	}

	// Initialize logger system
	loggerManager, err := logger.NewLoggerManager(logger.LoggerConfig{
		Level:                 cfg.Logger.Level,
		Format:                cfg.Logger.Format,
		LogDir:                cfg.Logger.LogDir,
		MaxAge:                cfg.Logger.MaxAge,
		MaxSize:               cfg.Logger.MaxSize,
		MaxBackups:            cfg.Logger.MaxBackups,
		Compress:              cfg.Logger.Compress,
		EnableStdout:          cfg.Logger.EnableStdout,
		RotationCheckInterval: 1 * time.Minute,
		LogRotationInterval:   24 * time.Hour,
		LogFileTimeFormat:     "02-01-2006",
	})
	if err != nil {
		panic("Failed to initialize logger: " + err.Error())
	}

	// ensure graceful shutdown of logger manager
	defer loggerManager.Close()

	mainLogger := logger.GetLogger(loggerManager, "main")

	app, err := wireApp(&cfg.Server, &cfg.Database, loggerManager)
	if err != nil {
		mainLogger.WithModule().Fatalf("Failed to initialize app: %v", err)
	}

	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
		<-sigChan

		mainLogger.WithModule().Info("Shutting down server...")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
		defer cancel()

		if err := app.ShutdownWithContext(shutdownCtx); err != nil {
			mainLogger.WithModule().Errorf("Server shutdown error: %v", err)
		}

		mainLogger.WithModule().Info("Server shutdown complete")
	}()

	// Start server
	serverAddr := cfg.Server.GetServerAddress()
	mainLogger.WithModule().Infof("Server starting on %s", serverAddr)

	if err := app.Listen(serverAddr); err != nil {
		mainLogger.WithModule().Fatalf("Server failed to start: %v", err)
	}
}
