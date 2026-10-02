// This is the composition root: the only place that knows about concrete
// adapters. It wires them to the domain core and starts the HTTP server.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	httpadapter "iss-tracker-server/internal/adapter/in/http"
	"iss-tracker-server/internal/adapter/out/cache"
	"iss-tracker-server/internal/adapter/out/wheretheiss"
	"iss-tracker-server/internal/core/service"
)

const (
	defaultPort      = "8080"
	positionCacheTTL = 5 * time.Second
	shutdownTimeout  = 10 * time.Second
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	realProvider := wheretheiss.NewClient(os.Getenv("UPSTREAM_BASE_URL"), nil)
	cachedProvider := cache.NewCachingProvider(realProvider, positionCacheTTL)
	positionService := service.NewPositionService(cachedProvider)

	handler := httpadapter.NewHandler(positionService)
	router := httpadapter.NewRouter(handler)

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("iss-tracker-server listening on :%s", port)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}
