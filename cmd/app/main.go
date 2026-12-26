package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/davidcm146/bus-booking-be/internal/app"
	"github.com/joho/godotenv"
)

// @title       Bus Booking API
// @version     1.0
// @description Backend API for the Bus Booking system
// @host        localhost:8080
// @BasePath    /api/v1
func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, reading from environment")
	}

	application, err := app.New()
	if err != nil {
		log.Fatalf("Failed to initialize application: %v", err)
	}

	// Graceful shutdown on OS signal
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	err = application.Run(ctx)
	application.Shutdown()
	if err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
