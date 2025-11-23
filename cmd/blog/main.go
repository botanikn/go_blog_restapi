package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"

	"github.com/gorilla/mux"

	"github.com/botanikn/go_blog_restapi/internal/clients/sso/grpc"
	"github.com/botanikn/go_blog_restapi/internal/config"
	"github.com/botanikn/go_blog_restapi/internal/handlers"
)

func main() {
	cfg := config.NewConfig()
	fmt.Printf("Running in %s environment\n", cfg.Env)
	logger := setupLogger(cfg.Env)

	logger.Info("Application started at port", slog.Int("port", cfg.HTTPServer.Port))

	ctx := context.Background()

	client, err := grpc.New(ctx, logger, cfg.SSO.Addr, cfg.SSO.Timeout, cfg.SSO.Retries)
	if err != nil {
		log.Fatal(err)
	}
	r := mux.NewRouter()

	r.HandleFunc("/register", handlers.RegisterHandler(client)).Methods("POST")
	r.HandleFunc("/login", handlers.LoginHandler(client, cfg.HTTPServer.AppID)).Methods("POST")

	addr := fmt.Sprintf("%s:%d", cfg.HTTPServer.Host, cfg.HTTPServer.Port)
	http.ListenAndServe(addr, r)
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
