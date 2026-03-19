// Package main is the entry point for the application.
package main

import (
	"flag"
	"fmt"
	"time"

	"github.com/test-agent/backend/internal/config"
	"github.com/test-agent/backend/internal/gateway"
	"github.com/test-agent/backend/internal/logger"
	"github.com/test-agent/backend/internal/storage"
)

func main() {
	configFile := flag.String("config", "config.yaml", "path to configuration file")
	flag.Parse()

	// Initialize configuration
	cfg, err := config.Init(*configFile)
	if err != nil {
		fmt.Printf("Failed to load configuration: %v\n", err)
		return
	}

	// Initialize logger
	if err := logger.Init(logger.Config{
		Level:      cfg.Log.Level,
		OutputPath: cfg.Log.File,
		JSONFormat: true,
	}); err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
		return
	}
	defer logger.Sync()

	// Initialize database with config value
	if err := storage.Init(cfg.Database.Path); err != nil {
		logger.Error("Failed to initialize database: ", err)
		return
	}
	defer storage.Close()

	logger.Info("Database initialized successfully!")
	logger.Info("Tables created: projects, features, testcases, defects, environments, test_results")

	// Create WebSocket gateway server
	wsServer := gateway.NewServer(
		gateway.WithAddr(fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)),
		gateway.WithHeartbeatInterval(30*time.Second),
		gateway.WithHeartbeatTimeout(60*time.Second),
		gateway.WithOnConnect(func(conn *gateway.Connection) {
			logger.Info("Client connected: ", conn.ID)
		}),
		gateway.WithOnDisconnect(func(conn *gateway.Connection) {
			logger.Info("Client disconnected: ", conn.ID)
		}),
		gateway.WithOnMessage(func(conn *gateway.Connection, data []byte) {
			logger.Debug("Message from ", conn.ID, ": ", string(data))
		}),
	)

	// Start WebSocket server
	if err := wsServer.Start(); err != nil {
		logger.Error("Failed to start WebSocket server: ", err)
		return
	}

	logger.Info("Server started on ", cfg.Server.Host, ":", cfg.Server.Port)
	logger.Info("WebSocket endpoint: ws://", cfg.Server.Host, ":", cfg.Server.Port, "/ws")
	logger.Info("OpenPanda Test Agent is ready!")

	// Keep the server running
	select {}
}
