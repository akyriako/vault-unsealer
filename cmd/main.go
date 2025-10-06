package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/akyriako/vault-unsealer/internal/kms"
	"github.com/caarlos0/env/v11"
)

var (
	config kms.Config
	logger *slog.Logger
)

const (
	exitCodeConfigurationError int = 78
)

func init() {
	err := env.Parse(&config)
	if err != nil {
		slog.Error(fmt.Sprintf("parsing env variables failed: %s", err.Error()))
		os.Exit(exitCodeConfigurationError)
	}

	logger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.Level(config.LogLevel),
	}))

	slog.SetDefault(logger)
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	logger.Info("starting vault unsealer...")

	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

		<-sigChan

		logger.Warn("termination signal received, shutting down gracefully...")
		cancel()
	}()

	_, err := kms.NewKmsUnsealer(config)
	if err != nil {
		slog.Error(fmt.Sprintf("starting unsealer failed: %s", err.Error()))
		os.Exit(exitCodeConfigurationError)
	}

	<-ctx.Done()
	logger.Info("vault unsealer shut down successfully")

}
