package app

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"

	"github.com/gorilla/mux"

	"github.com/botanikn/go_blog_restapi/internal/clients/sso/grpc"
	"github.com/botanikn/go_blog_restapi/internal/config"
	"github.com/botanikn/go_blog_restapi/internal/handlers"
	"github.com/botanikn/go_blog_restapi/internal/services/auth"
	"github.com/botanikn/go_blog_restapi/internal/services/comment"
	"github.com/botanikn/go_blog_restapi/internal/services/post"
	"github.com/botanikn/go_blog_restapi/internal/storage"
	"github.com/botanikn/go_sso_service/pkg/database"
)

type App struct {
	router *mux.Router
	client *grpc.Client
	logger *slog.Logger
	ctx    context.Context
	cfg    *config.Config
}

func NewApp(
	router *mux.Router,
	client *grpc.Client,
	ctx context.Context,
	logger *slog.Logger,
	cfg *config.Config,
) *App {
	return &App{
		router: router,
		client: client,
		logger: logger,
		ctx:    ctx,
		cfg:    cfg,
	}
}

func (a *App) Run() {
	db, err := database.NewDB(
		a.cfg.DbConfig.Host,
		a.cfg.DbConfig.Port,
		a.cfg.DbConfig.User,
		a.cfg.DbConfig.Password,
		a.cfg.DbConfig.Dbname,
		a.cfg.DbConfig.Driver,
	)
	if err != nil {
		log.Fatal("failed to connect to DB", err)
	}

	storage := storage.New(db, a.logger)
	authService := auth.New(storage)
	postService := post.New(storage, storage, storage, storage, a.logger)
	commentService := comment.New(storage, storage, storage, storage, a.logger)

	router := handlers.New(authService, postService, commentService, a.logger)

	// Auth routes
	a.router.HandleFunc("/register", router.RegisterHandler(a.client)).Methods("POST")
	a.router.HandleFunc("/login", router.LoginHandler(a.client, a.cfg.HTTPServer.AppID)).Methods("POST")
	a.router.HandleFunc("/user/{id}/permission", router.UpdatePermissions(a.client, a.cfg.HTTPServer.AppID)).Methods("PATCH")
	a.router.HandleFunc("/user/{id}/permission", router.GetPermission(a.client, a.cfg.HTTPServer.AppID)).Methods("GET")

	// Post routes
	a.router.HandleFunc("/post", router.CreatePostHandler(a.client, a.cfg.HTTPServer.AppID)).Methods("POST")
	a.router.HandleFunc("/posts", router.GetAllPostsHandler(a.client, a.cfg.HTTPServer.AppID)).Methods("GET")
	a.router.HandleFunc("/post/{id}", router.GetPostByIDHandler(a.client, a.cfg.HTTPServer.AppID)).Methods("GET")
	a.router.HandleFunc("/user/{user_id}/posts", router.GetUserPostsHandler(a.client, a.cfg.HTTPServer.AppID)).Methods("GET")
	a.router.HandleFunc("/post/{id}", router.UpdatePostHandler(a.client, a.cfg.HTTPServer.AppID)).Methods("PATCH")
	a.router.HandleFunc("/post/{id}", router.DeletePostHandler(a.client, a.cfg.HTTPServer.AppID)).Methods("DELETE")

	// Comment routes
	a.router.HandleFunc("/comment", router.CreateCommentHandler(a.client, a.cfg.HTTPServer.AppID)).Methods("POST")
	a.router.HandleFunc("/post/{id}/comments", router.GetAllCommentsByPostIDHandler(a.client, a.cfg.HTTPServer.AppID)).Methods("GET")
	a.router.HandleFunc("/comment/{id}", router.UpdateCommentHandler(a.client, a.cfg.HTTPServer.AppID)).Methods("PATCH")
	a.router.HandleFunc("/comment/{id}", router.DeleteCommentHandler(a.client, a.cfg.HTTPServer.AppID)).Methods("DELETE")

	addr := fmt.Sprintf("%s:%d", a.cfg.HTTPServer.Host, a.cfg.HTTPServer.Port)
	a.logger.Info("Starting server", slog.String("addr", addr))
	if err := http.ListenAndServe(addr, a.router); err != nil {
		log.Fatal("Server failed ", err)
	}
}
