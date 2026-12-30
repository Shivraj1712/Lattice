package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"github.com/Shivraj1712/Lattice.git/internal/app"
	"syscall"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})))

	application, err := app.New()
	if err != nil {
		slog.Error("failed to setup the application", "error", err)
		os.Exit(1)
	}
	go func() {
		err := application.Run()
		if err != nil {
			slog.Error("failed to start the server", "error", err)
			os.Exit(1)
		}
		slog.Info("Server is running on port: " + application.Cfg.HTTP.HTTPPort)
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	signal.Stop(quit)

	shutdownCtx, stop := context.WithTimeout(context.Background(), application.Cfg.HTTP.HTTPShutdownTimeout)
	defer stop()
	err = application.GracefulShutdown(shutdownCtx)
	if err != nil {
		slog.Error("graceful shutdown failed", "error", err)
		os.Exit(1)
	}
	slog.Info("Graceful Shutdown Successful!")
}
