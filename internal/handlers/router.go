package handlers

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/botanikn/go_blog_restapi/internal/clients/sso/grpc"
	"github.com/botanikn/go_blog_restapi/internal/domain/models"
)

type Router struct {
	auth    AuthService
	post    PostService
	comment CommentService
	logger  *slog.Logger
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
	UpdatePermission(ctx context.Context, client *grpc.Client, userId int64, permission string, appId int64, token string) error
	GetPermission(ctx context.Context, client *grpc.Client, userId int64, appId int64, token string) (string, error)
}

type PostService interface {
	Post(ctx context.Context, client *grpc.Client, title string, content string, appId int64, token string) (int64, error)
	GetAll(ctx context.Context, client *grpc.Client, appId int64, token string) ([]models.Post, error)
	GetPostsByAuthorID(ctx context.Context, client *grpc.Client, authorID int64, appId int64, token string) ([]models.Post, error)
	GetByID(ctx context.Context, client *grpc.Client, postID int64, appId int64, token string) (models.Post, error)
	UpdatePost(ctx context.Context, client *grpc.Client, postID int64, title string, content string, appId int64, token string) error
	DeletePost(ctx context.Context, client *grpc.Client, postID int64, appId int64, token string) error
}

type CommentService interface {
	Comment(ctx context.Context, client *grpc.Client, postID int64, content string, appId int64, token string) (int64, error)
	GetAllCommentsByPostID(ctx context.Context, client *grpc.Client, postID int64, appId int64, token string) ([]models.Comment, error)
	UpdateComment(ctx context.Context, client *grpc.Client, commentID int64, content string, appId int64, token string) error
	DeleteComment(ctx context.Context, client *grpc.Client, commentID int64, appId int64, token string) error
}

func New(
	auth AuthService,
	post PostService,
	comment CommentService,
	logger *slog.Logger,
) *Router {
	return &Router{
		auth:    auth,
		post:    post,
		comment: comment,
		logger:  logger,
	}
}

func (router *Router) getToken(authHeader string) (string, error) {
	if authHeader == "" {
		return "", fmt.Errorf("no token")
	}
	if !strings.HasPrefix(authHeader, "Bearer ") {
		return "", fmt.Errorf("authorization header is not Bearer")
	}
	token := strings.TrimPrefix(authHeader, "Bearer ")
	return token, nil
}
