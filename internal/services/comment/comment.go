package comment

import (
	"context"
	"errors"
	"log/slog"

	"github.com/botanikn/go_blog_restapi/internal/clients/sso/grpc"
	"github.com/botanikn/go_blog_restapi/internal/domain/models"
	"github.com/botanikn/go_blog_restapi/internal/services"
	"github.com/botanikn/go_blog_restapi/internal/storage"
)

type CommentService struct {
	commentSaver    CommentSaver
	commentProvider CommentProvider
	CommentDeleter  CommentDeleter
	commentModifier CommentModifier
	logger          *slog.Logger
}

type CommentSaver interface {
	SaveComment(ctx context.Context, postID int64, content string, authorID int64) (int64, error)
}

type CommentProvider interface {
	FetchAllCommentsByPostID(ctx context.Context, postID int64) ([]models.Comment, error)
	FetchCommentById(ctx context.Context, commentID int64) (models.Comment, error)
}

type CommentDeleter interface {
	DeleteComment(ctx context.Context, commentID int64) error
}

type CommentModifier interface {
	UpdateComment(ctx context.Context, commentID int64, content string) error
}

func New(
	commentSaver CommentSaver,
	commentProvider CommentProvider,
	commentDeleter CommentDeleter,
	commentModifier CommentModifier,
	logger *slog.Logger,
) *CommentService {
	return &CommentService{
		commentSaver:    commentSaver,
		commentProvider: commentProvider,
		CommentDeleter:  commentDeleter,
		commentModifier: commentModifier,
		logger:          logger,
	}
}

func (c *CommentService) Comment(
	ctx context.Context,
	client *grpc.Client,
	postID int64,
	content string,
	appId int64,
	token string) (int64, error) {
	const op = "CommentService.Comment"
	permission, err := client.CheckPermissions(ctx, appId, token)
	if err != nil {
		c.logger.Error("%s: %w", op, err)
		if errors.Is(err, grpc.ErrorTokenExpired) {
			return 0, services.ErrorTokenExpired
		}
		return 0, services.ErrorPermissionDenied
	}

	if permission.Permission != "banned" {
		localResult, err := c.commentSaver.SaveComment(ctx, postID, content, permission.UserId)
		if err != nil {
			c.logger.Error("%s: %w", op, err)
			return 0, err
		}
		return localResult, nil
	}

	return 0, services.ErrorPermissionDenied
}

func (c *CommentService) GetAllCommentsByPostID(ctx context.Context, client *grpc.Client, postID int64, appId int64, token string) ([]models.Comment, error) {
	const op = "CommentService.GetAllCommentsByPostID"
	permission, err := client.CheckPermissions(ctx, appId, token)
	if err != nil {
		c.logger.Error("%s: %w", op, err)
		if errors.Is(err, grpc.ErrorTokenExpired) {
			return nil, services.ErrorTokenExpired
		}
		return nil, services.ErrorPermissionDenied
	}

	if permission.Permission != "banned" {
		localResult, err := c.commentProvider.FetchAllCommentsByPostID(ctx, postID)
		if err != nil {
			if errors.Is(err, storage.RecordNotFound) {
				return nil, nil
			}
			return nil, err
		}
		return localResult, nil
	}

	c.logger.Error("%s: insufficient permissions", op)
	return nil, services.ErrorPermissionDenied
}

func (c *CommentService) UpdateComment(ctx context.Context, client *grpc.Client, commentID int64, content string, appId int64, token string) error {
	const op = "CommentService.UpdateComment"
	permission, err := client.CheckPermissions(ctx, appId, token)
	if err != nil {
		c.logger.Error("%s: %w", op, err)
		if errors.Is(err, grpc.ErrorTokenExpired) {
			return services.ErrorTokenExpired
		}
		return services.ErrorPermissionDenied
	}

	comment, err := c.commentProvider.FetchCommentById(ctx, commentID)
	if err != nil {
		c.logger.Error("%s: %w", op, err)
		return err
	}

	if permission.Permission != "admin" || permission.UserId != int64(comment.AuthorID) {
		c.logger.Error("%s: insufficient permissions", op)
		return services.ErrorPermissionDenied
	}

	err = c.commentModifier.UpdateComment(ctx, commentID, content)
	if err != nil {
		c.logger.Error("%s: %w", op, err)
		return err
	}
	return nil
}

func (c *CommentService) DeleteComment(ctx context.Context, client *grpc.Client, commentID int64, appId int64, token string) error {
	const op = "CommentService.DeleteComment"
	permission, err := client.CheckPermissions(ctx, appId, token)
	if err != nil {
		c.logger.Error("%s: %w", op, err)
		if errors.Is(err, grpc.ErrorTokenExpired) {
			return services.ErrorTokenExpired
		}
		return services.ErrorPermissionDenied
	}

	comment, err := c.commentProvider.FetchCommentById(ctx, commentID)
	if err != nil {
		c.logger.Error("%s: %w", op, err)
		return err
	}

	if permission.Permission != "admin" || permission.UserId != int64(comment.AuthorID) {
		c.logger.Error("%s: insufficient permissions", op)
		return services.ErrorPermissionDenied
	}

	err = c.CommentDeleter.DeleteComment(ctx, commentID)
	if err != nil {
		c.logger.Error("%s: %w", op, err)
		return err
	}

	return nil
}
