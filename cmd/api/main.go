// Command api runs the ITP Home Garden HTTP API.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/inthepocket/home-garden-case/internal/api"
	"github.com/inthepocket/home-garden-case/internal/config"
	"github.com/inthepocket/home-garden-case/internal/database"
	"github.com/inthepocket/home-garden-case/internal/middleware"
	"github.com/inthepocket/home-garden-case/internal/repository"
	"github.com/inthepocket/home-garden-case/internal/service"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("fatal", "error", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg := config.Load()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	if err := database.Migrate(ctx, db, log); err != nil {
		return fmt.Errorf("failed to migrate: %w", err)
	}

	users := repository.NewUserRepository(db)
	gardens := repository.NewGardenRepository(db)
	plants := repository.NewPlantRepository(db)
	svc := api.Services{
		Users:   service.NewUserService(users),
		Gardens: service.NewGardenService(gardens),
		Plants:  service.NewPlantService(plants, gardens),
	}
	chaos := middleware.ChaosConfig{ErrorRate: cfg.ChaosErrorRate, MinDelayMS: cfg.ChaosMinDelay, MaxDelayMS: cfg.ChaosMaxDelay}
	log.Info("chaos configuration", "errorRatePercent", cfg.ChaosErrorRate, "minDelayMs", cfg.ChaosMinDelay, "maxDelayMs", cfg.ChaosMaxDelay)

	srv := &http.Server{
		Addr:              net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)),
		Handler:           api.New(cfg.Port, svc, chaos, log),
		ReadHeaderTimeout: 10 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()
	fmt.Printf("[ ready ] http://%s:%d\n", cfg.Host, cfg.Port)

	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		log.Info("shutting down")
		shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutCtx)
	}
	return nil
}
