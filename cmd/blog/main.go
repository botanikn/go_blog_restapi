package main

import (
	"context"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/gorilla/mux"

	"github.com/botanikn/go_blog_restapi/internal/app"
	"github.com/botanikn/go_blog_restapi/internal/clients/sso/grpc"
	"github.com/botanikn/go_blog_restapi/internal/config"
)

func main() {
	cfg := config.NewConfig()
	logger := setupLogger(cfg.Env)
	ctx := context.Background()

	logger.Info("Application started at port", slog.Int("port", cfg.HTTPServer.Port))

	client, err := grpc.New(ctx, logger, cfg.SSO.Addr, cfg.SSO.Timeout, cfg.SSO.Retries)
	if err != nil {
		log.Fatal(err)
	}

	r := mux.NewRouter()
	application := app.NewApp(r, client, ctx, logger, cfg)
	go application.Run()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)

	syscallSignal := <-stop
	logger.Info("Application stopping by", slog.String("signal", syscallSignal.String()))

	// TODO: Add graceful shutdown logic
	logger.Info("Application stopped")
}

func setupLogger(env string) *slog.Logger {
	var log *slog.Logger

	switch env {
	case "local":
		log = slog.New(slog.NewTextHandler(
			os.Stdout,
			&slog.HandlerOptions{Level: slog.LevelDebug},
		))
	case "dev":
		log = slog.New(slog.NewJSONHandler(
			os.Stdout,
			&slog.HandlerOptions{Level: slog.LevelDebug},
		))
	case "prod":
		log = slog.New(slog.NewJSONHandler(
			os.Stdout,
			&slog.HandlerOptions{Level: slog.LevelInfo},
		))
	}
	return log
}
