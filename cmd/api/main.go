package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"mrp-erp-api/internal/config"
	"mrp-erp-api/internal/db"
	httpapi "mrp-erp-api/internal/http"
	"mrp-erp-api/internal/mrp"
	"mrp-erp-api/internal/nexowriter"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("API stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	time.Local = cfg.Location
	nexo, err := db.Open(cfg.Nexo)
	if err != nil {
		return errors.New("invalid nexo connection configuration")
	}
	defer nexo.Close()
	wms, err := db.Open(cfg.WMS)
	if err != nil {
		return errors.New("invalid WMS connection configuration")
	}
	defer wms.Close()

	var apiOpts []httpapi.Option
	writeTimeout := cfg.QueryTimeout
	if cfg.NexoWriter.Enabled() {
		writer := nexowriter.NewClient(cfg.NexoWriter.BaseURL, cfg.NexoWriter.APIKey, cfg.NexoWriter.Timeout)
		apiOpts = append(apiOpts, httpapi.WithNexoWriter(writer))
		if cfg.NexoWriter.Timeout > writeTimeout {
			writeTimeout = cfg.NexoWriter.Timeout
		}
	}

	server := &http.Server{
		Addr:              ":8000",
		Handler:           httpapi.New(mrp.Service{WMS: wms, Nexo: nexo}, cfg.Token, cfg.QueryTimeout, apiOpts...),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
		WriteTimeout:      writeTimeout + 30*time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	done := make(chan error, 1)
	go func() {
		slog.Info("starting API", "addr", server.Addr)
		done <- server.ListenAndServe()
	}()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		slog.Info("shutting down API")
		shutdown, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		return server.Shutdown(shutdown)
	}
}
