package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/choiruladamm/go-clean-arch/internal/config"
)

func main() {
	cfg := config.New(".env")
	logger := config.NewLogger(cfg.Logger)
	logger.Info("Starting worker service")

	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		<-ctx.Done()
		logger.Info("Worker context cancelled")
	}()

	terminateSignals := make(chan os.Signal, 1)
	signal.Notify(terminateSignals, syscall.SIGINT, syscall.SIGTERM)

	s := <-terminateSignals
	logger.Info("Got signal, shutting down worker gracefully: ", s)
	cancel()

	time.Sleep(5 * time.Second)
}