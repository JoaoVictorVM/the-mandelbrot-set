package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"mandelbrot/internal/httpserver"
)

const defaultAddr = ":8080"

func main() {
	addr := flag.String("addr", "", "HTTP listen address (default \":8080\", overridable by PORT)")
	flag.Parse()

	server := httpserver.New(resolveAddr(*addr))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Printf("listening on http://localhost%s", server.Addr())

	if err := server.Run(ctx); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func resolveAddr(flagAddr string) string {
	if flagAddr != "" {
		return flagAddr
	}
	if port := os.Getenv("PORT"); port != "" {
		return ":" + port
	}
	return defaultAddr
}
