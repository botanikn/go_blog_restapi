package handlers

import (
	"context"
	"log/slog"

	"github.com/botanikn/go_blog_restapi/internal/clients/sso/grpc"
	"github.com/botanikn/go_blog_restapi/internal/domain/models"
)

type Router struct {
	auth   AuthService
	post   PostService
	logger *slog.Logger
}

type CreatedResponse struct {
	ID int64 `json:"id"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type AuthService interface {
	Register(ctx context.Context, client *grpc.Client, email string, username string, password string) (int64, error)
	Login(ctx context.Context, client *grpc.Client, email string, password string, appId int64) (string, error)
}

type PostService interface {
	Post(ctx context.Context, client *grpc.Client, title string, content string, appId int64, token string) (int64, error)
	GetAll(ctx context.Context, client *grpc.Client, appId int64, token string) ([]models.Post, error)
	GetByID(ctx context.Context, client *grpc.Client, postID int64, appId int64, token string) (models.Post, error)
}

func New(
	auth AuthService,
	post PostService,
	logger *slog.Logger,
) *Router {
	return &Router{
		auth:   auth,
		post:   post,
		logger: logger,
	}
}
