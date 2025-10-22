package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// Command line flags
	var (
		port     = flag.Int("port", 3306, "Port to listen on")
		host     = flag.String("host", "localhost", "Host to bind to")
		dataDir  = flag.String("data-dir", "./data", "Directory to store database files")
		logLevel = flag.String("log-level", "info", "Log level (debug, info, warn, error)")
	)
	flag.Parse()

	// Initialize logger
	logger := setupLogger(*logLevel)
	logger.Info("Starting NanoDB server...")

	// Print configuration
	fmt.Printf("NanoDB Server Configuration:\n")
	fmt.Printf("  Host: %s\n", *host)
	fmt.Printf("  Port: %d\n", *port)
	fmt.Printf("  Data Directory: %s\n", *dataDir)
	fmt.Printf("  Log Level: %s\n", *logLevel)
	fmt.Println()

	// TODO: Initialize database components
	// - Storage engine
	// - Query parser
	// - Query executor
	// - Network layer

	// TODO: Start server
	logger.Info("Server initialized successfully")
	logger.Infof("Listening on %s:%d", *host, *port)

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")
	// TODO: Graceful shutdown
	logger.Info("Server stopped")
}

// setupLogger creates a logger with the specified level
func setupLogger(level string) *log.Logger {
	// TODO: Implement proper logging with levels
	return log.New(os.Stdout, "[NanoDB] ", log.LstdFlags|log.Lshortfile)
}
