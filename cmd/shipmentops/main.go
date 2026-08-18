package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/hejinhui2018/pc02-shipmentops-01/internal/api"
	"github.com/hejinhui2018/pc02-shipmentops-01/internal/app"
	"github.com/hejinhui2018/pc02-shipmentops-01/internal/clock"
	"github.com/hejinhui2018/pc02-shipmentops-01/internal/config"
	"github.com/hejinhui2018/pc02-shipmentops-01/internal/store"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg := config.FromFlags()
	repo, err := store.Open(cfg.DataPath)
	if err != nil {
		return err
	}
	service := app.New(app.Options{
		Store:    repo,
		Clock:    clock.RealClock{},
		MaxBatch: cfg.MaxImportEvents,
	})
	if cfg.Seed {
		if err := app.SeedDemo(service); err != nil {
			return err
		}
	}
	server := api.NewServer(cfg, service)
	errs := make(chan error, 1)
	go func() {
		log.Printf("shipmentops listening on %s with data %s", cfg.Listen, cfg.DataPath)
		errs <- server.ListenAndServe()
	}()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	select {
	case err := <-errs:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-stop:
		ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownGrace)
		defer cancel()
		return server.Shutdown(ctx)
	}
}
