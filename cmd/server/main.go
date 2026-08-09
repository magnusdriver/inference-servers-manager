package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"inference-servers-manager/internal/api"
	"inference-servers-manager/internal/config"
	"inference-servers-manager/internal/llm"
)

func main() {
	cfg := config.ParseServer()
	mgr := llm.NewManager(cfg.ModelDir, cfg.LlamaBin)
	h := api.NewHandler(mgr, 8080)

	addr := fmt.Sprintf(":%d", cfg.Port)
	srv := &http.Server{Addr: addr, Handler: h.Routes()}

	go func() {
		log.Printf("listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server failed: %v", err)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	log.Println("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	mgr.Stop()
	srv.Shutdown(ctx)
	log.Println("stopped.")
	os.Exit(0)
}
