package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/MASHINISTPROJECT/servlab-music-server/internal/api"
	"github.com/MASHINISTPROJECT/servlab-music-server/internal/config"
	"github.com/MASHINISTPROJECT/servlab-music-server/internal/scanner"
	"github.com/MASHINISTPROJECT/servlab-music-server/internal/store"
)

func main() {
	configPath := flag.String("config", "config.yaml", "path to YAML or JSON configuration")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("load configuration: %v", err)
	}

	musicStore, err := store.Open(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer musicStore.Close()

	musicScanner := scanner.New(musicStore, cfg.MusicPath)
	if cfg.ScanOnStartup {
		result, scanErr := musicScanner.Scan(context.Background())
		if scanErr != nil {
			log.Printf("initial music scan failed: %v", scanErr)
		} else {
			log.Printf("initial music scan: scanned=%d removed=%d tag_warnings=%d", result.Scanned, result.Removed, len(result.Errors))
		}
	}

	server := &http.Server{
		Addr:              cfg.Address(),
		Handler:           api.NewHandler(musicStore, musicScanner, cfg),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("ServLab Music Server listening on %s", cfg.Address())
		serverErrors <- server.ListenAndServe()
	}()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(signals)

	select {
	case err := <-serverErrors:
		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server: %v", err)
		}
	case sig := <-signals:
		log.Printf("received %s, shutting down", sig)
		shutdownContext, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownContext); err != nil {
			log.Printf("graceful shutdown: %v", err)
		}
	}
}
