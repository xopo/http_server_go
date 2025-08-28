// Package Main - main entry point
package main

import (
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"daniel.http.go/cmd/internal/server"
)

const port = 42069

func main() {
	srv, err := server.Serve(port)
	if err != nil {
		log.Fatalf("error starting server: %q", err)
	}

	defer srv.Close()
	slog.Info("Server started at", "port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}
