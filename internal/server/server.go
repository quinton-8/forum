// Package server
package server

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"

	"forum/internal/database"
)

type Server struct {
	port int

	db database.Service
}

func NewServer() *http.Server {
	portStr := os.Getenv("PORT")
	if portStr == "" {
		portStr = "8080"
	}
	port, _ := strconv.Atoi(portStr)

	db := database.New()
	
	fmt.Printf("Starting forum server...\n")
	fmt.Printf("Connecting to database...\n")
	if err := db.InitDB(); err != nil {
		fmt.Printf("Critical error: failed to initialize database: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Database connection established and migrations applied.\n")

	NewServer := &Server{
		port: port,

		db: db,
	}

	// Declare Server config
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", NewServer.port),
		Handler:      NewServer.RegisterRoutes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	return server
}
