// Package main is the entry point for the WebSocket gateway server.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/test-agent/backend/internal/gateway"
)

func main() {
	// Parse flags
	addr := flag.String("addr", ":8080", "WebSocket server address")
	heartbeat := flag.Int("heartbeat", 30, "Heartbeat interval in seconds")
	showVersion := flag.Bool("version", false, "Show version information")

	flag.Parse()

	if *showVersion {
		fmt.Println("WebSocket Gateway Server v1.0.0")
		return
	}

	// Create server with options
	server := gateway.NewServer(
		gateway.WithAddr(*addr),
		gateway.WithHeartbeatInterval(time.Duration(*heartbeat)*time.Second),
		gateway.WithOnConnect(func(conn *gateway.Connection) {
			log.Printf("[INFO] Client connected: %s", conn.ID)
		}),
		gateway.WithOnDisconnect(func(conn *gateway.Connection) {
			log.Printf("[INFO] Client disconnected: %s", conn.ID)
		}),
		gateway.WithOnMessage(func(conn *gateway.Connection, data []byte) {
			log.Printf("[DEBUG] Message from %s: %d bytes", conn.ID, len(data))
		}),
	)

	// Start server
	if err := server.Start(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

	log.Printf("WebSocket server started on %s", *addr)
	log.Printf("Connect with: ws://localhost%s/ws", *addr)

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Stop server
	if err := server.Stop(); err != nil {
		log.Printf("Error stopping server: %v", err)
	}

	log.Println("Server stopped")
}
