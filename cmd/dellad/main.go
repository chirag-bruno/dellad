package main

import (
	"flag"
	"log"
	"os"
	"path/filepath"

	"github.com/spf13/afero"
	"go.etcd.io/bbolt"

	"github.com/chirag-bruno/dellad/internal/server"
)

var (
	port = flag.Int("port", 50051, "The server port")
)

func main() {
	flag.Parse()

	// Initialize filesystem
	fs := afero.NewOsFs()

	// Get user's application config directory
	configDir, err := os.UserConfigDir()
	if err != nil {
		log.Fatalf("Failed to get user config directory: %v", err)
	}

	// Create della directory under user's app directory
	dellaDir := filepath.Join(configDir, "della")
	if err := fs.MkdirAll(dellaDir, 0755); err != nil {
		log.Fatalf("Failed to create della directory: %v", err)
	}

	// Database file path in della directory
	dbPath := filepath.Join(dellaDir, "dellad.db")

	// Open bbolt database
	db, err := bbolt.Open(dbPath, 0600, nil)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}

	// Create and start the server with dependencies
	srv := server.New(*port, db, fs)
	if err := srv.Start(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
