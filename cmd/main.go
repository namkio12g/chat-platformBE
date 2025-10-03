package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"chat-platform-be/app"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	application, err := app.NewApplication()
	if err != nil {
		log.Fatalf("failed to initialize application: %v", err)
	}

	if err := application.Run(ctx); err != nil {
		// Ensure non-zero exit code on failure
		log.Println("application stopped with error:", err)
		os.Exit(1)
	}
}



